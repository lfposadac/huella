import { describe, expect, it } from 'vitest'
import { factorFor, parseTable, UPME_GRID } from './factors'

describe('tablas de factores', () => {
  it('la de la UPME trae un factor por año y el último sigue vigente', () => {
    expect(factorFor(UPME_GRID.rows, 'electricidad_sin', '2023-06-30')?.wtt_kg_per_unit).toBe(0.177)
    expect(factorFor(UPME_GRID.rows, 'electricidad_sin', '2026-12-31')?.wtt_kg_per_unit).toBe(0.22)
    expect(factorFor(UPME_GRID.rows, 'electricidad_sin', '2018-01-01')).toBeNull()
    expect(UPME_GRID.source).not.toBe('muestra')
  })

  it('rechaza una tabla con otra cabecera o unidad', () => {
    expect(() => parseTable('a,b\n')).toThrow()
    expect(() => parseTable('fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to\nx,galon,1,1,2024-01-01,\n')).toThrow()
  })
})
