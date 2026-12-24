# Desarrollo

Requisitos: Rust estable (1.85 o más reciente).

```bash
cargo test --workspace
cargo clippy --workspace --all-targets -- -D warnings
cargo fmt --all --check
scripts/check-links.sh
```

Las pruebas de propiedades (`proptest`) generan viajes al azar y comprueban que la asignación conserva el total y que ningún envío recibe emisiones negativas.

## Python

```bash
cd python
python -m venv .venv
.venv/bin/pip install maturin pytest
VIRTUAL_ENV=$PWD/.venv .venv/bin/maturin develop
.venv/bin/python -m pytest
```

```python
from huella import calculate

calculate(
    shipments=[{"id": "a", "mass_kg": 10_000, "distance_km": 400}],
    intensity={"wtw_g_per_tkm": 80, "vehicle": "rígido 12 t", "source": "muestra", "version": "prueba"},
)
```

El módulo es la misma librería de Rust: no hay una segunda implementación en Python.

## Simulador web

Requiere el target `wasm32-unknown-unknown` (`rustup target add wasm32-unknown-unknown`) y `wasm-bindgen-cli` de la misma versión que fija `wasm/Cargo.toml` (`cargo install wasm-bindgen-cli --version 0.2.130 --locked`).

```bash
cd web
npm install
npm run dev     # compila el cálculo a WebAssembly y abre el simulador
npm test        # el mismo caso de prueba que la librería y el paquete de Python
```
