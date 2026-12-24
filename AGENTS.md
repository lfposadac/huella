# AGENTS.md

Guía para agentes de IA (Claude Code, Codex, Cursor…) que trabajan en Huella.

## Qué es

Logística con cálculo de emisiones para transporte de carga, proyecto de portafolio con datos ficticios. El cálculo vive en `crates/emissions` (Rust) y se usa desde la API en Go (`api/`), desde Python (`python/`, con PyO3) y desde el navegador (`web/`, con WebAssembly). Arquitectura en [docs/architecture.md](docs/architecture.md); fórmulas en [docs/methodology.md](docs/methodology.md).

## Reglas que no se rompen

1. **Un solo cálculo:** las fórmulas de emisiones existen solo en `crates/emissions`. Ninguna otra pieza recalcula emisiones; las llama.
2. **Factores como datos:** los factores de emisión son tablas con fuente, versión y vigencia. Cada resultado guarda el factor exacto que usó. Ningún factor queda escrito como constante en el código, salvo en las pruebas.
3. **Muestras marcadas:** un factor que no se verificó en la fuente oficial lleva `source = "muestra"` y no se usa en reportes.
4. **Conservación:** la suma de lo asignado a los envíos es igual a la emisión del viaje. Una prueba de propiedades lo verifica.
5. **Unidades explícitas:** kilogramos, kilómetros, litros y kg CO₂e van en el nombre del campo (`mass_kg`, `distance_km`). Nada de cifras sin unidad.
6. **Normas:** un cambio de metodología cita la sección de ISO 14083 o del GLEC Framework y actualiza `docs/methodology.md`.
7. **Rust:** `unsafe` prohibido, sin `unwrap` fuera de pruebas, `cargo clippy -- -D warnings` y `cargo fmt`.
8. **Idiomas:** código e identificadores en inglés; documentación e interfaz en español (con inglés en la interfaz).
9. **PRs pequeños** con commits convencionales y sus pruebas.

## Al terminar

Reporta qué cambió, qué pruebas corriste y su resultado, y lo que no pudiste verificar.
