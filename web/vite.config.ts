import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// base relativa: el simulador se publica en GitHub Pages bajo /huella/.
export default defineConfig({
  base: './',
  plugins: [react()],
  test: { environment: 'node', include: ['src/**/*.test.ts'] },
})
