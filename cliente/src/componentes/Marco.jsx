// El marco de todas las pantallas: cabecera con la marca (rayo verde), banda
// lima del cupón, barra flotante en celular y pie de tres columnas.
import { useState } from 'react'
import { Link, NavLink, Outlet, useNavigate } from 'react-router'
import { ArrowRight, ChartColumn, ClipboardList, House, LogIn, LogOut, Ticket, UserPlus, X, Zap } from 'lucide-react'
import { cerrarSesion, useSesion } from '../sesion'
import { cambiarTema, useTema } from '../tema'
import { useConectado } from '../avisos'
import { ROLES } from '../formato'
import { CUPON, DESCUENTO, leerLlegada } from '../llegada'

function enlaces(sesion) {
  const l = [{ a: '/', texto: 'Eventos', Icono: House }]
  if (sesion?.rol === 'jugador') l.push({ a: '/mis-inscripciones', texto: 'Mis inscripciones', Icono: Ticket })
  if (sesion?.rol === 'organizador') {
    l.push({ a: '/mis-eventos', texto: 'Mis eventos', Icono: ClipboardList })
    l.push({ a: '/reportes', texto: 'Reportes', Icono: ChartColumn })
  }
  return l
}

export function Marca({ className = '' }) {
  return (
    <Link to="/" aria-label="EventoSports, inicio" className={`inline-flex items-center gap-2 text-[1.12rem] font-[740] tracking-[-0.055em] text-texto no-underline ${className}`}>
      <span className="grid h-8 w-8 place-items-center rounded-[10px] bg-marca text-marca-texto" aria-hidden="true">
        <Zap className="h-[18px] w-[18px] fill-current" />
      </span>
      <span>
        Evento<span className="text-marca-tinta">Sports</span>
      </span>
    </Link>
  )
}

function InterruptorTema() {
  const tema = useTema()
  const oscuro = tema === 'dark'
  return (
    <button
      type="button"
      role="switch"
      aria-checked={oscuro}
      aria-label="Tema oscuro"
      onClick={cambiarTema}
      className="inline-flex min-h-11 items-center gap-2 text-[.72rem] font-[550] text-tenue"
    >
      <span className="hidden lg:inline">Claro</span>
      <span className={`inline-flex h-5 w-[34px] items-center rounded-full border border-linea p-px ${oscuro ? 'bg-marca' : 'bg-acento'}`}>
        <span className={`h-4 w-4 rounded-full bg-white shadow-sm transition-transform duration-200 ${oscuro ? 'translate-x-[14px]' : ''}`} />
      </span>
      <span className="hidden lg:inline">Oscuro</span>
    </button>
  )
}

function EnVivo() {
  const conectado = useConectado()
  if (!conectado) return null
  return (
    <span className="hidden items-center gap-2 text-[.72rem] font-[550] text-tenue md:inline-flex" title="Los avisos llegan sin recargar">
      <span className="punto-vivo" aria-hidden="true" />
      En vivo
    </span>
  )
}

export function BannerCupon() {
  const sesion = useSesion()
  const [oculto, setOculto] = useState(false)
  const llegada = leerLlegada()
  // El cupón es para quien juega: al organizador no se le muestra.
  if (!llegada || oculto || sesion?.rol === 'organizador') return null
  return (
    <div className="bg-lima text-[#0a1a10]">
      <div className="mx-auto flex max-w-[1312px] items-center gap-4 px-[var(--gutter)] py-2.5 max-md:px-5">
        <span className="hidden text-xs font-bold sm:inline">Tu cupón</span>
        <p className="flex-1 text-sm">
          <strong data-cupon className="mr-2 rounded-md bg-[#0a1a10] px-2 py-0.5 font-mono font-semibold tracking-wide text-lima">
            {CUPON}
          </strong>
          <span className="font-medium">{DESCUENTO} % de descuento en tu primera inscripción pagada.</span>
        </p>
        <button type="button" onClick={() => setOculto(true)} className="grid h-11 w-11 place-items-center" aria-label="Ocultar el cupón">
          <X className="h-4 w-4" />
        </button>
      </div>
    </div>
  )
}

