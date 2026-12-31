import { useEffect, useMemo, useState } from 'react'
import { calculate, load, type Input, type Result, type Shipment } from './engine'
import { factorFor, UPME_GRID } from './factors'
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
  const [energy, setEnergy] = useState<'diesel' | 'grid'>('diesel')
  const [fuelUsed, setFuelUsed] = useState(120)
  const [kwhUsed, setKwhUsed] = useState(260)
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

  const today = new Date().toISOString().slice(0, 10)
  const grid = factorFor(UPME_GRID.rows, 'electricidad_sin', today)

  const outcome = useMemo<{ result?: Result; error?: string }>(() => {
    if (!loaded) return {}
    let input: Input
    if (basis === 'intensity') {
      input = { shipments, intensity: { wtw_g_per_tkm: intensity, vehicle: 'camión rígido', ...sample } }
    } else if (energy === 'grid') {
      if (!grid) return { error: 'No hay un factor de la red vigente para hoy' }
      input = {
        shipments,
        fuel: { fuel: grid.fuel, unit: grid.unit, used: kwhUsed, ttw_kg_per_unit: grid.ttw_kg_per_unit, wtt_kg_per_unit: grid.wtt_kg_per_unit, source: UPME_GRID.source, version: UPME_GRID.version },
      }
    } else {
      input = { shipments, fuel: { fuel: 'diésel', unit: 'litre', used: fuelUsed, ttw_kg_per_unit: ttw, wtt_kg_per_unit: wtt, ...sample } }
    }
    try {
      return { result: calculate(input) }
    } catch (e) {
      return { error: e instanceof Error ? e.message : String(e) }
    }
  }, [loaded, basis, energy, grid, shipments, fuelUsed, kwhUsed, ttw, wtt, intensity])

  const update = (i: number, patch: Partial<Shipment>) => setShipments((s) => s.map((x, j) => (j === i ? { ...x, ...patch } : x)))
  const nextId = () => String.fromCharCode(65 + (shipments.length % 26))
  const r = outcome.result
  const max = r ? Math.max(1, ...r.allocations.map((a) => a.wtw_g)) : 1

  const totalMass = shipments.reduce((sum, x) => sum + (Number.isFinite(x.mass_kg) ? x.mass_kg : 0), 0)
  const maxKm = Math.max(1, ...shipments.map((x) => (Number.isFinite(x.distance_km) ? x.distance_km : 0)))
  const maxKg = Math.max(1, ...shipments.map((x) => (Number.isFinite(x.mass_kg) ? x.mass_kg : 0)))
  const fmt = (n: number, d = 1) => n.toLocaleString(lang === 'es' ? 'es-CO' : 'en-US', { maximumFractionDigits: d })

  return (
    <>
      <header className="topbar">
        <p className="brand">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="5" cy="18" r="2.5" />
            <circle cx="19" cy="6" r="2.5" />
            <path d="M5 18 C 5 10, 19 14, 19 6" />
          </svg>
          Huella
        </p>
        <p className="crumb">{t('Simulador')} <span aria-hidden="true">/</span> ISO 14083</p>
        <button type="button" className="lang" onClick={() => setLang(lang === 'es' ? 'en' : 'es')}
          aria-label={lang === 'es' ? 'Switch to English' : 'Cambiar a español'}>
          {lang === 'es' ? 'EN' : 'ES'}
        </button>
      </header>

      <main>
        <div className="intro">
          <h1>{t('Simulador de emisiones')}</h1>
          <p className="lead">{t('Calcula la huella de carbono de un viaje de carga y repártela entre sus envíos, con ISO 14083.')}</p>
        </div>

        <section className="kpis" aria-label={t('Resultado')} aria-live="polite">
          <div className="kpi kpi-main">
            <p className="kpi-label">{t('Emisiones del viaje (WTW)')}</p>
            <p className="kpi-value">{r ? kg(r.wtw_g) : '—'}<span>kg CO₂e</span></p>
          </div>
          <div className="kpi">
            <p className="kpi-label">{t('Intensidad')}</p>
            <p className="kpi-value">{r ? fmt(r.intensity_g_per_tkm) : '—'}<span>g / t·km</span></p>
          </div>
          <div className="kpi">
            <p className="kpi-label">{t('Actividad')}</p>
            <p className="kpi-value">{r ? fmt(r.tkm) : '—'}<span>t·km</span></p>
          </div>
          <div className="kpi">
            <p className="kpi-label">{t('Envíos')}</p>
            <p className="kpi-value">{shipments.length}<span>{fmt(totalMass / 1000)} t</span></p>
          </div>
        </section>
        {!loaded && <p className="status">{t('Cargando el cálculo…')}</p>}
        {outcome.error && <p className="error" role="alert">{outcome.error}</p>}

        <div className="grid">
          <div className="col">
            <section className="panel" aria-labelledby="inputs">
              <h2 id="inputs">{t('Base del cálculo')}</h2>
              <fieldset className="segmented">
                <legend className="sr-only">{t('Base del cálculo')}</legend>
                <label>
                  <input type="radio" name="basis" checked={basis === 'fuel'} onChange={() => setBasis('fuel')} />
                  <span>{t('Combustible real (dato primario)')}</span>
                </label>
                <label>
                  <input type="radio" name="basis" checked={basis === 'intensity'} onChange={() => setBasis('intensity')} />
                  <span>{t('Intensidad del vehículo (dato por defecto)')}</span>
                </label>
              </fieldset>
              {basis === 'fuel' && (
                <fieldset className="segmented">
                  <legend className="sr-only">{t('Energía del vehículo')}</legend>
                  <label>
                    <input type="radio" name="energy" checked={energy === 'diesel'} onChange={() => setEnergy('diesel')} />
                    <span>{t('Diésel')}</span>
                  </label>
                  <label>
                    <input type="radio" name="energy" checked={energy === 'grid'} onChange={() => setEnergy('grid')} />
                    <span>{t('Eléctrico, red de Colombia')}</span>
                  </label>
                </fieldset>
              )}
              {basis === 'fuel' && energy === 'diesel' && (
                <div className="row">
                  <NumberField label={t('Combustible usado (litros)')} value={fuelUsed} onChange={setFuelUsed} />
                  <NumberField label={t('Factor TTW (kg CO₂e por litro)')} value={ttw} onChange={setTtw} />
                  <NumberField label={t('Factor WTT (kg CO₂e por litro)')} value={wtt} onChange={setWtt} />
                </div>
              )}
              {basis === 'fuel' && energy === 'grid' && (
                <div className="row">
                  <NumberField label={t('Energía cargada (kWh)')} value={kwhUsed} onChange={setKwhUsed} />
                  <div className="field fixed">
                    <span>{t('Factor de la red (kg CO₂e por kWh)')}</span>
                    <output>{grid ? fmt(grid.wtt_kg_per_unit, 3) : '—'}</output>
                  </div>
                </div>
              )}
              {basis === 'intensity' && (
                <div className="row">
                  <NumberField label={t('Intensidad WTW (g CO₂e por t·km)')} value={intensity} onChange={setIntensity} />
                </div>
              )}
              {basis === 'fuel' && energy === 'grid' ? (
                <p className="note">
                  {t('Factor oficial de la UPME para inventarios de GEI (Resolución 085 de 2026, factor del año 2024), vigente hasta que se publique el siguiente. Cubre la generación; no incluye pérdidas de la red.')}
                </p>
              ) : (
                <p className="warning">{t('Factores de muestra: sirven para probar, no para reportar. Para reportar se cargan los factores oficiales vigentes (GLEC Framework, UPME).')}</p>
              )}
            </section>

            <section className="panel" aria-labelledby="manifest">
              <h2 id="manifest">{t('Manifiesto de envíos')}</h2>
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
                        <input className="code" aria-label={t('Envío')} value={s.id} onChange={(e) => update(i, { id: e.target.value })} />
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
              <button type="button" className="add" onClick={() => setShipments((s) => [...s, { id: nextId(), mass_kg: 1000, distance_km: 100 }])}>
                + {t('Agregar envío')}
              </button>
            </section>
          </div>

          <div className="col">
            <section className="panel" aria-labelledby="lane">
              <h2 id="lane">{t('Ruta')}</h2>
              <p className="hint">{t('Cada línea es un envío: el largo es su distancia y el grosor, su masa.')}</p>
              <ol className="lanes">
                {shipments.map((s, i) => {
                  const km = Number.isFinite(s.distance_km) ? s.distance_km : 0
                  const w = 2 + 6 * ((Number.isFinite(s.mass_kg) ? s.mass_kg : 0) / maxKg)
                  const end = 4 + 92 * (km / maxKm)
                  return (
                    <li key={i}>
                      <span className="code">{s.id}</span>
                      {/* Dibujo en SVG: la CSP no permite estilos en línea. */}
                      <svg viewBox="0 0 100 12" preserveAspectRatio="none" aria-hidden="true">
                        <line className="track" x1="4" x2="96" y1="6" y2="6" />
                        <line className="leg" x1="4" x2={end} y1="6" y2="6" strokeWidth={w} />
                      </svg>
                      <span className="num">{fmt(km, 0)} km · {fmt((Number.isFinite(s.mass_kg) ? s.mass_kg : 0) / 1000)} t</span>
                    </li>
                  )
                })}
              </ol>
              <p className="ends" aria-hidden="true"><span>{t('Origen')}</span><span>{t('Destino')}</span></p>
            </section>

            {r && (
              <section className="panel" aria-labelledby="split">
                <h2 id="split">{t('Asignación por toneladas-kilómetro')}</h2>
                {r.ttw_g !== null && (
                  <div className="stack">
                    <svg viewBox="0 0 100 8" preserveAspectRatio="none" aria-hidden="true">
                      <rect className="ttw" width={(r.ttw_g / Math.max(1, r.wtw_g)) * 100} height="8" />
                      <rect className="wtt" x={(r.ttw_g / Math.max(1, r.wtw_g)) * 100} width={((r.wtt_g ?? 0) / Math.max(1, r.wtw_g)) * 100} height="8" />
                    </svg>
                    <dl className="legend">
                      <div><dt><i className="sw sw-ttw" aria-hidden="true" />{t('Combustión (TTW)')}</dt><dd>{kg(r.ttw_g)} kg</dd></div>
                      <div><dt><i className="sw sw-wtt" aria-hidden="true" />{t('Producción del combustible (WTT)')}</dt><dd>{kg(r.wtt_g ?? 0)} kg</dd></div>
                    </dl>
                  </div>
                )}
                <table className="alloc">
                  <thead>
                    <tr>
                      <th scope="col">{t('Envío')}</th>
                      <th scope="col">t·km</th>
                      <th scope="col">{t('Participación')}</th>
                      <th scope="col" className="right">kg CO₂e</th>
                    </tr>
                  </thead>
                  <tbody>
                    {r.allocations.map((a, i) => (
                      <tr key={i}>
                        <td className="code">{a.shipment}</td>
                        <td className="num">{fmt(a.tkm)}</td>
                        <td>
                          <span className="share">
                            <svg className="bar" viewBox="0 0 100 10" preserveAspectRatio="none" aria-hidden="true">
                              <rect width={(a.wtw_g / max) * 100} height="10" />
                            </svg>
                            <span className="num">{fmt((a.wtw_g / Math.max(1, r.wtw_g)) * 100)} %</span>
                          </span>
                        </td>
                        <td className="num right">{kg(a.wtw_g)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </section>
            )}
            <p className="note">{t('El cálculo corre en tu navegador con la misma librería de Rust que usa toda Huella.')}</p>
          </div>
        </div>
      </main>
    </>
  )
}
