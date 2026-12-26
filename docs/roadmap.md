# Hoja de ruta

## Fase 1: cálculo

- [x] Documentación, metodología y CI
- [x] Emisiones de un viaje (dato primario y por defecto) y asignación por toneladas-kilómetro
- [x] Tabla de factores con versión y vigencia (CSV validado, sin periodos solapados)
- [ ] Cargar la tabla oficial verificada (GLEC Framework y UPME)

## Fase 2: en todas partes

- [x] Paquete de Python (PyO3): `huella.calculate` con diccionarios
- [x] WebAssembly y simulador en el navegador (`web/`), publicado en GitHub Pages

## Fase 3: operación

- [x] API en Go: clientes, factores con vigencia, viajes y envíos, calculados por el servicio de Rust
- [ ] Vehículos y rutas como catálogos (hoy el viaje guarda el vehículo como texto)
- [x] Reporte por cliente y por periodo, sin los envíos calculados con factores de muestra
- [ ] Consola de operación en la web (viajes y reportes) y despliegue de la API
