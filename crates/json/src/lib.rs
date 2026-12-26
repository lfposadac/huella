//! El cálculo de emisiones con entrada y salida JSON. Lo usan el simulador
//! (WebAssembly) y el servicio HTTP que consulta la API de Go, así todos hablan
//! igual y las fórmulas siguen viviendo solo en `huella-emissions`
//! (docs/adr/0001-un-solo-calculo-en-rust.md).

use huella_emissions::{Basis, FactorSource, FuelFactor, FuelUnit, Method, Shipment, Trip};
use serde::{Deserialize, Serialize};

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct ShipmentIn {
    id: String,
    mass_kg: f64,
    distance_km: f64,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct FuelIn {
    fuel: String,
    unit: String,
    used: f64,
    ttw_kg_per_unit: f64,
    wtt_kg_per_unit: f64,
    source: String,
    version: String,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct IntensityIn {
    wtw_g_per_tkm: f64,
    vehicle: String,
    source: String,
    version: String,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Input {
    shipments: Vec<ShipmentIn>,
    fuel: Option<FuelIn>,
    intensity: Option<IntensityIn>,
}

#[derive(Serialize, Debug, PartialEq)]
pub struct AllocationOut {
    pub shipment: String,
    pub tkm: f64,
    pub wtw_g: u64,
}

#[derive(Serialize, Debug, PartialEq)]
pub struct Output {
    pub method: &'static str,
    pub source: String,
    pub version: String,
    pub sample: bool,
    pub wtw_g: u64,
    pub ttw_g: Option<u64>,
    pub wtt_g: Option<u64>,
    pub tkm: f64,
    pub intensity_g_per_tkm: f64,
    pub allocations: Vec<AllocationOut>,
}

/// Calcula un viaje descrito en JSON.
pub fn run(json: &str) -> Result<Output, String> {
    let input: Input = serde_json::from_str(json).map_err(|e| format!("entrada inválida: {e}"))?;
    let basis = match (input.fuel, input.intensity) {
        (Some(f), None) => {
            let unit = match f.unit.as_str() {
                "litre" => FuelUnit::Litre,
                "kilogram" => FuelUnit::Kilogram,
                "kwh" => FuelUnit::KilowattHour,
                other => return Err(format!("unidad desconocida: {other}")),
            };
            Basis::Fuel {
                used: f.used,
                factor: FuelFactor {
                    fuel: f.fuel,
                    unit,
                    ttw_kg_per_unit: f.ttw_kg_per_unit,
                    wtt_kg_per_unit: f.wtt_kg_per_unit,
                    from: FactorSource {
                        source: f.source,
                        version: f.version,
                    },
                },
            }
        }
        (None, Some(i)) => Basis::Intensity {
            wtw_g_per_tkm: i.wtw_g_per_tkm,
            vehicle: i.vehicle,
            from: FactorSource {
                source: i.source,
                version: i.version,
            },
        },
        _ => return Err("pasa exactamente una base: fuel o intensity".to_owned()),
    };
    let shipments = input
        .shipments
        .into_iter()
        .map(|s| Shipment {
            id: s.id,
            mass_kg: s.mass_kg,
            distance_km: s.distance_km,
        })
        .collect();
    let r = huella_emissions::calculate(&Trip { shipments, basis }).map_err(|e| e.to_string())?;
    Ok(Output {
        method: match r.method {
            Method::PrimaryFuel => "primary_fuel",
            Method::DefaultIntensity => "default_intensity",
        },
        sample: r.from.is_sample(),
        source: r.from.source,
        version: r.from.version,
        wtw_g: r.wtw_g,
        ttw_g: r.ttw_g,
        wtt_g: r.wtt_g,
        tkm: r.tkm,
        intensity_g_per_tkm: r.intensity_g_per_tkm,
        allocations: r
            .allocations
            .into_iter()
            .map(|a| AllocationOut {
                shipment: a.shipment,
                tkm: a.tkm,
                wtw_g: a.wtw_g,
            })
            .collect(),
    })
}

/// Como [`run`], con la salida ya en JSON.
pub fn calculate(json: &str) -> Result<String, String> {
    let out = run(json)?;
    serde_json::to_string(&out).map_err(|e| e.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    const SAMPLE: &str = r#""source": "muestra", "version": "prueba""#;

    #[test]
    fn same_numbers_as_the_library() {
        let json = format!(
            r#"{{"shipments": [{{"id": "a", "mass_kg": 1000, "distance_km": 100}}, {{"id": "b", "mass_kg": 1000, "distance_km": 200}}],
               "fuel": {{"fuel": "diésel", "unit": "litre", "used": 30, "ttw_kg_per_unit": 2.7, "wtt_kg_per_unit": 0.7, {SAMPLE}}}}}"#
        );
        let r = run(&json).unwrap();
        assert_eq!(r.wtw_g, 102_000);
        assert_eq!(
            r.allocations.iter().map(|a| a.wtw_g).collect::<Vec<_>>(),
            vec![34_000, 68_000]
        );
        assert!(r.sample);
        let s = serde_json::to_string(&r).unwrap();
        assert!(s.contains(r#""method":"primary_fuel""#));
    }

    #[test]
    fn errors_are_readable() {
        assert!(run("no es json").unwrap_err().starts_with("entrada inválida"));
        assert!(
            run(r#"{"shipments": [], "extra": 1}"#)
                .unwrap_err()
                .contains("unknown field")
        );
        let both = format!(
            r#"{{"shipments": [{{"id": "a", "mass_kg": 1, "distance_km": 1}}], "intensity": {{"wtw_g_per_tkm": 80, "vehicle": "x", {SAMPLE}}},
               "fuel": {{"fuel": "d", "unit": "litre", "used": 1, "ttw_kg_per_unit": 1, "wtt_kg_per_unit": 1, {SAMPLE}}}}}"#
        );
        assert_eq!(run(&both).unwrap_err(), "pasa exactamente una base: fuel o intensity");
        assert_eq!(
            run(r#"{"shipments": []}"#).unwrap_err(),
            "pasa exactamente una base: fuel o intensity"
        );
    }
}
