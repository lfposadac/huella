# Hoja de ruta

## Fase 1: cálculo

- [x] Documentación, metodología y CI
- [x] Emisiones de un viaje (dato primario y por defecto) y asignación por toneladas-kilómetro
- [x] Tabla de factores con versión y vigencia (CSV validado, sin periodos solapados)
- [x] Tabla oficial de la red eléctrica de Colombia (UPME, 2019 a 2024), en el simulador y cargable en la API (`scripts/load-factors.py`)
- [ ] Diésel y GNV oficiales: WTT del GLEC Framework y TTW de la mezcla de biodiésel vigente

## Fase 2: en todas partes

- [x] Paquete de Python (PyO3): `huella.calculate` con diccionarios
- [x] WebAssembly y simulador en el navegador (`web/`), publicado en GitHub Pages

## Fase 3: operación

- [x] API en Go: clientes, factores con vigencia, viajes y envíos, calculados por el servicio de Rust
- [x] Vehículos y rutas como catálogos: el viaje los referencia, guarda el vehículo como era ese día, exige el combustible del vehículo y toma la distancia de la ruta; reporte por vehículo con su intensidad
- [x] Reporte por cliente y por periodo, sin los envíos calculados con factores de muestra
- [ ] Consola de operación en la web (viajes y reportes) y despliegue de la API
