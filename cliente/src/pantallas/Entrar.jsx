// Iniciar sesión. POST /login
import { useState } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'
import { LoaderCircle, LogIn } from 'lucide-react'
import { api, ErrorApi } from '../api'
import { iniciarSesion, inicioDe, sesionActual, useSesion } from '../sesion'
import { textos } from '../textos'
import { MensajeError } from '../componentes/Momentos'

// Solo se vuelve a direcciones propias (nunca a otra página).
const volverSeguro = (v) => (v && v.startsWith('/') && !v.startsWith('//') ? v : '')

export default function Entrar() {
  const sesion = useSesion()
  const [params] = useSearchParams()
  const navegar = useNavigate()
  const [datos, setDatos] = useState({ usuario: '', clave: '' })
  const [enviando, setEnviando] = useState(false)
  const [error, setError] = useState('')
  const t = textos.entrar
  const volver = volverSeguro(params.get('volver'))

  if (sesion && !enviando) return <Navigate to={volver || inicioDe(sesion.rol)} replace />

  const enviar = async (e) => {
    e.preventDefault()
    if (!datos.usuario.trim() || !datos.clave) {
      setError(t.vacio)
      return
    }
    setEnviando(true)
    setError('')
    try {
      const r = await api.entrar(datos.usuario.trim().toLowerCase(), datos.clave)
      iniciarSesion(r.token)
      navegar(volver || inicioDe(sesionActual()?.rol), { replace: true })
    } catch (err) {
      const n = err instanceof ErrorApi ? err.estado : 0
      setError(n === 401 ? t.error : n === 429 ? t.muchosIntentos : n === 0 ? textos.general.sinConexion : n === 400 ? t.vacio : textos.general.errorDesconocido)
      setEnviando(false)
    }
  }

  return (
    <div className="mx-auto max-w-md">
      <div className="tarjeta p-6 sm:p-8">
        <h1 className="text-2xl font-bold">Iniciar sesión</h1>
        <p className="mt-1 text-slate-600">Entra para inscribirte o para organizar tus eventos.</p>
        {params.get('vencida') && <p className="mt-4 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900">{textos.general.sesionVencida}</p>}
        <form onSubmit={enviar} className="mt-6 space-y-4" noValidate>
          <div>
            <label htmlFor="usuario" className="etiqueta">Usuario</label>
            <input
              id="usuario"
              autoComplete="username"
              autoCapitalize="none"
              value={datos.usuario}
              onChange={(e) => setDatos((d) => ({ ...d, usuario: e.target.value }))}
              className="campo"
            />
          </div>
          <div>
            <label htmlFor="clave" className="etiqueta">Contraseña</label>
            <input
              id="clave"
              type="password"
              autoComplete="current-password"
              value={datos.clave}
              onChange={(e) => setDatos((d) => ({ ...d, clave: e.target.value }))}
              className="campo"
            />
          </div>
          <MensajeError error={error} />
          <button type="submit" disabled={enviando} className="boton-principal w-full">
            {enviando ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <LogIn className="h-4 w-4" aria-hidden="true" />}
            {enviando ? t.cargando : 'Entrar'}
          </button>
        </form>
        <p className="mt-6 text-center text-sm text-slate-600">
          ¿No tienes cuenta?{' '}
          <Link to={`/registro${volver ? `?volver=${encodeURIComponent(volver)}` : ''}`} className="font-semibold text-cancha-oscuro underline">
            Crea una gratis
          </Link>
        </p>
      </div>
    </div>
  )
}
