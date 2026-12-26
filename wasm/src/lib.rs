//! `calculate(json)` para el navegador: recibe y devuelve JSON con la misma
//! forma que el paquete de Python y el servicio HTTP (`huella-json`).

use wasm_bindgen::prelude::*;

/// Calcula un viaje. Devuelve el resultado en JSON o lanza un error con el
/// mensaje en español.
#[wasm_bindgen]
pub fn calculate(json: &str) -> Result<String, JsError> {
    huella_json::calculate(json).map_err(|e| JsError::new(&e))
}
