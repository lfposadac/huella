# Arquitectura

```
web (React) ─┬─► API (Go) ─► PostgreSQL
             │      └─► huella-http (Rust, sin estado) ─► huella-emissions
             └─► huella-emissions en WebAssembly (simulador en el navegador)

python/ (PyO3) ─► huella-emissions   (análisis de datos y notebooks)
```

| Pieza | Responsabilidad | Fase |
| --- | --- | --- |
| `crates/emissions` | Cálculo de emisiones de un viaje y asignación a envíos; sin red, sin base, sin reloj | 1 |
| `python/` | Paquete de Python con el mismo cálculo (PyO3 + maturin) | 2 |
| `web/` | Consola y simulador; el simulador corre el cálculo en WebAssembly | 2 |
| `crates/json` | Entrada y salida JSON del cálculo, la misma para el simulador y el servicio | 2 |
| `crates/http` | Servicio HTTP sin estado del cálculo (`POST /v1/calculate`), con token | 3 |
| `api/` | Clientes, factores con vigencia, catálogos de vehículos y rutas, viajes con sus envíos y reportes por cliente y por vehículo; guarda cada resultado con el factor que usó. Contrato en `api/openapi.yaml` | 3 |

La API llama al servicio de Rust por HTTP, como Clutch con su motor de brackets, en lugar de enlazar la librería con FFI de C: el FFI exigiría `unsafe`, que el repositorio prohíbe (AGENTS.md, regla 7).

## Por qué una sola librería

Un mismo viaje no puede dar dos huellas distintas según dónde se calcule. Si la fórmula vive en Go, en Python y en TypeScript, tarde o temprano se separan. Con una librería en Rust compilada para cada destino, la cifra que ve el cliente en el navegador es la misma que sale en el reporte ([ADR 0001](adr/0001-un-solo-calculo-en-rust.md)).
