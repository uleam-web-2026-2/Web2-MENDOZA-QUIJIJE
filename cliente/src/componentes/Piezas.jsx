// Piezas pequeñas que se repiten: icono del deporte, etiqueta de estado,
// tarjeta de evento y el guardián de cada rol.
import { Link, Navigate, useLocation } from 'react-router'
import { CalendarDays, CircleDot, Goal, MapPin, Target, Trophy, Users, Waves } from 'lucide-react'
import { DEPORTES, ESTADOS, NIVELES, fechaHora, precio } from '../formato'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { Vacio } from './Momentos'

const ICONOS = { futbol: Goal, padel: CircleDot, tenis: Target, basquet: Trophy, natacion: Waves }

export function IconoDeporte({ deporte, className = 'h-5 w-5' }) {
  const Icono = ICONOS[deporte] || Trophy
  return <Icono className={className} aria-hidden="true" />
}

const COLORES = {
  reservada: 'bg-blue-100 text-blue-800',
  pago_por_verificar: 'bg-amber-100 text-amber-900',
  confirmada: 'bg-green-100 text-green-800',
  cancelada: 'bg-slate-200 text-slate-700',
}

export function EtiquetaEstado({ estado }) {
  return (
    <span className={`inline-flex rounded-full px-3 py-1 text-xs font-semibold ${COLORES[estado] || COLORES.cancelada}`}>
      {ESTADOS[estado] || estado}
    </span>
  )
}

export function TarjetaEvento({ evento, children }) {
  const libres = evento.cupos_libres ?? evento.cupos
  const lleno = libres <= 0
  return (
    <article className="flex flex-col rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
      <div className="flex items-center justify-between gap-2">
        <span className="inline-flex items-center gap-2 rounded-full bg-green-50 px-3 py-1 text-sm font-medium text-cancha-oscuro">
          <IconoDeporte deporte={evento.deporte} className="h-4 w-4" />
          {DEPORTES[evento.deporte] || evento.deporte}
        </span>
        <span className="text-sm text-slate-600">{NIVELES[evento.nivel] || evento.nivel}</span>
      </div>
      <h3 className="mt-3 text-lg font-semibold leading-snug">{evento.titulo}</h3>
      <p className="mt-2 flex items-center gap-2 text-sm text-slate-700">
        <CalendarDays className="h-4 w-4 shrink-0" aria-hidden="true" />
        {fechaHora(evento.inicio)}
      </p>
      {evento.sede && (
        <p className="mt-1 flex items-center gap-2 text-sm text-slate-700">
          <MapPin className="h-4 w-4 shrink-0" aria-hidden="true" />
          {evento.sede.nombre}, {evento.sede.ciudad}
        </p>
      )}
      <div className="mt-4 flex items-center justify-between">
        <span className="text-lg font-bold">{precio(evento.precio)}</span>
        <span className={`flex items-center gap-1 text-sm ${lleno ? 'text-red-700' : 'text-slate-700'}`}>
          <Users className="h-4 w-4" aria-hidden="true" />
          {lleno ? 'Sin cupos' : `${libres} de ${evento.cupos} cupos libres`}
        </span>
      </div>
      <div className="mt-2 h-2 overflow-hidden rounded-full bg-slate-100" aria-hidden="true">
        <div className="h-full rounded-full bg-cancha" style={{ width: `${Math.round(((evento.cupos - libres) / evento.cupos) * 100)}%` }} />
      </div>
      <div className="mt-4 flex flex-wrap gap-2">{children}</div>
    </article>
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

export function Titulo({ children, sub }) {
  return (
    <header className="mb-6">
      <h1 className="text-2xl font-bold sm:text-3xl">{children}</h1>
      {sub && <p className="mt-1 text-slate-600">{sub}</p>}
    </header>
  )
}
