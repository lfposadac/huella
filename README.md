# Huella

Logística para empresas de transporte de carga que calcula las emisiones de cada viaje y de cada envío: rutas, envíos y huella de carbono, con la metodología de ISO 14083 y el GLEC Framework.

> **Proyecto de portafolio** con datos ficticios. Los factores de emisión que trae son una muestra marcada como tal: para reportar de verdad se cargan los de la fuente oficial vigente (GLEC Framework, UPME para combustibles en Colombia) y cada cálculo guarda la versión del factor que usó.

**In English:** Huella is logistics software for freight carriers that works out the greenhouse-gas emissions of every trip and allocates them to each shipment following ISO 14083 and the GLEC Framework. The calculation lives in one Rust crate used from the Go API, from Python (data analysis) and from the browser (WebAssembly), so the number is the same everywhere.

## Qué hace

- **Viajes y envíos:** un viaje lleva varios envíos; cada envío recorre su propio tramo.
- **Emisiones del viaje:** con el combustible real consumido (dato primario) o, si no lo hay, con la intensidad por tonelada-kilómetro del tipo de vehículo (dato por defecto). Se reportan *well-to-wheel* (WTW), con su parte *tank-to-wheel* (TTW) y *well-to-tank* (WTT).
- **Asignación a cada envío:** por toneladas-kilómetro, como pide ISO 14083 para carretera: el envío que más pesa y más lejos va carga más emisiones, y la suma de los envíos es exactamente la del viaje.
- **Intensidad:** gramos de CO₂e por tonelada-kilómetro, para comparar viajes, rutas y vehículos.

## Estado

Fase 1 en curso: el núcleo de cálculo en Rust. El plan está en [docs/roadmap.md](docs/roadmap.md).

## Documentación

| Documento | Contenido |
| --- | --- |
| [docs/methodology.md](docs/methodology.md) | Fórmulas, unidades y asignación, con sus fuentes |
| [docs/architecture.md](docs/architecture.md) | Piezas y por qué el cálculo es una sola librería |
| [docs/roadmap.md](docs/roadmap.md) | Fases |
| [docs/development.md](docs/development.md) | Cómo correrlo y probarlo |
| [docs/ui.md](docs/ui.md) | Diseño de la interfaz del simulador |
| [docs/adr/](docs/adr/) | Decisiones de arquitectura |

## Contacto

Luis Fernando Posada Cano · luisposadacano12@gmail.com · [LinkedIn](https://www.linkedin.com/in/luis-fernando-posada-cano-202657168)

Las vulnerabilidades se reportan según [SECURITY.md](SECURITY.md).
