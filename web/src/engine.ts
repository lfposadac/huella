import init, { calculate as wasmCalculate } from './wasm/huella_wasm.js'

// Mismos nombres y unidades que el paquete de Python y la librería de Rust.
export interface Shipment {
  id: string
  mass_kg: number
  distance_km: number
}

export interface Fuel {
  fuel: string
  unit: 'litre' | 'kilogram' | 'kwh'
  used: number
  ttw_kg_per_unit: number
  wtt_kg_per_unit: number
  source: string
  version: string
}

export interface Intensity {
  wtw_g_per_tkm: number
  vehicle: string
  source: string
  version: string
}

export type Input = { shipments: Shipment[] } & ({ fuel: Fuel; intensity?: never } | { intensity: Intensity; fuel?: never })

export interface Result {
  method: 'primary_fuel' | 'default_intensity'
  source: string
  version: string
  sample: boolean
  wtw_g: number
  ttw_g: number | null
  wtt_g: number | null
  tkm: number
  intensity_g_per_tkm: number
  allocations: { shipment: string; tkm: number; wtw_g: number }[]
}

let ready: Promise<unknown> | null = null

/** Carga el módulo de WebAssembly una sola vez. */
export function load(): Promise<unknown> {
  ready ??= init()
  return ready
}

/** El cálculo de Rust; lanza Error con el mensaje en español si la entrada no sirve. */
export function calculate(input: Input): Result {
  return JSON.parse(wasmCalculate(JSON.stringify(input))) as Result
}
