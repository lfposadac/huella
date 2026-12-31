export type Lang = 'es' | 'en'

const en: Record<string, string> = {
  'Simulador de emisiones': 'Emissions simulator',
  'Calcula la huella de carbono de un viaje de carga y repártela entre sus envíos, con ISO 14083.':
    'Work out the carbon footprint of a freight trip and allocate it to its shipments, following ISO 14083.',
  'Base del cálculo': 'Calculation basis',
  'Combustible real (dato primario)': 'Actual fuel (primary data)',
  'Intensidad del vehículo (dato por defecto)': 'Vehicle intensity (default data)',
  'Combustible usado (litros)': 'Fuel used (litres)',
  'Energía del vehículo': 'Vehicle energy',
  'Diésel': 'Diesel',
  'Eléctrico, red de Colombia': 'Electric, Colombian grid',
  'Energía cargada (kWh)': 'Energy charged (kWh)',
  'Factor de la red (kg CO₂e por kWh)': 'Grid factor (kg CO₂e per kWh)',
  'Factor oficial de la UPME para inventarios de GEI (Resolución 085 de 2026, factor del año 2024), vigente hasta que se publique el siguiente. Cubre la generación; no incluye pérdidas de la red.':
    'Official UPME factor for GHG inventories (Resolution 085 of 2026, 2024 factor), in force until the next one is published. It covers generation; grid losses are not included.',
  'Factor TTW (kg CO₂e por litro)': 'TTW factor (kg CO₂e per litre)',
  'Factor WTT (kg CO₂e por litro)': 'WTT factor (kg CO₂e per litre)',
  'Intensidad WTW (g CO₂e por t·km)': 'WTW intensity (g CO₂e per t·km)',
  'Envíos': 'Shipments',
  'Envío': 'Shipment',
  'Masa (kg)': 'Mass (kg)',
  'Distancia (km)': 'Distance (km)',
  'Agregar envío': 'Add shipment',
  'Quitar': 'Remove',
  'Resultado': 'Result',
  'Emisiones del viaje (WTW)': 'Trip emissions (WTW)',
  'Combustión (TTW)': 'Combustion (TTW)',
  'Producción del combustible (WTT)': 'Fuel production (WTT)',
  'Actividad': 'Activity',
  'Intensidad': 'Intensity',
  'Asignación por toneladas-kilómetro': 'Allocation by tonne-kilometres',
  'Factores de muestra: sirven para probar, no para reportar. Para reportar se cargan los factores oficiales vigentes (GLEC Framework, UPME).':
    'Sample factors: fine for trying things out, not for reporting. Reporting uses the current official factors (GLEC Framework, UPME).',
  'El cálculo corre en tu navegador con la misma librería de Rust que usa toda Huella.':
    'The calculation runs in your browser with the same Rust library used across Huella.',
  'Cargando el cálculo…': 'Loading the calculation…',
  'Simulador': 'Simulator',
  'Manifiesto de envíos': 'Shipment manifest',
  'Ruta': 'Route',
  'Cada línea es un envío: el largo es su distancia y el grosor, su masa.': 'Each line is a shipment: its length is the distance and its thickness the mass.',
  'Origen': 'Origin',
  'Destino': 'Destination',
  'Participación': 'Share',
}

export function translate(lang: Lang, text: string): string {
  return lang === 'en' ? (en[text] ?? text) : text
}

export const keys = Object.keys(en)
