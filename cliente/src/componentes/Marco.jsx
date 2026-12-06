// El marco de todas las pantallas: barra superior, banner del cupón, barra
// inferior en celular y pie con el enlace a Privacidad.
import { useState } from 'react'
import { Link, NavLink, Outlet, useNavigate } from 'react-router'
import { ChartColumn, ClipboardList, House, LogIn, LogOut, Tag, Ticket, UserPlus, X, Zap } from 'lucide-react'
import { cerrarSesion, useSesion } from '../sesion'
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

const claseEnlace = ({ isActive }) =>
  `rounded-lg px-3 py-2 text-sm font-medium ${isActive ? 'bg-white/15 text-white' : 'text-slate-300 hover:text-white'}`

export function Logo() {
  return (
    <Link to="/" className="flex items-center gap-2 text-lg font-bold text-white" style={{ fontFamily: 'var(--font-titulo)' }}>
      <span className="grid h-8 w-8 place-items-center rounded-lg bg-cancha">
        <Zap className="h-5 w-5 text-white" aria-hidden="true" />
      </span>
      EventoSports
    </Link>
  )
}

export function BannerCupon() {
  const sesion = useSesion()
  const [oculto, setOculto] = useState(false)
  const llegada = leerLlegada()
  // El cupón es para quien juega: al organizador no se le muestra.
  if (!llegada || oculto || sesion?.rol === 'organizador') return null
  return (
    <div className="bg-naranja text-white">
      <div className="mx-auto flex max-w-5xl items-center gap-3 px-4 py-3">
        <Tag className="h-5 w-5 shrink-0" aria-hidden="true" />
        <p className="flex-1 text-sm sm:text-base">
          ¡Bienvenido! Tu cupón: <strong data-cupon className="rounded bg-white/20 px-2 py-0.5 font-mono tracking-wide">{CUPON}</strong>{' '}
          · {DESCUENTO} % de descuento en tu primera inscripción pagada.
        </p>
        <button type="button" onClick={() => setOculto(true)} className="-m-2 p-3" aria-label="Ocultar el cupón">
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

  return (
    <div className="flex min-h-screen flex-col">
      <a href="#contenido" className="sr-only focus:not-sr-only focus:absolute focus:left-2 focus:top-2 focus:z-50 focus:rounded focus:bg-white focus:px-3 focus:py-2">
        Saltar al contenido
      </a>
      <header className="bg-noche">
        <div className="mx-auto flex max-w-5xl items-center gap-4 px-4 py-3">
          <Logo />
          <nav aria-label="Principal" className="hidden flex-1 gap-1 sm:flex">
            {lista.map((e) => (
              <NavLink key={e.a} to={e.a} end={e.a === '/'} className={claseEnlace}>
                {e.texto}
              </NavLink>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-2">
            {sesion ? (
              <>
                <span className="hidden text-right text-sm leading-tight text-white sm:block">
                  {sesion.nombre}
                  <span className="block text-xs text-slate-400">{ROLES[sesion.rol] || sesion.rol}</span>
                </span>
                <button type="button" onClick={salir} className="inline-flex min-h-11 items-center gap-2 rounded-lg px-3 text-sm text-slate-200 hover:text-white">
                  <LogOut className="h-4 w-4" aria-hidden="true" />
                  Cerrar sesión
                </button>
              </>
            ) : (
              <>
                <Link to="/entrar" className="inline-flex min-h-11 items-center gap-2 rounded-lg px-3 text-sm text-slate-200 hover:text-white">
                  <LogIn className="h-4 w-4" aria-hidden="true" />
                  Iniciar sesión
                </Link>
                <Link to="/registro" className="hidden min-h-11 items-center gap-2 rounded-lg bg-cancha px-3 text-sm font-semibold text-white hover:bg-cancha-oscuro sm:inline-flex">
                  <UserPlus className="h-4 w-4" aria-hidden="true" />
                  Crear cuenta
                </Link>
              </>
            )}
          </div>
        </div>
      </header>

      <BannerCupon />

      <main id="contenido" className="mx-auto w-full max-w-5xl flex-1 px-4 pb-28 pt-6 sm:pb-12">
        <Outlet />
      </main>

      <footer className="border-t border-slate-200 bg-white pb-20 sm:pb-0">
        <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-2 px-4 py-5 text-sm text-slate-600">
          <span>© 2026 EventoSports · Eventos deportivos en Manabí</span>
          <a href="/privacidad.html" className="font-medium text-cancha-oscuro underline">
            Privacidad
          </a>
        </div>
      </footer>

      {/* Barra inferior en celular */}
      <nav aria-label="Navegación inferior" className="fixed inset-x-0 bottom-0 z-40 border-t border-slate-200 bg-white sm:hidden">
        <ul className="flex">
          {lista.map(({ a, texto, Icono }) => (
            <li key={a} className="flex-1">
              <NavLink
                to={a}
                end={a === '/'}
                className={({ isActive }) =>
                  `flex min-h-14 flex-col items-center justify-center gap-0.5 text-xs ${isActive ? 'text-cancha-oscuro' : 'text-slate-600'}`
                }
              >
                <Icono className="h-5 w-5" aria-hidden="true" />
                {texto}
              </NavLink>
            </li>
          ))}
          {!sesion && (
            <li className="flex-1">
              <NavLink to="/registro" className="flex min-h-14 flex-col items-center justify-center gap-0.5 text-xs text-slate-600">
                <UserPlus className="h-5 w-5" aria-hidden="true" />
                Crear cuenta
              </NavLink>
            </li>
          )}
        </ul>
      </nav>
    </div>
  )
}
