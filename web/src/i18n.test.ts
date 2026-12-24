import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it } from 'vitest'
import { keys } from './i18n'

it('todo texto de la interfaz tiene traducción al inglés', () => {
  const source = readFileSync(join(__dirname, 'App.tsx'), 'utf8')
  const used = [...source.matchAll(/\bt\('((?:[^'\\]|\\.)*)'/g)].map((m) => m[1])
  expect(used.filter((k) => !keys.includes(k!))).toEqual([])
})
