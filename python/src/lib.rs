//! Módulo `huella._huella`: expone `calculate` con diccionarios de Python.

use huella_emissions::{Basis, FactorSource, FuelFactor, FuelUnit, Method, Shipment, Trip};
use pyo3::exceptions::PyValueError;
use pyo3::prelude::*;
use pyo3::types::{PyDict, PyList};

fn req<'py, T: for<'a> FromPyObject<'a, 'py>>(d: &Bound<'py, PyDict>, key: &str) -> PyResult<T> {
    d.get_item(key)?
        .ok_or_else(|| PyValueError::new_err(format!("falta «{key}»")))?
        .extract()
        .map_err(|_| PyValueError::new_err(format!("«{key}» tiene un tipo inválido")))
}

fn source(d: &Bound<'_, PyDict>) -> PyResult<FactorSource> {
    Ok(FactorSource {
        source: req(d, "source")?,
        version: req(d, "version")?,
    })
}

/// Calcula las emisiones de un viaje y su asignación a cada envío.
///
/// Recibe los envíos y exactamente una de dos bases: `fuel` (dato primario:
/// combustible usado y factores TTW/WTT) o `intensity` (dato por defecto:
/// g CO₂e por t·km del tipo de vehículo). Devuelve gramos enteros de CO₂e.
#[pyfunction]
#[pyo3(signature = (shipments, fuel=None, intensity=None))]
fn calculate<'py>(
    py: Python<'py>,
    shipments: &Bound<'py, PyList>,
    fuel: Option<&Bound<'py, PyDict>>,
    intensity: Option<&Bound<'py, PyDict>>,
) -> PyResult<Bound<'py, PyDict>> {
    let shipments = shipments
        .iter()
        .map(|s| {
            let d = s
                .cast::<PyDict>()
                .map_err(|_| PyValueError::new_err("cada envío es un diccionario"))?;
            Ok(Shipment {
                id: req(d, "id")?,
                mass_kg: req(d, "mass_kg")?,
                distance_km: req(d, "distance_km")?,
            })
        })
        .collect::<PyResult<Vec<_>>>()?;
    let basis = match (fuel, intensity) {
        (Some(f), None) => {
            let unit = match req::<String>(f, "unit")?.as_str() {
                "litre" => FuelUnit::Litre,
                "kilogram" => FuelUnit::Kilogram,
                "kwh" => FuelUnit::KilowattHour,
                other => return Err(PyValueError::new_err(format!("unidad desconocida: {other}"))),
            };
            Basis::Fuel {
                used: req(f, "used")?,
                factor: FuelFactor {
                    fuel: req(f, "fuel")?,
                    unit,
                    ttw_kg_per_unit: req(f, "ttw_kg_per_unit")?,
                    wtt_kg_per_unit: req(f, "wtt_kg_per_unit")?,
                    from: source(f)?,
                },
            }
        }
        (None, Some(i)) => Basis::Intensity {
            wtw_g_per_tkm: req(i, "wtw_g_per_tkm")?,
            vehicle: req(i, "vehicle")?,
            from: source(i)?,
        },
        _ => return Err(PyValueError::new_err("pasa exactamente una base: fuel o intensity")),
    };

    let r =
        huella_emissions::calculate(&Trip { shipments, basis }).map_err(|e| PyValueError::new_err(e.to_string()))?;
    let out = PyDict::new(py);
    out.set_item(
        "method",
        match r.method {
            Method::PrimaryFuel => "primary_fuel",
            Method::DefaultIntensity => "default_intensity",
        },
    )?;
    out.set_item("source", &r.from.source)?;
    out.set_item("version", &r.from.version)?;
    out.set_item("sample", r.from.is_sample())?;
    out.set_item("wtw_g", r.wtw_g)?;
    out.set_item("ttw_g", r.ttw_g)?;
    out.set_item("wtt_g", r.wtt_g)?;
    out.set_item("tkm", r.tkm)?;
    out.set_item("intensity_g_per_tkm", r.intensity_g_per_tkm)?;
    let allocations = PyList::empty(py);
    for a in &r.allocations {
        let d = PyDict::new(py);
        d.set_item("shipment", &a.shipment)?;
        d.set_item("tkm", a.tkm)?;
        d.set_item("wtw_g", a.wtw_g)?;
        allocations.append(d)?;
    }
    out.set_item("allocations", allocations)?;
    Ok(out)
}

#[pymodule]
fn _huella(m: &Bound<'_, PyModule>) -> PyResult<()> {
    m.add_function(wrap_pyfunction!(calculate, m)?)
}
