import { useEffect, useMemo, useState } from 'react'
import { calculate, load, type Input, type Result, type Shipment } from './engine'
import { translate, type Lang } from './i18n'

const sample = { source: 'muestra', version: 'orden de magnitud GLEC' }

const kg = (g: number) => (g / 1000).toLocaleString(undefined, { maximumFractionDigits: 1 })

function NumberField({ label, value, onChange, min = 0 }: { label: string; value: number; onChange: (v: number) => void; min?: number }) {
  return (
    <label className="field">
      <span>{label}</span>
      <input type="number" inputMode="decimal" min={min} step="any" value={Number.isFinite(value) ? value : ''}
        onChange={(e) => onChange(e.target.value === '' ? NaN : Number(e.target.value))} />
    </label>
  )
}

export function App() {
  const [lang, setLang] = useState<Lang>(navigator.language.toLowerCase().startsWith('en') ? 'en' : 'es')
  const t = (s: string) => translate(lang, s)
  const [loaded, setLoaded] = useState(false)
  const [basis, setBasis] = useState<'fuel' | 'intensity'>('fuel')
  const [fuelUsed, setFuelUsed] = useState(120)
  const [ttw, setTtw] = useState(2.7)
  const [wtt, setWtt] = useState(0.7)
  const [intensity, setIntensity] = useState(80)
  const [shipments, setShipments] = useState<Shipment[]>([
    { id: 'A', mass_kg: 6000, distance_km: 420 },
    { id: 'B', mass_kg: 3000, distance_km: 420 },
    { id: 'C', mass_kg: 1500, distance_km: 180 },
  ])

  useEffect(() => {
    void load().then(() => setLoaded(true))
  }, [])
  useEffect(() => {
    document.documentElement.lang = lang
  }, [lang])

  const outcome = useMemo<{ result?: Result; error?: string }>(() => {
    if (!loaded) return {}
    const input: Input =
      basis === 'fuel'
        ? { shipments, fuel: { fuel: 'diésel', unit: 'litre', used: fuelUsed, ttw_kg_per_unit: ttw, wtt_kg_per_unit: wtt, ...sample } }
        : { shipments, intensity: { wtw_g_per_tkm: intensity, vehicle: 'camión rígido', ...sample } }
    try {
      return { result: calculate(input) }
    } catch (e) {
      return { error: e instanceof Error ? e.message : String(e) }
    }
  }, [loaded, basis, shipments, fuelUsed, ttw, wtt, intensity])

  const update = (i: number, patch: Partial<Shipment>) => setShipments((s) => s.map((x, j) => (j === i ? { ...x, ...patch } : x)))
  const nextId = () => String.fromCharCode(65 + (shipments.length % 26))
  const r = outcome.result
  const max = r ? Math.max(1, ...r.allocations.map((a) => a.wtw_g)) : 1

  return (
    <main>
      <header>
        <p className="brand">Huella</p>
        <button type="button" className="lang" onClick={() => setLang(lang === 'es' ? 'en' : 'es')}
          aria-label={lang === 'es' ? 'Switch to English' : 'Cambiar a español'}>
          {lang === 'es' ? 'EN' : 'ES'}
        </button>
      </header>
      <h1>{t('Simulador de emisiones')}</h1>
      <p className="lead">{t('Calcula la huella de carbono de un viaje de carga y repártela entre sus envíos, con ISO 14083.')}</p>

      <div className="grid">
        <section aria-labelledby="inputs">
          <h2 id="inputs">{t('Base del cálculo')}</h2>
          <fieldset className="basis">
            <legend className="sr-only">{t('Base del cálculo')}</legend>
            <label>
              <input type="radio" name="basis" checked={basis === 'fuel'} onChange={() => setBasis('fuel')} />
              {t('Combustible real (dato primario)')}
            </label>
            <label>
              <input type="radio" name="basis" checked={basis === 'intensity'} onChange={() => setBasis('intensity')} />
              {t('Intensidad del vehículo (dato por defecto)')}
            </label>
          </fieldset>
          {basis === 'fuel' ? (
            <div className="row">
              <NumberField label={t('Combustible usado (litros)')} value={fuelUsed} onChange={setFuelUsed} />
              <NumberField label={t('Factor TTW (kg CO₂e por litro)')} value={ttw} onChange={setTtw} />
              <NumberField label={t('Factor WTT (kg CO₂e por litro)')} value={wtt} onChange={setWtt} />
            </div>
          ) : (
            <div className="row">
              <NumberField label={t('Intensidad WTW (g CO₂e por t·km)')} value={intensity} onChange={setIntensity} />
            </div>
          )}
          <p className="warning">{t('Factores de muestra: sirven para probar, no para reportar. Para reportar se cargan los factores oficiales vigentes (GLEC Framework, UPME).')}</p>

          <h2>{t('Envíos')}</h2>
          <table>
            <thead>
              <tr>
                <th scope="col">{t('Envío')}</th>
                <th scope="col">{t('Masa (kg)')}</th>
                <th scope="col">{t('Distancia (km)')}</th>
                <th scope="col"><span className="sr-only">{t('Quitar')}</span></th>
              </tr>
            </thead>
            <tbody>
              {shipments.map((s, i) => (
                <tr key={i}>
                  <td>
                    <input aria-label={t('Envío')} value={s.id} onChange={(e) => update(i, { id: e.target.value })} />
                  </td>
                  <td>
                    <input aria-label={`${t('Masa (kg)')} ${s.id}`} type="number" min={0} step="any" value={Number.isFinite(s.mass_kg) ? s.mass_kg : ''}
                      onChange={(e) => update(i, { mass_kg: e.target.value === '' ? NaN : Number(e.target.value) })} />
                  </td>
                  <td>
                    <input aria-label={`${t('Distancia (km)')} ${s.id}`} type="number" min={0} step="any" value={Number.isFinite(s.distance_km) ? s.distance_km : ''}
                      onChange={(e) => update(i, { distance_km: e.target.value === '' ? NaN : Number(e.target.value) })} />
                  </td>
                  <td>
                    <button type="button" className="link" disabled={shipments.length === 1}
                      onClick={() => setShipments((x) => x.filter((_, j) => j !== i))}>
                      {t('Quitar')}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <button type="button" onClick={() => setShipments((s) => [...s, { id: nextId(), mass_kg: 1000, distance_km: 100 }])}>
            {t('Agregar envío')}
          </button>
        </section>

        <section aria-labelledby="result" aria-live="polite">
          <h2 id="result">{t('Resultado')}</h2>
          {!loaded && <p>{t('Cargando el cálculo…')}</p>}
          {outcome.error && <p className="error" role="alert">{outcome.error}</p>}
          {r && (
            <>
              <p className="total">
                <span>{t('Emisiones del viaje (WTW)')}</span>
                <strong>{kg(r.wtw_g)} kg CO₂e</strong>
              </p>
              <dl className="facts">
                {r.ttw_g !== null && (
                  <>
                    <dt>{t('Combustión (TTW)')}</dt>
                    <dd>{kg(r.ttw_g)} kg</dd>
                    <dt>{t('Producción del combustible (WTT)')}</dt>
                    <dd>{kg(r.wtt_g ?? 0)} kg</dd>
                  </>
                )}
                <dt>{t('Actividad')}</dt>
                <dd>{r.tkm.toLocaleString(undefined, { maximumFractionDigits: 1 })} t·km</dd>
                <dt>{t('Intensidad')}</dt>
                <dd>{r.intensity_g_per_tkm.toLocaleString(undefined, { maximumFractionDigits: 1 })} g CO₂e / t·km</dd>
              </dl>
              <h3>{t('Asignación por toneladas-kilómetro')}</h3>
              <ul className="bars">
                {r.allocations.map((a, i) => (
                  <li key={i}>
                    <span className="label">{a.shipment}</span>
                    {/* Barra en SVG: la CSP no permite estilos en línea. */}
                    <svg className="bar" viewBox="0 0 100 10" preserveAspectRatio="none" aria-hidden="true">
                      <rect width={(a.wtw_g / max) * 100} height="10" />
                    </svg>
                    <span className="value">{kg(a.wtw_g)} kg</span>
                  </li>
                ))}
              </ul>
            </>
          )}
          <p className="note">{t('El cálculo corre en tu navegador con la misma librería de Rust que usa toda Huella.')}</p>
        </section>
      </div>
    </main>
  )
}
