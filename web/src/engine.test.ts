import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { beforeAll, describe, expect, it } from 'vitest'
import { initSync } from './wasm/huella_wasm.js'
import { calculate } from './engine'

const sample = { source: 'muestra', version: 'prueba' }

beforeAll(() => {
  initSync({ module: readFileSync(join(__dirname, 'wasm/huella_wasm_bg.wasm')) })
})

describe('el cálculo en WebAssembly', () => {
  it('da los mismos números que la librería y el paquete de Python', () => {
    const r = calculate({
      shipments: [
        { id: 'a', mass_kg: 1000, distance_km: 100 },
        { id: 'b', mass_kg: 1000, distance_km: 200 },
        { id: 'c', mass_kg: 0, distance_km: 300 },
      ],
      fuel: { fuel: 'diésel', unit: 'litre', used: 30, ttw_kg_per_unit: 2.7, wtt_kg_per_unit: 0.7, ...sample },
    })
    expect([r.ttw_g, r.wtt_g, r.wtw_g]).toEqual([81_000, 21_000, 102_000])
    expect(r.allocations.map((a) => a.wtw_g)).toEqual([34_000, 68_000, 0])
    expect(r.sample).toBe(true)
  })

  it('los errores llegan en español', () => {
    expect(() =>
      calculate({ shipments: [], intensity: { wtw_g_per_tkm: 80, vehicle: 'x', ...sample } }),
    ).toThrow('el viaje no tiene envíos')
  })
})
