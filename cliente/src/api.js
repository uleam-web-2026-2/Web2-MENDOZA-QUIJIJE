// Todas las llamadas a la API de EventoSports (contrato: docs/openapi.yaml).
// El cliente no guarda claves: la IA y los pagos los llama la API.
import { sesionActual, cerrarSesion } from './sesion'
import { textos } from './textos'

export const BASE = (import.meta.env.VITE_API_URL || 'https://eventosports.onrender.com').replace(/\/+$/, '')

// El servicio de pagos duerme en el plan gratis de Render y la API no lo
// llama (solo deja el pedido en la cola). Si un pago sigue pendiente, el
// cliente toca GET /salud de pagos para despertarlo; la respuesta no se lee.
const PAGOS = (import.meta.env.VITE_PAGOS_URL || 'https://eventosports-pagos.onrender.com').replace(/\/+$/, '')
let ultimoToque = 0
export function despertarPagos() {
  const ahora = Date.now()
  if (ahora - ultimoToque < 60_000) return
  ultimoToque = ahora
  fetch(`${PAGOS}/salud`, { mode: 'no-cors', cache: 'no-store' }).catch(() => {})
}

// La dirección del WebSocket: la misma base con ws/wss y el token en la
// dirección (el navegador no deja poner cabeceras en un WebSocket).
export function direccionAvisos(token) {
  return `${BASE.replace(/^http/, 'ws')}/ws?token=${encodeURIComponent(token)}`
}

export class ErrorApi extends Error {
  constructor(estado, mensaje) {
    super(mensaje)
    this.estado = estado
  }
}

async function pedir(metodo, ruta, cuerpo) {
  const sesion = sesionActual()
  const cabeceras = {}
  if (cuerpo !== undefined) cabeceras['Content-Type'] = 'application/json'
  if (sesion) cabeceras.Authorization = `Bearer ${sesion.token}`

  let r
  try {
    r = await fetch(BASE + ruta, {
      method: metodo,
      headers: cabeceras,
      body: cuerpo === undefined ? undefined : JSON.stringify(cuerpo),
    })
  } catch {
    throw new ErrorApi(0, textos.general.sinConexion)
  }

  let datos = null
  const texto = await r.text()
  if (texto) {
    try {
      datos = JSON.parse(texto)
    } catch {
      datos = null
    }
  }

  // Token vencido o inválido en una ruta con sesión: se sale y se vuelve a
  // «Iniciar sesión» con un mensaje amable.
  if (r.status === 401 && sesion && ruta !== '/login') {
    cerrarSesion()
    window.location.assign(`/entrar?vencida=1&volver=${encodeURIComponent(window.location.pathname)}`)
  }
  if (!r.ok) throw new ErrorApi(r.status, (datos && datos.error) || textos.general.errorDesconocido)
  return datos
}

// El mensaje para la persona: el de la API cuando es una regla del negocio
// (ya viene en español), y el de la pantalla cuando es un fallo técnico.
export function mensajeDe(error, porDefecto) {
  if (!(error instanceof ErrorApi)) return porDefecto || textos.general.errorDesconocido
  if (error.estado === 0) return textos.general.sinConexion
  if (error.estado >= 500 || error.estado === 401) return porDefecto || textos.general.errorDesconocido
  const m = error.message || ''
  return m ? m.charAt(0).toUpperCase() + m.slice(1) + (/[.!?]$/.test(m) ? '' : '.') : porDefecto
}

const conFiltros = (filtros) => {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(filtros || {})) if (v) p.set(k, v)
  const q = p.toString()
  return q ? `?${q}` : ''
}

export const api = {
  salud: () => pedir('GET', '/salud'),

  // Usuarios
  registrar: (datos) => pedir('POST', '/registro', datos),
  entrar: (usuario, clave) => pedir('POST', '/login', { usuario, clave }),

  // Eventos
  eventos: (filtros) => pedir('GET', `/eventos${conFiltros(filtros)}`),
  evento: (id) => pedir('GET', `/eventos/${id}`),
  interpretar: (texto) => pedir('POST', '/eventos/interpretar', { texto }),
  crearEvento: (datos) => pedir('POST', '/eventos', datos),
  sedes: () => pedir('GET', '/sedes'),

  // Inscripciones
  inscribirme: (eventoId) => pedir('POST', `/eventos/${eventoId}/inscripciones`),
  inscritos: (eventoId) => pedir('GET', `/eventos/${eventoId}/inscripciones`),
  misInscripciones: () => pedir('GET', '/inscripciones'),
  inscripcion: (id) => pedir('GET', `/inscripciones/${id}`),
  cambiarEstado: (id, cambio) => pedir('PATCH', `/inscripciones/${id}/estado`, cambio),

  // Pagos con tarjeta (el resultado llega por el WebSocket)
  pagar: (id, tarjeta, cupon) => pedir('POST', `/inscripciones/${id}/pago`, cupon ? { tarjeta, cupon } : { tarjeta }),
  // El último pago con tarjeta, o null si la inscripción no tiene ninguno.
  verPago: async (id) => {
    try {
      return await pedir('GET', `/inscripciones/${id}/pago`)
    } catch (e) {
      if (e instanceof ErrorApi && e.estado === 404) return null
      throw e
    }
  },

  // Cambio del cliente · pago con DeUna o en efectivo, que confirma el organizador.
  pagarLocal: (id, medio) => pedir('POST', `/inscripciones/${id}/pago-local`, { medio }),
  // El último pago local, o null si la inscripción no tiene ninguno.
  verPagoLocal: async (id) => {
    try {
      return await pedir('GET', `/inscripciones/${id}/pago-local`)
    } catch (e) {
      if (e instanceof ErrorApi && e.estado === 404) return null
      throw e
    }
  },
  confirmarPagoLocal: (id, comprobante) => pedir('POST', `/inscripciones/${id}/pago-local/confirmacion`, comprobante ? { comprobante } : {}),

  // Reportes (GraphQL). Una respuesta 200 con errors cuenta como error.
  reporte: async (query, operationName, variables) => {
    const r = await pedir('POST', '/graphql', { query, operationName, variables })
    if (!r || r.errors?.length || !r.data) throw new ErrorApi(500, textos.reportes.error)
    return r.data
  },
}
