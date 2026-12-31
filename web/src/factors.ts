import upmeGrid from '../../data/factores-upme-electricidad.csv?raw'

// Lee las tablas de factores de data/ (mismo formato que
// huella_emissions::table::FactorTable). Aquí no se calcula nada: el cálculo
// sigue en Rust; esto solo elige la fila vigente para una fecha.

export interface FactorRow {
  fuel: string
  unit: 'litre' | 'kilogram' | 'kwh'
  ttw_kg_per_unit: number
  wtt_kg_per_unit: number
  valid_from: string
  valid_to: string | null
}

const HEADER = 'fuel,unit,ttw_kg_per_unit,wtt_kg_per_unit,valid_from,valid_to'

export function parseTable(text: string): FactorRow[] {
  const lines = text.split(/\r?\n/).filter((l) => l.trim() && !l.startsWith('#'))
  if (lines.shift()?.trim() !== HEADER) throw new Error('tabla de factores sin la cabecera esperada')
  return lines.map((l) => {
    const [fuel = '', unit = '', ttw = '', wtt = '', from = '', to = ''] = l.split(',').map((c) => c.trim())
    if (unit !== 'litre' && unit !== 'kilogram' && unit !== 'kwh') throw new Error(`unidad inválida: ${unit}`)
    return { fuel, unit, ttw_kg_per_unit: Number(ttw), wtt_kg_per_unit: Number(wtt), valid_from: from, valid_to: to || null }
  })
}

/** La fila vigente para `day` (AAAA-MM-DD), o null. */
export function factorFor(rows: FactorRow[], fuel: string, day: string): FactorRow | null {
  return rows.find((r) => r.fuel === fuel && r.valid_from <= day && (r.valid_to === null || day <= r.valid_to)) ?? null
}

/** Factor del Sistema Interconectado Nacional publicado por la UPME (verificado). */
export const UPME_GRID = {
  rows: parseTable(upmeGrid),
  source: 'UPME',
  version: 'SIN 2019-2024 (Res. UPME 085 de 2026)',
}
