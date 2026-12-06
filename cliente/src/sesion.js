// La sesión vive en sessionStorage: se borra al cerrar la pestaña.
// El token es un JWT; su contenido se lee (no se verifica: eso lo hace la API).
import { useSyncExternalStore } from 'react'

const CLAVE = 'eventosports.token'
const oyentes = new Set()
let cache = { token: undefined, sesion: null }

function contenido(token) {
  try {
    const parte = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    const bytes = Uint8Array.from(atob(parte), (c) => c.charCodeAt(0))
    return JSON.parse(new TextDecoder().decode(bytes))
  } catch {
    return null
  }
}

function leer() {
  const token = sessionStorage.getItem(CLAVE)
  if (token === cache.token) return cache.sesion
  let sesion = null
  const p = token ? contenido(token) : null
  if (p && p.sub && p.rol) {
    sesion = { token, id: Number(p.sub), nombre: p.nombre || '', rol: p.rol, vence: (p.exp || 0) * 1000 }
  }
  cache = { token, sesion }
  return sesion
}

// La sesión actual, o null si no hay o ya venció (sin efectos: React la
// llama al dibujar).
export function sesionActual() {
  const s = leer()
  return s && s.vence && Date.now() >= s.vence ? null : s
}

export function iniciarSesion(token) {
  sessionStorage.setItem(CLAVE, token)
  oyentes.forEach((fn) => fn())
}

export function cerrarSesion() {
  sessionStorage.removeItem(CLAVE)
  oyentes.forEach((fn) => fn())
}

function suscribir(fn) {
  oyentes.add(fn)
  return () => oyentes.delete(fn)
}

// Hook: la sesión, que se actualiza sola al entrar o salir.
export function useSesion() {
  return useSyncExternalStore(suscribir, sesionActual)
}

// A dónde va cada rol después de entrar.
export function inicioDe(rol) {
  return rol === 'organizador' ? '/mis-eventos' : '/'
}
