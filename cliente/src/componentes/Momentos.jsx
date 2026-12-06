// Los tres momentos de cada pantalla, con el mismo aspecto en todas.
import { CircleAlert, Inbox, LoaderCircle, RefreshCw } from 'lucide-react'
import { mensajeDe } from '../api'
import { textos } from '../textos'

export function Cargando({ texto, filas = 3 }) {
  return (
    <div role="status" aria-live="polite" className="space-y-3">
      <p className="flex items-center gap-2 text-sm text-slate-600">
        <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" />
        {texto}
      </p>
      {Array.from({ length: filas }, (_, i) => (
        <div key={i} className="esqueleto h-24 rounded-xl" aria-hidden="true" />
      ))}
    </div>
  )
}

export function Vacio({ texto, children }) {
  return (
    <div className="rounded-xl border border-dashed border-slate-300 bg-white px-6 py-10 text-center">
      <Inbox className="mx-auto h-10 w-10 text-slate-400" aria-hidden="true" />
      <p className="mt-3 text-slate-700">{texto}</p>
      {children && <div className="mt-4">{children}</div>}
    </div>
  )
}

export function ErrorCarga({ texto, onReintentar }) {
  return (
    <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-6 py-8 text-center">
      <CircleAlert className="mx-auto h-9 w-9 text-red-600" aria-hidden="true" />
      <p className="mt-3 text-red-800">{texto}</p>
      {onReintentar && (
        <button type="button" onClick={onReintentar} className="boton-secundario mt-4">
          <RefreshCw className="h-4 w-4" aria-hidden="true" />
          {textos.general.reintentar}
        </button>
      )}
    </div>
  )
}

// Pinta el momento que toca. t son los textos de la pantalla (cargando,
// vacio, error); esVacio decide si los datos cuentan como «sin datos».
export function Momentos({ carga, t, esVacio, vacio, children, filas }) {
  if (carga.fase === 'cargando') return <Cargando texto={t.cargando} filas={filas} />
  if (carga.fase === 'error') {
    if (carga.error?.estado === 404) return <Vacio texto={t.vacio}>{vacio}</Vacio>
    return <ErrorCarga texto={t.error} onReintentar={carga.recargar} />
  }
  if (esVacio && esVacio(carga.datos)) return <Vacio texto={t.vacio}>{vacio}</Vacio>
  return children(carga.datos)
}

// Un mensaje de error pequeño dentro de un formulario.
export function MensajeError({ error, porDefecto }) {
  if (!error) return null
  const texto = typeof error === 'string' ? error : mensajeDe(error, porDefecto)
  return (
    <p role="alert" className="flex items-start gap-2 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-800">
      <CircleAlert className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      {texto}
    </p>
  )
}
