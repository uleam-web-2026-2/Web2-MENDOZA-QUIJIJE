// Avisos en vivo por WebSocket (wss://…/ws?token=…). Cada aviso es un JSON
// con tipo e id; se muestra como aviso flotante y las pantallas que lo
// escuchan vuelven a pedir sus datos, sin recargar.
import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react'
import { Link } from 'react-router'
import { Bell, X } from 'lucide-react'
import { direccionAvisos } from './api'
import { useSesion } from './sesion'
import { textos } from './textos'
import { ESTADOS } from './formato'

const Contexto = createContext(null)

function textoDe(aviso, rol) {
  const t = textos.avisos
  switch (aviso.tipo) {
    case 'inscripcion_nueva':
      return { texto: t.inscripcionNueva, enlace: aviso.evento_id && `/eventos/${aviso.evento_id}/inscritos` }
    case 'estado_cambiado':
      return { texto: t.estadoCambiado(ESTADOS[aviso.estado] || aviso.estado), enlace: `/inscripciones/${aviso.id}` }
    case 'pago_aprobado':
      return rol === 'organizador'
        ? { texto: t.pagoAprobadoOrganizador, enlace: aviso.evento_id && `/eventos/${aviso.evento_id}/inscritos` }
        : { texto: t.pagoAprobado, enlace: `/inscripciones/${aviso.id}`, bien: true }
    case 'pago_rechazado':
      return { texto: t.pagoRechazado(aviso.motivo), enlace: `/inscripciones/${aviso.id}`, mal: true }
    default:
      return null
  }
}

export function ProveedorAvisos({ children }) {
  const sesion = useSesion()
  const [flotantes, setFlotantes] = useState([])
  const [conectado, setConectado] = useState(false)
  const oyentes = useRef(new Set())
  const siguiente = useRef(1)

  const quitar = useCallback((id) => setFlotantes((l) => l.filter((f) => f.id !== id)), [])

  const mostrar = useCallback(
    (f) => {
      const id = siguiente.current++
      setFlotantes((l) => [...l.slice(-3), { ...f, id }])
      setTimeout(() => quitar(id), 8000)
    },
    [quitar],
  )

  const token = sesion?.token
  const rol = sesion?.rol
  const vence = sesion?.vence

  useEffect(() => {
    if (!token) {
      setConectado(false)
      return
    }
    let ws
    let cerrado = false
    let intento = 0
    let espera

    const conectar = () => {
      ws = new WebSocket(direccionAvisos(token))
      ws.onopen = () => {
        intento = 0
        setConectado(true)
      }
      ws.onmessage = (e) => {
        let aviso
        try {
          aviso = JSON.parse(e.data)
        } catch {
          return
        }
        const f = textoDe(aviso, rol)
        if (f) mostrar(f)
        oyentes.current.forEach((fn) => fn(aviso))
      }
      ws.onclose = () => {
        setConectado(false)
        if (cerrado || (vence && Date.now() >= vence)) return
        // Se reconecta con espera creciente: 1 s, 2 s, 4 s… hasta 30 s.
        espera = setTimeout(conectar, Math.min(30000, 1000 * 2 ** intento++))
      }
    }
    conectar()

    return () => {
      cerrado = true
      clearTimeout(espera)
      ws?.close()
    }
  }, [token, rol, vence, mostrar])

  const escuchar = useCallback((fn) => {
    oyentes.current.add(fn)
    return () => oyentes.current.delete(fn)
  }, [])

  return (
    <Contexto.Provider value={{ escuchar, mostrar, conectado }}>
      {children}
      <div
        aria-live="polite"
        className="fixed inset-x-3 bottom-24 z-[95] flex flex-col items-end gap-2 sm:bottom-6 sm:left-auto sm:right-6 sm:w-96"
      >
        {flotantes.map((f) => (
          <div
            key={f.id}
            role="status"
            className="flex w-full items-start gap-3 rounded-xl border border-inverso-linea bg-inverso p-4 text-inverso-texto shadow-[0_16px_48px_rgba(0,0,0,.18)]"
          >
            <Bell className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
            <div className="flex-1 text-sm">
              <p className="font-medium">{f.texto}</p>
              {f.enlace && (
                <Link to={f.enlace} onClick={() => quitar(f.id)} className="mt-1 inline-block font-semibold underline underline-offset-4">
                  Ver
                </Link>
              )}
            </div>
            <button type="button" onClick={() => quitar(f.id)} className="-m-2 grid h-10 w-10 place-items-center text-inverso-tenue" aria-label="Cerrar aviso">
              <X className="h-4 w-4" />
            </button>
          </div>
        ))}
      </div>
    </Contexto.Provider>
  )
}

// Hook: llama a fn con cada aviso que llega (para refrescar la pantalla).
export function useAvisos(fn) {
  const ctx = useContext(Contexto)
  const ultima = useRef(fn)
  ultima.current = fn
  useEffect(() => ctx?.escuchar((a) => ultima.current(a)), [ctx])
}

// Hook: muestra un aviso flotante propio (por ejemplo, «Evento publicado»).
export function useMostrarAviso() {
  return useContext(Contexto)?.mostrar || (() => {})
}

// Hook: si el aviso en vivo (WebSocket) está conectado.
export function useConectado() {
  return useContext(Contexto)?.conectado || false
}
