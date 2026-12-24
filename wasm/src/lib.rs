//! `calculate(json)` para el navegador: recibe y devuelve JSON con la misma
//! forma que el paquete de Python, así el simulador y los reportes hablan
//! igual (docs/adr/0001-un-solo-calculo-en-rust.md).

use huella_emissions::{Basis, FactorSource, FuelFactor, FuelUnit, Method, Shipment, Trip};
use serde::{Deserialize, Serialize};
use wasm_bindgen::prelude::*;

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
struct AllocationOut {
    shipment: String,
    tkm: f64,
    wtw_g: u64,
}

#[derive(Serialize, Debug, PartialEq)]
struct Output {
    method: &'static str,
    source: String,
    version: String,
    sample: bool,
    wtw_g: u64,
    ttw_g: Option<u64>,
    wtt_g: Option<u64>,
    tkm: f64,
    intensity_g_per_tkm: f64,
    allocations: Vec<AllocationOut>,
}

/// Lógica sin wasm-bindgen, para probarla con `cargo test`.
fn run(json: &str) -> Result<Output, String> {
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

/// Calcula un viaje. Devuelve el resultado en JSON o lanza un error con el
/// mensaje en español.
#[wasm_bindgen]
pub fn calculate(json: &str) -> Result<String, JsError> {
    let out = run(json).map_err(|e| JsError::new(&e))?;
    serde_json::to_string(&out).map_err(|e| JsError::new(&e.to_string()))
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