export function Marco() {
  const sesion = useSesion()
  const navegar = useNavigate()
  const lista = enlaces(sesion)

  const salir = () => {
    cerrarSesion()
    navegar('/')
  }

  const claseEnlace = ({ isActive }) =>
    `inline-flex min-h-10 items-center rounded-full px-4 text-[.84rem] font-[620] transition-colors ${isActive ? 'bg-marca-suave text-marca-tinta' : 'text-tenue hover:bg-superficie hover:text-texto'}`

  // En celular: hasta 4 accesos en la barra flotante.
  const movil = [...lista]
  if (!sesion) {
    movil.push({ a: '/entrar', texto: 'Entrar', Icono: LogIn }, { a: '/registro', texto: 'Crear cuenta', Icono: UserPlus })
  }

  return (
    <div className="flex min-h-screen flex-col bg-pagina text-texto">
      <a href="#contenido" className="sr-only focus:not-sr-only focus:fixed focus:left-3 focus:top-3 focus:z-[100] focus:rounded-lg focus:bg-texto focus:px-4 focus:py-2 focus:text-pagina">
        Saltar al contenido
      </a>

      <header className="sticky top-0 z-50 border-b border-linea bg-[color-mix(in_srgb,var(--page)_88%,transparent)] backdrop-blur-[14px]">
        <div className="relative mx-auto flex h-[64px] max-w-[1440px] items-center gap-3 px-[var(--gutter)] max-md:h-[58px] max-md:px-5">
          <nav aria-label="Principal" className="hidden flex-1 items-center gap-2 md:flex">
            {lista.map((e) => (
              <NavLink key={e.a} to={e.a} end={e.a === '/'} className={claseEnlace}>
                {e.texto}
              </NavLink>
            ))}
          </nav>
          <Marca className="md:absolute md:left-1/2 md:-translate-x-1/2 md:text-[1.3rem] max-md:flex-1" />
          <div className="flex items-center justify-end gap-4 md:flex-1">
            <EnVivo />
            <InterruptorTema />
            {sesion ? (
              <>
                <span className="hidden text-right text-[.78rem] leading-tight lg:block">
                  {sesion.nombre}
                  <span className="block text-tenue">{ROLES[sesion.rol] || sesion.rol}</span>
                </span>
                <button type="button" onClick={salir} className="boton-principal boton-chico" aria-label="Cerrar sesión">
                  <span className="max-sm:hidden">Salir</span>
                  <LogOut className="h-4 w-4" aria-hidden="true" />
                </button>
              </>
            ) : (
              <Link to="/entrar" className="boton-principal boton-chico max-md:hidden">
                Entrar
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
            )}
          </div>
        </div>
      </header>

      <BannerCupon />

      <main id="contenido" className="mx-auto w-full max-w-[1312px] flex-1 px-[var(--gutter)] pb-32 pt-12 max-md:px-5 md:pb-24 md:pt-16">
        <Outlet />
      </main>

      <footer className="border-t border-linea bg-superficie">
        <div className="mx-auto grid min-h-[118px] max-w-[1440px] grid-cols-1 items-center gap-4 px-[var(--gutter)] py-7 text-[.8rem] text-tenue max-md:px-5 max-md:pb-28 sm:grid-cols-[.7fr_1fr_.7fr]">
          <Marca />
          <p className="m-0 sm:text-center">Eventos deportivos en Manabí: elige, inscríbete y juega.</p>
          <div className="flex gap-5 sm:justify-self-end">
            <a href="/privacidad.html" className="enlace text-tenue">
              Privacidad
            </a>
            <span>Manta · Ecuador · © 2026</span>
          </div>
        </div>
      </footer>

      {/* Barra flotante en celular */}
      <nav
        aria-label="Navegación inferior"
        className="fixed inset-x-3 bottom-[calc(10px+env(safe-area-inset-bottom))] z-[90] rounded-[17px] border border-linea bg-[color-mix(in_srgb,var(--page)_92%,transparent)] p-[5px] shadow-[0_16px_48px_rgba(0,0,0,.18)] backdrop-blur-[18px] md:hidden"
      >
        <ul className="grid gap-0.5" style={{ gridTemplateColumns: `repeat(${Math.min(movil.length, 4)}, 1fr)` }}>
          {movil.slice(0, 4).map(({ a, texto, Icono }) => (
            <li key={a} className="min-w-0">
              <NavLink
                to={a}
                end={a === '/'}
                className={({ isActive }) =>
                  `grid min-h-[54px] place-items-center content-center gap-[3px] rounded-xl transition-colors ${isActive ? 'bg-marca text-marca-texto' : 'text-tenue'}`
                }
              >
                <Icono className="h-[19px] w-[19px]" aria-hidden="true" />
                <span className="max-w-full truncate text-[.66rem] font-bold">{texto}</span>
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
    </div>
  )
}
