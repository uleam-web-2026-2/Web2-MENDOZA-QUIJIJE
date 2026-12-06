// El embudo: quien llega por el enlace de una publicación (?ref=tiktok)
// recibe el cupón. Se guarda el origen y cuándo llegó, para enviarlos al
// registrarse (POST /registro: origen y llego).
const CLAVE = 'eventosports.llegada'
export const CUPON = 'BIENVENIDA10'
export const DESCUENTO = 10 // por ciento

export function guardarLlegada() {
  const ref = new URLSearchParams(window.location.search).get('ref')
  if (!ref || leerLlegada()) return
  const origen = ref.trim().toLowerCase().slice(0, 30)
  if (!origen) return
  localStorage.setItem(CLAVE, JSON.stringify({ origen, llego: new Date().toISOString() }))
}

export function leerLlegada() {
  try {
    const v = JSON.parse(localStorage.getItem(CLAVE) || 'null')
    return v && v.origen ? v : null
  } catch {
    return null
  }
}
