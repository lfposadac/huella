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

El repositorio trae [data/factores-muestra.csv](../data/factores-muestra.csv), marcada como `muestra`, para probar el flujo. No sirve para reportes.

## Fuentes

- ISO 14083:2023, *Greenhouse gases — Quantification and reporting of greenhouse gas emissions arising from transport chain operations*: <https://www.iso.org/standard/78864.html>
- Smart Freight Centre, *GLEC Framework*: <https://www.smartfreightcentre.org/en/our-programs/emissions-accounting/global-logistics-emissions-council/>

Pendiente: verificar la tabla vigente del GLEC Framework y los factores de la UPME antes de usar factores que no sean de muestra.
