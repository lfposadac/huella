# Desarrollo

Requisitos: Rust estable (1.85 o más reciente).

```bash
cargo test --workspace
cargo clippy --workspace --all-targets -- -D warnings
cargo fmt --all --check
scripts/check-links.sh
```

Las pruebas de propiedades (`proptest`) generan viajes al azar y comprueban que la asignación conserva el total y que ningún envío recibe emisiones negativas.
