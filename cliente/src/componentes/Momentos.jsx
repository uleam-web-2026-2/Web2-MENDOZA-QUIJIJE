// Los tres momentos de cada pantalla, con el mismo aspecto en todas.
import { CircleAlert, LoaderCircle, RefreshCw } from 'lucide-react'
import { mensajeDe } from '../api'
import { textos } from '../textos'

export function Cargando({ texto, filas = 3 }) {
  return (
    <div role="status" aria-live="polite">
      <p className="flex items-center gap-2 text-sm text-tenue">
        <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" />
        {texto}
      </p>
      <div className="filas mt-6">
        {Array.from({ length: filas }, (_, i) => (
          <div key={i} className="fila flex items-center gap-6 py-7" aria-hidden="true">
            <div className="esqueleto h-[52px] w-[52px] rounded-xl" />
            <div className="flex-1 space-y-3">
              <div className="esqueleto h-3 w-24 rounded" />
              <div className="esqueleto h-6 w-2/3 rounded" />
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export function Vacio({ texto, children }) {
  return (
    <div className="border-y border-linea py-14 text-center">
      <p className="mx-auto max-w-md text-lg tracking-[-0.02em]">{texto}</p>
      {children && <div className="mt-6 flex justify-center">{children}</div>}
    </div>
  )
}

export function ErrorCarga({ texto, onReintentar }) {
  return (
    <div role="alert" className="border-y border-linea py-14 text-center">
      <CircleAlert className="mx-auto h-7 w-7" aria-hidden="true" />
      <p className="mx-auto mt-4 max-w-md text-lg tracking-[-0.02em]">{texto}</p>
      {onReintentar && (
        <button type="button" onClick={onReintentar} className="boton-secundario mt-6">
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

// Un mensaje de error pequeño dentro de un formulario (sin rojo: el énfasis
// va con borde de texto e ícono).
export function MensajeError({ error, porDefecto }) {
  if (!error) return null
  const texto = typeof error === 'string' ? error : mensajeDe(error, porDefecto)
  return (
    <p role="alert" className="flex items-start gap-2 rounded-[9px] border border-texto px-3 py-2.5 text-sm">
      <CircleAlert className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      {texto}
    </p>
  )
}

// Una nota informativa (pendiente, en revisión, aprobado).
export function Nota({ icono: Icono, children, fuerte = false }) {
  return (
    <div className={`flex items-start gap-2.5 rounded-[9px] px-3 py-2.5 text-sm ${fuerte ? 'bg-texto text-pagina' : 'bg-superficie'}`}>
      {Icono && <Icono className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />}
      <div>{children}</div>
    </div>
  )
}
