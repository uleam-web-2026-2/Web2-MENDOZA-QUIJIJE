// Nombres en pantalla, fechas en hora de Ecuador y montos en dólares.
const ZONA = 'America/Guayaquil'

export const DEPORTES = { futbol: 'Fútbol', padel: 'Pádel', tenis: 'Tenis', basquet: 'Básquet', natacion: 'Natación' }
export const NIVELES = { casual: 'Casual', amateur: 'Amateur', competitivo: 'Competitivo' }
export const GENEROS = { masculino: 'Masculino', femenino: 'Femenino', mixto: 'Mixto' }
export const ESTADOS = {
  reservada: 'Reservada',
  pago_por_verificar: 'Pago por verificar',
  confirmada: 'Confirmada',
  cancelada: 'Cancelada',
}
export const ROLES = { jugador: 'Jugador', organizador: 'Organizador' }

const fFechaHora = new Intl.DateTimeFormat('es-EC', {
  timeZone: ZONA,
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  hour: '2-digit',
  minute: '2-digit',
})
const fFecha = new Intl.DateTimeFormat('es-EC', { timeZone: ZONA, weekday: 'long', day: 'numeric', month: 'long' })
const fCorta = new Intl.DateTimeFormat('es-EC', { timeZone: ZONA, day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
const fDia = new Intl.DateTimeFormat('en-CA', { timeZone: ZONA, year: 'numeric', month: '2-digit', day: '2-digit' })
const fDinero = new Intl.NumberFormat('es-EC', { style: 'currency', currency: 'USD' })

const mayuscula = (t) => t.charAt(0).toUpperCase() + t.slice(1)

export const fechaHora = (iso) => mayuscula(fFechaHora.format(new Date(iso)))
export const fechaCorta = (iso) => fCorta.format(new Date(iso))
// «2026-12-12» → «Sábado, 12 de diciembre» (el día se toma a mediodía de Ecuador).
export const diaLargo = (dia) => mayuscula(fFecha.format(new Date(`${dia}T12:00:00-05:00`)))
// El día de una fecha en Ecuador, como 2026-12-12 (para filtrar por día).
export const diaDe = (iso) => fDia.format(new Date(iso))
export const hoy = () => diaDe(new Date().toISOString())

export const dinero = (n) => fDinero.format(n)
export const centavos = (c) => fDinero.format((c || 0) / 100)
export const precio = (n) => (n > 0 ? fDinero.format(n) : 'Gratis')
