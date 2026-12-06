// Crear cuenta. POST /registro (la sesión queda iniciada con el token).
// Si la persona llegó con ?ref=, viajan el origen y cuándo llegó.
import { useState } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'
import { ClipboardList, LoaderCircle, Trophy, UserPlus } from 'lucide-react'
import { api, ErrorApi, mensajeDe } from '../api'
import { iniciarSesion, inicioDe, useSesion } from '../sesion'
import { leerLlegada } from '../llegada'
import { textos } from '../textos'
import { MensajeError } from '../componentes/Momentos'

const USUARIO = /^[a-z0-9][a-z0-9._-]{2,29}$/
const CORREO = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

const volverSeguro = (v) => (v && v.startsWith('/') && !v.startsWith('//') ? v : '')

function OpcionRol({ valor, actual, alElegir, titulo, texto, Icono }) {
  const elegido = actual === valor
  return (
    <label
      className={`flex cursor-pointer flex-col gap-2 rounded-xl border-2 p-4 transition ${
        elegido ? 'border-cancha bg-green-50' : 'border-slate-200 bg-white hover:border-slate-300'
      }`}
    >
      <input type="radio" name="rol" value={valor} checked={elegido} onChange={() => alElegir(valor)} className="sr-only" />
      <Icono className={`h-7 w-7 ${elegido ? 'text-cancha' : 'text-slate-500'}`} aria-hidden="true" />
      <span className="font-semibold">{titulo}</span>
      <span className="text-sm text-slate-600">{texto}</span>
    </label>
  )
}

export default function Registro() {
  const sesion = useSesion()
  const [params] = useSearchParams()
  const navegar = useNavigate()
  const [d, setD] = useState({ rol: 'jugador', nombre: '', usuario: '', correo: '', clave: '', acepta_contacto: false })
  const [errores, setErrores] = useState({})
  const [enviando, setEnviando] = useState(false)
  const [error, setError] = useState('')
  const t = textos.registro
  const volver = volverSeguro(params.get('volver'))

  if (sesion && !enviando) return <Navigate to={volver || inicioDe(sesion.rol)} replace />

  const cambiar = (campo) => (e) => setD((x) => ({ ...x, [campo]: e.target.type === 'checkbox' ? e.target.checked : e.target.value }))

  const enviar = async (e) => {
    e.preventDefault()
    const usuario = d.usuario.trim().toLowerCase()
    const correo = d.correo.trim()
    const malos = {}
    if (!USUARIO.test(usuario)) malos.usuario = t.usuario
    if (!CORREO.test(correo)) malos.correo = t.correo
    if (d.clave.length < 8 || d.clave.length > 72) malos.clave = t.clave
    setErrores(malos)
    if (Object.keys(malos).length) {
      setError(t.vacio)
      return
    }
    setEnviando(true)
    setError('')
    const llegada = leerLlegada()
    try {
      const r = await api.registrar({
        usuario,
        clave: d.clave,
        correo,
        nombre: d.nombre.trim() || undefined,
        rol: d.rol,
        acepta_contacto: d.acepta_contacto,
        ...(llegada ? { origen: llegada.origen, llego: llegada.llego } : {}),
      })
      iniciarSesion(r.token)
      navegar(volver || inicioDe(r.rol), { replace: true })
    } catch (err) {
      const n = err instanceof ErrorApi ? err.estado : 0
      setError(n === 409 ? t.yaExiste : n === 429 ? t.muchas : n === 400 || n === 422 ? mensajeDe(err, t.error) : mensajeDe(err, t.error))
      setEnviando(false)
    }
  }

  const ayuda = (campo) =>
    errores[campo] && (
      <p id={`${campo}-error`} className="mt-1 text-sm text-red-700">
        {errores[campo]}
      </p>
    )

  return (
    <div className="mx-auto max-w-xl">
      <div className="tarjeta p-6 sm:p-8">
        <h1 className="text-2xl font-bold">Crear cuenta</h1>
        <p className="mt-1 text-slate-600">Es gratis y te toma un minuto.</p>
        <form onSubmit={enviar} className="mt-6 space-y-5" noValidate>
          <fieldset>
            <legend className="etiqueta mb-2">¿Para qué usarás EventoSports?</legend>
            <div className="grid gap-3 sm:grid-cols-2">
              <OpcionRol valor="jugador" actual={d.rol} alElegir={(rol) => setD((x) => ({ ...x, rol }))} titulo="Quiero jugar" texto="Busca eventos e inscríbete." Icono={Trophy} />
              <OpcionRol valor="organizador" actual={d.rol} alElegir={(rol) => setD((x) => ({ ...x, rol }))} titulo="Organizo eventos" texto="Publica eventos y recibe inscripciones." Icono={ClipboardList} />
            </div>
          </fieldset>
          <div>
            <label htmlFor="nombre" className="etiqueta">Nombre para mostrar <span className="font-normal text-slate-500">(opcional)</span></label>
            <input id="nombre" autoComplete="name" maxLength={60} value={d.nombre} onChange={cambiar('nombre')} className="campo" placeholder="María Cedeño" />
          </div>
          <div>
            <label htmlFor="usuario" className="etiqueta">Usuario</label>
            <input
              id="usuario"
              autoComplete="username"
              autoCapitalize="none"
              maxLength={30}
              value={d.usuario}
              onChange={cambiar('usuario')}
              className="campo"
              placeholder="maria.cedeno"
              aria-invalid={!!errores.usuario}
              aria-describedby={errores.usuario ? 'usuario-error' : undefined}
            />
            {ayuda('usuario')}
          </div>
          <div>
            <label htmlFor="correo" className="etiqueta">Correo</label>
            <input
              id="correo"
              type="email"
              autoComplete="email"
              maxLength={120}
              value={d.correo}
              onChange={cambiar('correo')}
              className="campo"
              placeholder="maria@correo.com"
              aria-invalid={!!errores.correo}
              aria-describedby={errores.correo ? 'correo-error' : undefined}
            />
            {ayuda('correo')}
          </div>
          <div>
            <label htmlFor="clave" className="etiqueta">Contraseña <span className="font-normal text-slate-500">(mínimo 8 caracteres)</span></label>
            <input
              id="clave"
              type="password"
              autoComplete="new-password"
              maxLength={72}
              value={d.clave}
              onChange={cambiar('clave')}
              className="campo"
              aria-invalid={!!errores.clave}
              aria-describedby={errores.clave ? 'clave-error' : undefined}
            />
            {ayuda('clave')}
          </div>
          <label className="flex items-start gap-3">
            <input type="checkbox" checked={d.acepta_contacto} onChange={cambiar('acepta_contacto')} className="mt-1 h-5 w-5 accent-cancha" />
            <span className="text-sm text-slate-700">Acepto que me contacten para contarme de nuevos eventos (opcional).</span>
          </label>
          <p className="text-sm">
            <a href="/privacidad.html" className="font-semibold text-cancha-oscuro underline">
              Lee cómo cuidamos tus datos
            </a>
          </p>
          <MensajeError error={error} />
          <button type="submit" disabled={enviando} className="boton-principal w-full">
            {enviando ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <UserPlus className="h-4 w-4" aria-hidden="true" />}
            {enviando ? t.cargando : 'Crear mi cuenta'}
          </button>
        </form>
        <p className="mt-6 text-center text-sm text-slate-600">
          ¿Ya tienes cuenta?{' '}
          <Link to="/entrar" className="font-semibold text-cancha-oscuro underline">
            Inicia sesión
          </Link>
        </p>
      </div>
    </div>
  )
}
