// Piezas que se repiten: encabezado editorial, icono del deporte, etiqueta de
// estado, fila de evento y el guardián de cada rol.
import { useState } from 'react'
import { Link, Navigate, useLocation } from 'react-router'
import { ArrowRight, CalendarDays, Check, CircleDot, Goal, MapPin, Share2, Target, Trophy, Waves } from 'lucide-react'
import { DEPORTES, ESTADOS, GENEROS, NIVELES, fechaHora, precio } from '../formato'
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

// Categoría del evento por género, con su color y su nombre.
const COLOR_GENERO = {
  masculino: 'bg-sky-100 text-sky-900 dark:bg-sky-400/15 dark:text-sky-200',
  femenino: 'bg-pink-100 text-pink-900 dark:bg-pink-400/15 dark:text-pink-200',
  mixto: 'bg-violet-100 text-violet-900 dark:bg-violet-400/15 dark:text-violet-200',
}

export function EtiquetaGenero({ genero }) {
  const g = GENEROS[genero] ? genero : 'mixto'
  return <span className={`inline-flex shrink-0 items-center rounded-full px-2.5 py-0.5 text-[.72rem] font-bold ${COLOR_GENERO[g]}`}>{GENEROS[g]}</span>
}

// Estado de la inscripción: color y texto juntos (nunca solo el color).
const ESTILOS = {
  reservada: 'bg-amber-100 text-amber-900 dark:bg-amber-400/15 dark:text-amber-200',
  pago_por_verificar: 'bg-sky-100 text-sky-900 dark:bg-sky-400/15 dark:text-sky-200',
  confirmada: 'bg-marca text-marca-texto',
  cancelada: 'border border-linea text-tenue line-through',
}

export function EtiquetaEstado({ estado }) {
  return (
    <span className={`inline-flex shrink-0 items-center rounded-full px-3 py-1 text-xs font-semibold ${ESTILOS[estado] || ESTILOS.cancelada}`}>
      {ESTADOS[estado] || estado}
    </span>
  )
}

// Tarjeta de evento: cabecera con el color y el ícono del deporte, datos y
// cuántos cupos quedan. Toda la tarjeta abre el evento.
export function TarjetaEvento({ evento, a, children }) {
  const libres = evento.cupos_libres ?? evento.cupos
  const lleno = evento.cupos ? Math.min(100, Math.round(((evento.cupos - libres) / evento.cupos) * 100)) : 0
  return (
    <li className={`tarjeta-evento deporte-${evento.deporte}`}>
      <div className="portada-evento">
        <IconoDeporte deporte={evento.deporte} className="icono-grande" />
        <div className="relative z-[1] flex items-start justify-between gap-3 p-4">
          <span className="inline-flex items-center gap-2 rounded-full bg-white/20 px-3 py-1.5 text-[.78rem] font-bold backdrop-blur-sm">
            <IconoDeporte deporte={evento.deporte} className="h-4 w-4" />
            {DEPORTES[evento.deporte] || evento.deporte}
          </span>
          <span className="tabular rounded-full bg-white px-3 py-1.5 text-[.85rem] font-bold text-[#0a1a10] shadow-sm">{precio(evento.precio)}</span>
        </div>
      </div>
      <div className="flex flex-1 flex-col gap-3 p-5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <small className="flex items-center gap-2 text-[.78rem] font-semibold text-tenue">
            <span className="h-2 w-2 rounded-full bg-[var(--deporte)]" aria-hidden="true" />
            Nivel {(NIVELES[evento.nivel] || evento.nivel || '').toLowerCase()}
          </small>
          <EtiquetaGenero genero={evento.genero} />
        </div>
        <h3 className="titulo-fila text-[1.3rem]">
          <Link to={a} className="after:absolute after:inset-0 after:z-[2]">
            {evento.titulo}
          </Link>
        </h3>
        <div className="space-y-1.5 text-[.9rem] text-tenue">
          <p className="flex items-center gap-2">
            <CalendarDays className="h-4 w-4 shrink-0" aria-hidden="true" />
            {fechaHora(evento.inicio)}
          </p>
          {evento.sede && (
            <p className="flex items-center gap-2">
              <MapPin className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span className="truncate">
                {evento.sede.nombre}, {evento.sede.ciudad}
              </span>
            </p>
          )}
        </div>
        <div className="mt-auto pt-2">
          <p className="tabular flex justify-between gap-3 text-[.8rem] font-semibold">
            <span>{libres > 0 ? `${libres} de ${evento.cupos} cupos libres` : 'Sin cupos'}</span>
            <span className="text-tenue">{lleno} % ocupado</span>
          </p>
          <div className="medidor mt-2" aria-hidden="true">
            <span style={{ width: `${lleno}%` }} />
          </div>
        </div>
      </div>
      {children && <div className="relative z-[3] flex flex-wrap gap-2 border-t border-linea px-5 py-4">{children}</div>}
    </li>
  )
}

// Compartir un evento: en el celular abre el menú del teléfono (WhatsApp,
// Instagram…); si el navegador no lo tiene, copia el enlace. El enlace lleva
// ?ref=compartido, así quien llega por él cuenta en el embudo y ve el cupón.
export function BotonCompartir({ evento, className = '' }) {
  const [copiado, setCopiado] = useState(false)
  const url = `${window.location.origin}/eventos/${evento.id}?ref=compartido`

  const compartir = async () => {
    if (navigator.share) {
      try {
        await navigator.share({ title: evento.titulo, text: `${evento.titulo} · ${fechaHora(evento.inicio)}. Reserva tu cupo en EventoSports:`, url })
        return
      } catch (err) {
        if (err?.name === 'AbortError') return
      }
    }
    try {
      await navigator.clipboard.writeText(url)
      setCopiado(true)
      setTimeout(() => setCopiado(false), 2500)
    } catch {
      window.prompt('Copia el enlace del evento:', url)
    }
  }

  return (
    <button
      type="button"
      onClick={compartir}
      title={copiado ? 'Enlace copiado' : 'Compartir el evento'}
      aria-label={copiado ? 'Enlace copiado' : `Compartir ${evento.titulo}`}
      className={`boton-secundario boton-chico ${copiado ? 'border-marca text-marca-tinta' : 'w-[38px] px-0'} ${className}`}
    >
      {copiado ? <Check className="h-4 w-4" aria-hidden="true" /> : <Share2 className="h-4 w-4" aria-hidden="true" />}
      {copiado && <span>Copiado</span>}
    </button>
  )
}

// Una fila de evento: número, icono, datos y la flecha para abrirlo.
export function FilaEvento({ evento, numero, a, children }) {
  const libres = evento.cupos_libres ?? evento.cupos
  return (
    <li className={`fila group relative deporte-${evento.deporte}`}>
      <div className="grid grid-cols-[36px_1fr] items-center gap-x-4 gap-y-4 py-7 md:grid-cols-[48px_64px_minmax(0,1fr)_180px_48px] md:gap-x-6">
        <span className="etiqueta-num text-[.8rem]">{String(numero).padStart(2, '0')}</span>
        <span className="icono-fila max-md:hidden">
          <IconoDeporte deporte={evento.deporte} />
        </span>
        <div className="min-w-0">
          <small className="mb-2 block text-[.78rem] text-tenue">
            {DEPORTES[evento.deporte] || evento.deporte} · {NIVELES[evento.nivel] || evento.nivel} · {GENEROS[evento.genero] || 'Mixto'}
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
