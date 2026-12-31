# Huella

Logística para empresas de transporte de carga que calcula las emisiones de cada viaje y de cada envío: rutas, envíos y huella de carbono, con la metodología de ISO 14083 y el GLEC Framework.

> **Proyecto de portafolio** con datos ficticios. Trae el factor oficial de la red eléctrica de Colombia (UPME, 2019 a 2024); los de diésel y GNV todavía son una muestra marcada como tal, que no entra a los reportes, hasta cargar los del GLEC Framework. Cada cálculo guarda la fuente y la versión del factor que usó.

**In English:** Huella is logistics software for freight carriers that works out the greenhouse-gas emissions of every trip and allocates them to each shipment following ISO 14083 and the GLEC Framework. The calculation lives in one Rust crate that already runs from Python and in the browser (WebAssembly); a Go API stores clients, emission factors with validity periods, vehicle and route catalogs, trips and per-client and per-vehicle reports. Same crate, same number everywhere.

## Qué hace

- **Viajes y envíos:** un viaje lleva varios envíos; cada envío recorre su propio tramo.
- **Emisiones del viaje:** con el combustible real consumido (dato primario) o, si no lo hay, con la intensidad por tonelada-kilómetro del tipo de vehículo (dato por defecto). Se reportan *well-to-wheel* (WTW), con su parte *tank-to-wheel* (TTW) y *well-to-tank* (WTT).
- **Asignación a cada envío:** por toneladas-kilómetro, como pide ISO 14083 para carretera: el envío que más pesa y más lejos va carga más emisiones, y la suma de los envíos es exactamente la del viaje.
- **Intensidad:** gramos de CO₂e por tonelada-kilómetro, para comparar viajes, rutas y vehículos.

![Simulador en el navegador: emisiones del viaje, la ruta de cada envío y la asignación por toneladas-kilómetro](docs/img/simulador.png)

## Estado

Hecho: el cálculo en Rust, la tabla de factores con vigencia, el paquete de Python, el simulador en el navegador (la misma librería compilada a WebAssembly) y la API en Go con catálogos de vehículos y rutas, viajes, envíos y reportes por cliente y por vehículo, que calcula con el mismo código a través de un servicio de Rust. Pruébalo en <https://lfposadac.github.io/huella/>. Sigue la consola de operación sobre la API. El plan está en [docs/roadmap.md](docs/roadmap.md).

## Pruébalo

```bash
cd web && npm install && npm run dev       # simulador en el navegador
```

```python
from huella import calculate               # cd python && maturin develop

calculate(
    shipments=[{"id": "a", "mass_kg": 10_000, "distance_km": 400}],
    intensity={"wtw_g_per_tkm": 80, "vehicle": "rígido 12 t", "source": "muestra", "version": "prueba"},
)
```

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
