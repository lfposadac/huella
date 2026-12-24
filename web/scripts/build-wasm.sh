#!/bin/sh
# Compila el cálculo de Rust a WebAssembly para el navegador. Requiere el
# target wasm32-unknown-unknown y wasm-bindgen-cli de la misma versión que el
# crate (wasm/Cargo.toml).
set -eu
cd "$(dirname "$0")/../.."
cargo build -p huella-wasm --target wasm32-unknown-unknown --release --locked
wasm-bindgen target/wasm32-unknown-unknown/release/huella_wasm.wasm --target web --out-dir web/src/wasm
