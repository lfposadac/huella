//! Emisiones de un viaje de carga por carretera y su asignación a cada envío
//! (docs/methodology.md).
//!
//! La librería es pura: no lee la red, la base ni el reloj. Los factores
//! entran como datos y el resultado dice cuál se usó. Las cantidades se llevan
//! en gramos enteros de CO₂e para que la asignación conserve el total exacto.

use thiserror::Error;

pub mod table;

#[derive(Debug, Error, PartialEq)]
pub enum Error {
    #[error("el viaje no tiene envíos")]
    NoShipments,
    #[error("{field} debe ser un número finito mayor o igual a cero (envío {shipment})")]
    InvalidShipment { shipment: String, field: &'static str },
    #[error("{0} debe ser un número finito mayor o igual a cero")]
    InvalidValue(&'static str),
    #[error("los envíos no suman actividad de transporte (toneladas·kilómetro = 0)")]
    NoActivity,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum FuelUnit {
    Litre,
    Kilogram,
    KilowattHour,
}

/// Referencia a la tabla de la que sale un factor.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct FactorSource {
    /// "GLEC Framework", "UPME"… o "muestra" si no se verificó.
    pub source: String,
    pub version: String,
}

impl FactorSource {
    /// Un factor de muestra no sirve para reportar (AGENTS.md, regla 3).
    pub fn is_sample(&self) -> bool {
        self.source.eq_ignore_ascii_case("muestra")
    }
}

/// Factor de un combustible en kg CO₂e por unidad.
#[derive(Debug, Clone, PartialEq)]
pub struct FuelFactor {
    pub fuel: String,
    pub unit: FuelUnit,
    pub ttw_kg_per_unit: f64,
    pub wtt_kg_per_unit: f64,
    pub from: FactorSource,
}

/// Con qué se calculan las emisiones del viaje.
#[derive(Debug, Clone, PartialEq)]
pub enum Basis {
    /// Dato primario: el combustible que se consumió en el viaje.
    Fuel { used: f64, factor: FuelFactor },
    /// Dato por defecto: intensidad WTW del tipo de vehículo, en g CO₂e por t·km.
    Intensity {
        wtw_g_per_tkm: f64,
        vehicle: String,
        from: FactorSource,
    },
}

#[derive(Debug, Clone, PartialEq)]
pub struct Shipment {
    pub id: String,
    pub mass_kg: f64,
    pub distance_km: f64,
}

impl Shipment {
    /// Toneladas-kilómetro del envío.
    pub fn tkm(&self) -> f64 {
        self.mass_kg / 1000.0 * self.distance_km
    }
}

#[derive(Debug, Clone, PartialEq)]
pub struct Trip {
    pub shipments: Vec<Shipment>,
    pub basis: Basis,
}

#[derive(Debug, Clone, PartialEq)]
pub struct Allocation {
    pub shipment: String,
    pub tkm: f64,
    pub wtw_g: u64,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Method {
    PrimaryFuel,
    DefaultIntensity,
}

#[derive(Debug, Clone, PartialEq)]
pub struct TripEmissions {
    pub method: Method,
    pub from: FactorSource,
    /// Well-to-wheel, en gramos de CO₂e.
    pub wtw_g: u64,
    /// Tank-to-wheel y well-to-tank: solo con dato primario.
    pub ttw_g: Option<u64>,
    pub wtt_g: Option<u64>,
    pub tkm: f64,
    /// g CO₂e por t·km.
    pub intensity_g_per_tkm: f64,
    pub allocations: Vec<Allocation>,
}

fn valid(v: f64) -> bool {
    v.is_finite() && v >= 0.0
}

/// Gramos enteros, redondeando. Los valores ya se validaron como finitos y no
/// negativos; un viaje no emite más de 2^53 g.
fn grams(kg: f64) -> u64 {
    (kg * 1000.0).round() as u64
}

pub fn calculate(trip: &Trip) -> Result<TripEmissions, Error> {
    if trip.shipments.is_empty() {
        return Err(Error::NoShipments);
    }
    for s in &trip.shipments {
        for (field, v) in [("mass_kg", s.mass_kg), ("distance_km", s.distance_km)] {
            if !valid(v) {
                return Err(Error::InvalidShipment {
                    shipment: s.id.clone(),
                    field,
                });
            }
        }
    }
    let tkms: Vec<f64> = trip.shipments.iter().map(Shipment::tkm).collect();
    let total_tkm: f64 = tkms.iter().sum();
    if total_tkm <= 0.0 {
        return Err(Error::NoActivity);
    }

    let (method, from, wtw_g, ttw_g, wtt_g) = match &trip.basis {
        Basis::Fuel { used, factor } => {
            for (name, v) in [
                ("fuel_used", *used),
                ("ttw_kg_per_unit", factor.ttw_kg_per_unit),
                ("wtt_kg_per_unit", factor.wtt_kg_per_unit),
            ] {
                if !valid(v) {
                    return Err(Error::InvalidValue(name));
                }
            }
            let ttw = grams(used * factor.ttw_kg_per_unit);
            let wtt = grams(used * factor.wtt_kg_per_unit);
            (
                Method::PrimaryFuel,
                factor.from.clone(),
                ttw + wtt,
                Some(ttw),
                Some(wtt),
            )
        }
        Basis::Intensity {
            wtw_g_per_tkm, from, ..
        } => {
            if !valid(*wtw_g_per_tkm) {
                return Err(Error::InvalidValue("wtw_g_per_tkm"));
            }
            (
                Method::DefaultIntensity,
                from.clone(),
                (total_tkm * wtw_g_per_tkm).round() as u64,
                None,
                None,
            )
        }
    };

    let shares = largest_remainder(wtw_g, &tkms, total_tkm);
    let allocations = trip
        .shipments
        .iter()
        .zip(&tkms)
        .zip(shares)
        .map(|((s, tkm), g)| Allocation {
            shipment: s.id.clone(),
            tkm: *tkm,
            wtw_g: g,
        })
        .collect();

    Ok(TripEmissions {
        method,
        from,
        wtw_g,
        ttw_g,
        wtt_g,
        tkm: total_tkm,
        intensity_g_per_tkm: wtw_g as f64 / total_tkm,
        allocations,
    })
}

/// Reparte `total` gramos en proporción a los pesos, en enteros, de modo que la
/// suma sea exactamente `total` (método del resto mayor). Ante restos iguales
/// gana el primero, así el resultado es determinista.
fn largest_remainder(total: u64, weights: &[f64], sum: f64) -> Vec<u64> {
    let exact: Vec<f64> = weights.iter().map(|w| total as f64 * w / sum).collect();
    let mut out: Vec<u64> = exact.iter().map(|x| x.floor() as u64).collect();
    let assigned: u64 = out.iter().sum();
    let mut order: Vec<usize> = (0..weights.len()).collect();
    order.sort_by(|&a, &b| {
        let ra = exact[a] - exact[a].floor();
        let rb = exact[b] - exact[b].floor();
        rb.total_cmp(&ra).then(a.cmp(&b))
    });
    for &i in order.iter().cycle().take(total.saturating_sub(assigned) as usize) {
        out[i] += 1;
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    fn sample() -> FactorSource {
        FactorSource {
            source: "muestra".into(),
            version: "prueba".into(),
        }
    }

    fn diesel() -> FuelFactor {
        // Valores de prueba del orden de los del GLEC Framework; no son oficiales.
        FuelFactor {
            fuel: "diésel".into(),
            unit: FuelUnit::Litre,
            ttw_kg_per_unit: 2.7,
            wtt_kg_per_unit: 0.7,
            from: sample(),
        }
    }

    fn ship(id: &str, mass_kg: f64, distance_km: f64) -> Shipment {
        Shipment {
            id: id.into(),
            mass_kg,
            distance_km,
        }
    }

    #[test]
    fn primary_fuel_gives_ttw_wtt_and_wtw() {
        let trip = Trip {
            shipments: vec![ship("a", 10_000.0, 400.0)],
            basis: Basis::Fuel {
                used: 120.0,
                factor: diesel(),
            },
        };
        let r = calculate(&trip).unwrap();
        assert_eq!(r.method, Method::PrimaryFuel);
        assert_eq!(r.ttw_g, Some(324_000));
        assert_eq!(r.wtt_g, Some(84_000));
        assert_eq!(r.wtw_g, 408_000);
        assert!((r.tkm - 4_000.0).abs() < 1e-9);
        assert!((r.intensity_g_per_tkm - 102.0).abs() < 1e-9);
        assert!(r.from.is_sample());
    }

    #[test]
    fn default_intensity_uses_tonne_kilometres() {
        let trip = Trip {
            shipments: vec![ship("a", 2_000.0, 100.0), ship("b", 3_000.0, 100.0)],
            basis: Basis::Intensity {
                wtw_g_per_tkm: 80.0,
                vehicle: "rígido 12 t".into(),
                from: sample(),
            },
        };
        let r = calculate(&trip).unwrap();
        assert_eq!(r.method, Method::DefaultIntensity);
        assert_eq!(r.wtw_g, 40_000);
        assert_eq!(r.ttw_g, None);
        assert_eq!(
            r.allocations.iter().map(|a| a.wtw_g).collect::<Vec<_>>(),
            vec![16_000, 24_000]
        );
    }

    #[test]
    fn allocation_follows_mass_and_distance() {
        // b pesa lo mismo que a pero va el doble de lejos: carga el doble.
        let trip = Trip {
            shipments: vec![
                ship("a", 1_000.0, 100.0),
                ship("b", 1_000.0, 200.0),
                ship("c", 0.0, 300.0),
            ],
            basis: Basis::Fuel {
                used: 30.0,
                factor: diesel(),
            },
        };
        let r = calculate(&trip).unwrap();
        let g: Vec<u64> = r.allocations.iter().map(|a| a.wtw_g).collect();
        assert_eq!(g, vec![34_000, 68_000, 0]);
        assert_eq!(g.iter().sum::<u64>(), r.wtw_g);
    }

    #[test]
    fn rounding_residue_is_assigned_deterministically() {
        assert_eq!(largest_remainder(10, &[1.0, 1.0, 1.0], 3.0), vec![4, 3, 3]);
        assert_eq!(largest_remainder(2, &[1.0, 1.0, 1.0], 3.0), vec![1, 1, 0]);
        assert_eq!(largest_remainder(0, &[1.0, 2.0], 3.0), vec![0, 0]);
    }

    #[test]
    fn rejects_invalid_input() {
        let basis = Basis::Fuel {
            used: 10.0,
            factor: diesel(),
        };
        let trip = |s: Vec<Shipment>| Trip {
            shipments: s,
            basis: basis.clone(),
        };
        assert_eq!(calculate(&trip(vec![])), Err(Error::NoShipments));
        assert_eq!(
            calculate(&trip(vec![ship("a", -1.0, 10.0)])),
            Err(Error::InvalidShipment {
                shipment: "a".into(),
                field: "mass_kg"
            })
        );
        assert_eq!(
            calculate(&trip(vec![ship("a", 1.0, f64::NAN)])),
            Err(Error::InvalidShipment {
                shipment: "a".into(),
                field: "distance_km"
            })
        );
        assert_eq!(calculate(&trip(vec![ship("a", 0.0, 10.0)])), Err(Error::NoActivity));
        let bad = Trip {
            shipments: vec![ship("a", 1.0, 1.0)],
            basis: Basis::Fuel {
                used: f64::INFINITY,
                factor: diesel(),
            },
        };
        assert_eq!(calculate(&bad), Err(Error::InvalidValue("fuel_used")));
    }

    proptest! {
        #[test]
        fn allocation_conserves_the_trip_total(
            shipments in prop::collection::vec((0.0f64..40_000.0, 0.0f64..2_000.0), 1..30),
            fuel in 0.0f64..2_000.0,
        ) {
            let shipments: Vec<Shipment> = shipments.iter().enumerate().map(|(i, (m, d))| ship(&i.to_string(), *m, *d)).collect();
            prop_assume!(shipments.iter().map(Shipment::tkm).sum::<f64>() > 0.0);
            let r = calculate(&Trip { shipments, basis: Basis::Fuel { used: fuel, factor: diesel() } }).unwrap();
            prop_assert_eq!(r.allocations.iter().map(|a| a.wtw_g).sum::<u64>(), r.wtw_g);
            prop_assert_eq!(r.ttw_g.unwrap() + r.wtt_g.unwrap(), r.wtw_g);
            for a in &r.allocations {
                // Nadie recibe más de un gramo por encima de su parte exacta.
                let exact = r.wtw_g as f64 * a.tkm / r.tkm;
                prop_assert!((a.wtw_g as f64 - exact).abs() <= 1.0 + 1e-6);
            }
        }
    }
}
