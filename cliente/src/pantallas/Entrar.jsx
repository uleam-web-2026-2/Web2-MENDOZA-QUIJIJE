// Iniciar sesión. POST /login
import { useState } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'
import { ArrowRight, LoaderCircle } from 'lucide-react'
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
    <div className="grid gap-12 lg:grid-cols-[1fr_minmax(0,440px)] lg:gap-24">
      <header>
        <span className="etiqueta-num">Iniciar sesión</span>
        <h1 className="titular mt-6">
          Entra a tu cuenta.<span className="remate">Inscríbete o publica tus eventos.</span>
        </h1>
      </header>
      <div>
        {params.get('vencida') && <p className="mt-4 rounded-[12px] border border-linea bg-superficie px-4 py-3 text-sm text-texto">{textos.general.sesionVencida}</p>}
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
            {enviando ? t.cargando : 'Entrar'}
            {enviando ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <ArrowRight className="h-4 w-4" aria-hidden="true" />}
          </button>
        </form>
        <p className="mt-6 text-center text-sm text-tenue">
          ¿No tienes cuenta?{' '}
          <Link to={`/registro${volver ? `?volver=${encodeURIComponent(volver)}` : ''}`} className="enlace">
            Crea una gratis
          </Link>
        </p>
      </div>
    </div>
  )
}
