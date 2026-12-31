# Metodología

Huella sigue **ISO 14083:2023** (cuantificación y reporte de emisiones de gases de efecto invernadero de las operaciones de cadenas de transporte) y el **GLEC Framework** del Smart Freight Centre, que la implementa en la práctica y publica factores por defecto.

## Alcance

- Gases de efecto invernadero en **CO₂ equivalente (CO₂e)**.
- **Well-to-wheel (WTW)** = **well-to-tank (WTT)**, la producción y distribución del combustible, + **tank-to-wheel (TTW)**, la combustión en el vehículo. Se reportan los tres.
- Fase 1: transporte por carretera. Cada viaje es un *elemento de la cadena de transporte*.

## Emisiones del viaje

Con **dato primario** (el combustible que se consumió, de la tanqueada o de la telemetría):

```
E_ttw = combustible × factor_ttw
E_wtt = combustible × factor_wtt
E_wtw = E_ttw + E_wtt
```

Sin consumo real, con **dato por defecto** del tipo de vehículo:

```
E_wtw = toneladas·kilómetro del viaje × intensidad_wtw (g CO₂e / t·km)
```

El dato primario es preferible: ya incluye los kilómetros en vacío y la carga real. Cada resultado dice cuál de los dos se usó.

## Asignación a cada envío

Un viaje lleva varios envíos. ISO 14083 asigna las emisiones del elemento de transporte a cada envío en proporción a su actividad de transporte; en carretera, en **toneladas-kilómetro**:

```
tkm_envío      = masa_envío (t) × distancia_envío (km)
E_envío        = E_viaje × tkm_envío / Σ tkm
intensidad     = E_viaje / Σ tkm      (g CO₂e / t·km)
```

La suma de lo asignado es exactamente la emisión del viaje: el último envío recibe el residuo del redondeo.

## Factores

Los factores son datos con fuente, versión y unidad (litro, kilogramo o kWh). Valores de referencia del GLEC Framework para diésel, solo como orden de magnitud: alrededor de 2,7 kg CO₂e/L TTW y 3,4 a 3,5 kg CO₂e/L WTW según la versión. **No se usan sin cargar la tabla oficial vigente**; para Colombia, los factores de los combustibles nacionales (con su mezcla de biodiésel) los publica la UPME.

La tabla se carga como CSV (`fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to`) con `huella_emissions::table::FactorTable::parse_csv`, junto con su fuente y versión. Cada fila tiene un periodo de vigencia; los periodos de un mismo combustible no se pueden solapar, así que para la fecha de un viaje hay un solo factor. El factor que entrega la tabla lleva la fuente y la versión, y el resultado del cálculo las guarda. Si una fila está mal, la tabla completa se rechaza.

El repositorio trae dos tablas:

| Tabla | Fuente | Sirve para reportes |
| --- | --- | --- |
| [data/factores-upme-electricidad.csv](../data/factores-upme-electricidad.csv) | UPME: factor de emisión del Sistema Interconectado Nacional para inventarios de GEI, 2019 a 2024 | Sí |
| [data/factores-muestra.csv](../data/factores-muestra.csv) | Muestra: órdenes de magnitud para diésel, GNV y electricidad | No |

`scripts/load-factors.py` carga una tabla en la API (`POST /v1/factors`) con su fuente y su versión.

### Electricidad

Un camión eléctrico no emite en el tubo de escape: su TTW es cero y todo el factor de la red va en WTT. Para Colombia se usa el factor de la red para inventarios de GEI que publica la UPME cada año (0,220 kg CO₂e/kWh para 2024, Resolución UPME 000085 de 2026). El factor de un año aplica a los viajes de ese año y el último publicado sigue vigente hasta el siguiente.

Límites: el factor de la UPME cubre las emisiones de la generación del Sistema Interconectado Nacional; no incluye las pérdidas de transmisión y distribución ni la cadena de suministro de los combustibles de las térmicas. Un reporte que necesite esas partes las agrega como otra fila de la tabla, con su fuente.

### Pendiente: diésel y gas natural vehicular

- **WTT**: los factores de producción y distribución de combustibles salen del GLEC Framework, que se descarga con registro en el sitio del Smart Freight Centre. Hasta leerlo en esa fuente, diésel y GNV siguen como muestra.
- **TTW del diésel colombiano**: depende de la mezcla con biodiésel vigente y de cómo se reporte el CO₂ biogénico; los datos de composición de la calculadora FECOC de la UPME (por ejemplo, «Diesel B2») no corresponden a la mezcla actual.

## Fuentes

- ISO 14083:2023, *Greenhouse gases — Quantification and reporting of greenhouse gas emissions arising from transport chain operations*: <https://www.iso.org/standard/78864.html>
- Smart Freight Centre, *GLEC Framework*: <https://www.smartfreightcentre.org/en/our-programs/emissions-accounting/global-logistics-emissions-council/>
- UPME, Resolución 000085 del 23 de febrero de 2026, factor de emisión del SIN del año 2024: <https://docs.upme.gov.co/Normatividad/085_2026.pdf> (verificada el 31 de diciembre de 2026)
- UPME, calculadora FECOC, factores de la red 2009 a 2023: <https://app.upme.gov.co/Calculadora_Emisiones1/new/calculadora.html> (verificada el 31 de diciembre de 2026)
