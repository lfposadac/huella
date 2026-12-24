# Arquitectura

```
web (React) ─┬─► API (Go) ─► PostgreSQL
             │      └─► huella-emissions vía FFI de C o servicio
             └─► huella-emissions en WebAssembly (simulador en el navegador)

python/ (PyO3) ─► huella-emissions   (análisis de datos y notebooks)
```

| Pieza | Responsabilidad | Fase |
| --- | --- | --- |
| `crates/emissions` | Cálculo de emisiones de un viaje y asignación a envíos; sin red, sin base, sin reloj | 1 |
| `python/` | Paquete de Python con el mismo cálculo (PyO3 + maturin) | 2 |
| `web/` | Consola y simulador; el simulador corre el cálculo en WebAssembly | 2 |
| `api/` | Vehículos, rutas, viajes, envíos y factores; guarda cada resultado con el factor que usó | 3 |

## Por qué una sola librería

Un mismo viaje no puede dar dos huellas distintas según dónde se calcule. Si la fórmula vive en Go, en Python y en TypeScript, tarde o temprano se separan. Con una librería en Rust compilada para cada destino, la cifra que ve el cliente en el navegador es la misma que sale en el reporte ([ADR 0001](adr/0001-un-solo-calculo-en-rust.md)).
