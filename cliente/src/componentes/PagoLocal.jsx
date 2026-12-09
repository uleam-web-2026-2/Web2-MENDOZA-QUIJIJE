// Cambio del cliente · pagar con DeUna o en efectivo.
// GET/POST /inscripciones/{id}/pago-local y POST .../pago-local/confirmacion.
// El jugador elige el medio y recibe una referencia; el organizador del
// evento lo confirma (DeUna pide el número de comprobante; efectivo no).
// Plazos de la API: DeUna 24 h, efectivo 2 h.
import { useEffect, useState } from 'react'
import { Banknote, Check, CircleAlert, CircleCheck, Clock, LoaderCircle, Smartphone } from 'lucide-react'
import { api } from '../api'
import { centavos, fechaHora } from '../formato'
import { MensajeError } from './Momentos'

const MEDIOS = { deuna: 'DeUna', efectivo: 'efectivo' }

export function usePagoLocal(inscripcionId, activo = true) {
  const [pago, setPago] = useState(undefined) // undefined: cargando · null: sin pago
  const [vuelta, setVuelta] = useState(0)
  useEffect(() => {
    if (!activo) return
    let vivo = true
    api.verPagoLocal(inscripcionId).then(
      (p) => vivo && setPago(p),
      () => vivo && setPago((antes) => (antes === undefined ? null : antes)),
    )
    return () => {
      vivo = false
    }
  }, [inscripcionId, activo, vuelta])
  return { pagoLocal: pago, recargarLocal: () => setVuelta((v) => v + 1) }
}

// Botones del jugador: se muestran con la inscripción reservada y sin pago en curso.
export function BotonesPagoLocal({ inscripcionId, alPagar }) {
  const [trabajando, setTrabajando] = useState('')
  const [error, setError] = useState(null)
  const pagar = async (medio) => {
    setTrabajando(medio)
    setError(null)
    try {
      await api.pagarLocal(inscripcionId, medio)
      alPagar?.()
    } catch (e) {
      setError(e)
    } finally {
      setTrabajando('')
    }
  }
  const icono = (medio, Icono) => (trabajando === medio ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <Icono className="h-4 w-4" aria-hidden="true" />)
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap gap-2">
        <button type="button" className="boton-secundario" disabled={!!trabajando} onClick={() => pagar('deuna')}>
          {icono('deuna', Smartphone)}
          Pagar con DeUna
        </button>
        <button type="button" className="boton-secundario" disabled={!!trabajando} onClick={() => pagar('efectivo')}>
          {icono('efectivo', Banknote)}
          Pagar en efectivo
        </button>
      </div>
      <MensajeError error={error} />
    </div>
  )
}

// El estado del pago local, y para el organizador el botón de confirmar.
export function EstadoPagoLocal({ pago, inscripcionId, rol, alCambiar }) {
  const [comprobante, setComprobante] = useState('')
  const [trabajando, setTrabajando] = useState(false)
  const [error, setError] = useState(null)
  if (!pago) return null
  const medio = MEDIOS[pago.medio] || pago.medio

  const confirmar = async (e) => {
    e.preventDefault()
    setTrabajando(true)
    setError(null)
    try {
      await api.confirmarPagoLocal(inscripcionId, pago.medio === 'deuna' ? comprobante.trim() : undefined)
      setComprobante('')
      alCambiar?.()
    } catch (err) {
      setError(err)
    } finally {
      setTrabajando(false)
    }
  }

  const caja = 'flex items-start gap-2 rounded-[12px] border border-linea bg-superficie px-4 py-3 text-sm text-texto'

  if (pago.estado === 'confirmado') {
    return (
      <div className={caja}>
        <CircleCheck className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
        <p>
          <strong>Pago con {medio} confirmado</strong> · {centavos(pago.monto)}, referencia {pago.referencia}
          {pago.comprobante ? `, comprobante ${pago.comprobante}` : ''}.
        </p>
      </div>
    )
  }
  if (pago.estado === 'vencido' || pago.estado === 'anulado') {
    return (
      <div className={caja}>
        <CircleAlert className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
        <p>
          <strong>El pago con {medio} {pago.estado === 'vencido' ? 'se venció sin confirmar' : 'se anuló'}</strong> (referencia {pago.referencia}).
        </p>
      </div>
    )
  }

  // por_confirmar
  return (
    <div className="space-y-3">
      <div role="status" className={caja}>
        <Clock className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
        <div>
          <p>
            <strong>Pago con {medio} por confirmar</strong> · {centavos(pago.monto)}
          </p>
          <p className="mt-1">
            Referencia <span className="font-mono">{pago.referencia}</span>. Vence: {fechaHora(pago.vence)}
          </p>
          {rol === 'jugador' && (
            <p className="mt-1 text-tenue">
              {pago.medio === 'deuna'
                ? 'Paga desde la app DeUna al organizador y pon la referencia en el concepto. Él confirma con el número de comprobante.'
                : 'Entrega el dinero al organizador en la cancha. Él confirma el pago aquí.'}
            </p>
          )}
        </div>
      </div>
      {rol === 'organizador' && (
        <form onSubmit={confirmar} className="space-y-3 rounded-[12px] border border-linea bg-superficie p-5">
          {pago.medio === 'deuna' && (
            <div>
              <label htmlFor={`comprobante-${inscripcionId}`} className="etiqueta">Número de comprobante de DeUna</label>
              <input
                id={`comprobante-${inscripcionId}`}
                value={comprobante}
                onChange={(e) => setComprobante(e.target.value)}
                placeholder="DU-889012"
                maxLength={40}
                className="campo"
              />
            </div>
          )}
          <button type="submit" className="boton-principal" disabled={trabajando}>
            {trabajando ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <Check className="h-4 w-4" aria-hidden="true" />}
            Confirmar pago {pago.medio === 'deuna' ? 'con DeUna' : 'en efectivo'}
          </button>
          <MensajeError error={error} />
        </form>
      )}
    </div>
  )
}
