// Piezas que se repiten: encabezado editorial, icono del deporte, etiqueta de
// estado, fila de evento y el guardián de cada rol.
import { Link, Navigate, useLocation } from 'react-router'
import { ArrowRight, CircleDot, Goal, Target, Trophy, Waves } from 'lucide-react'
import { DEPORTES, ESTADOS, NIVELES, fechaHora, precio } from '../formato'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { Vacio } from './Momentos'

const ICONOS = { futbol: Goal, padel: CircleDot, tenis: Target, basquet: Trophy, natacion: Waves }

export function IconoDeporte({ deporte, className = 'h-5 w-5' }) {
  const Icono = ICONOS[deporte] || Trophy
  return <Icono className={className} aria-hidden="true" />
}

// Encabezado de pantalla: etiqueta numerada, titular en dos tiempos (el
// remate en gris) y un párrafo corto.
export function Encabezado({ etiqueta, titulo, remate, texto, portada = false, children }) {
  return (
    <header className="mb-12 grid gap-6 lg:grid-cols-[.42fr_1fr_.58fr] lg:gap-[clamp(28px,5vw,76px)]">
      <span className="etiqueta-num pt-2">{etiqueta}</span>
      <h1 className={portada ? 'titular-portada' : 'titular'}>
        {titulo}
        {remate && <span className="remate">{remate}</span>}
      </h1>
      <div className="space-y-5 lg:pt-2">
        {texto && <p className="m-0 leading-[1.65] text-tenue">{texto}</p>}
        {children}
      </div>
    </header>
  )
}

// Estado de la inscripción sin color: el énfasis va con relleno, borde o gris.
const ESTILOS = {
  reservada: 'border border-texto',
  pago_por_verificar: 'border border-dashed border-texto',
  confirmada: 'bg-texto text-pagina border border-texto',
  cancelada: 'border border-linea text-tenue line-through',
}

export function EtiquetaEstado({ estado }) {
  return (
    <span className={`inline-flex shrink-0 items-center rounded-full px-3 py-1 text-xs font-semibold ${ESTILOS[estado] || ESTILOS.cancelada}`}>
      {ESTADOS[estado] || estado}
    </span>
  )
}

// Una fila de evento: número, icono, datos y la flecha para abrirlo.
export function FilaEvento({ evento, numero, a, children }) {
  const libres = evento.cupos_libres ?? evento.cupos
  return (
    <li className="fila group relative">
      <div className="grid grid-cols-[36px_1fr] items-center gap-x-4 gap-y-4 py-7 md:grid-cols-[48px_64px_minmax(0,1fr)_180px_48px] md:gap-x-6">
        <span className="etiqueta-num text-[.8rem]">{String(numero).padStart(2, '0')}</span>
        <span className="icono-fila max-md:hidden">
          <IconoDeporte deporte={evento.deporte} />
        </span>
        <div className="min-w-0">
          <small className="mb-2 block text-[.78rem] text-tenue">
            {DEPORTES[evento.deporte] || evento.deporte} · {NIVELES[evento.nivel] || evento.nivel}
          </small>
          <h3 className="titulo-fila">
            <Link to={a} className="after:absolute after:inset-0">
              {evento.titulo}
            </Link>
          </h3>
          <p className="mt-2 text-[.95rem] leading-normal text-tenue">
            {fechaHora(evento.inicio)}
            {evento.sede && ` · ${evento.sede.nombre}, ${evento.sede.ciudad}`}
          </p>
        </div>
        <div className="col-start-2 text-[.85rem] md:col-start-auto md:text-right">
          <p className="tabular text-lg font-semibold tracking-[-0.02em]">{precio(evento.precio)}</p>
          <p className="tabular text-tenue">{libres > 0 ? `${libres} de ${evento.cupos} cupos libres` : 'Sin cupos'}</p>
        </div>
        <span className="flecha-fila max-md:hidden" aria-hidden="true">
          <ArrowRight className="h-4 w-4" />
        </span>
      </div>
      {children && <div className="relative z-10 flex flex-wrap gap-2 pb-7 md:pl-[136px]">{children}</div>}
    </li>
  )
}

// Solo deja pasar al rol indicado. Sin sesión, manda a «Iniciar sesión» y
// vuelve aquí después de entrar.
export function SoloRol({ rol, children }) {
  const sesion = useSesion()
  const { pathname } = useLocation()
  if (!sesion) return <Navigate to={`/entrar?volver=${encodeURIComponent(pathname)}`} replace />
  if (sesion.rol !== rol) {
    return (
      <Vacio texto={rol === 'jugador' ? textos.general.soloJugador : textos.general.soloOrganizador}>
        <Link to="/" className="boton-secundario">
          Ver los eventos
        </Link>
      </Vacio>
    )
  }
  return children
}

// Enlace de regreso, pequeño y en gris.
export function Volver({ a, children }) {
  return (
    <Link to={a} className="mb-8 inline-flex min-h-11 items-center gap-2 text-[.82rem] font-[550] text-tenue hover:text-texto">
      <ArrowRight className="h-4 w-4 rotate-180" aria-hidden="true" />
      {children}
    </Link>
  )
}
