// El último pago con tarjeta de una inscripción (GET /inscripciones/{id}/pago).
// Mientras está pendiente se dice en texto y se vuelve a consultar cada 5 s,
// por si el aviso del WebSocket no llegó, y se despierta pagos si dormía.
import { useEffect, useState } from 'react'
import { CircleAlert, CircleCheck, LoaderCircle, RefreshCw } from 'lucide-react'
import { api, despertarPagos } from '../api'
import { useAvisos } from '../avisos'
import { centavos } from '../formato'
import { textos } from '../textos'

export function usePago(inscripcionId, activo = true) {
  const [pago, setPago] = useState(undefined) // undefined: cargando · null: sin pago
  const [vuelta, setVuelta] = useState(0)

  useEffect(() => {
    if (!activo) return
    let vivo = true
    api.verPago(inscripcionId).then(
      (p) => vivo && setPago(p),
      () => vivo && setPago((antes) => (antes === undefined ? null : antes)),
    )
    return () => {
      vivo = false
    }
  }, [inscripcionId, activo, vuelta])

  // Pendiente: se consulta otra vez cada 5 s.
  useEffect(() => {
    if (pago?.estado !== 'pendiente') return
    despertarPagos()
    const t = setTimeout(() => setVuelta((v) => v + 1), 5000)
    return () => clearTimeout(t)
  }, [pago, vuelta])

  useAvisos((a) => {
    if (a.id === Number(inscripcionId) && a.tipo?.startsWith('pago_')) setVuelta((v) => v + 1)
  })

  return { pago, recargar: () => setVuelta((v) => v + 1), poner: setPago }
}

export function EstadoPago({ pago, detalle = false, onRevisar }) {
  if (!pago) return null
  const t = textos.pago
  if (pago.estado === 'pendiente') {
    return (
      <div role="status" className="flex items-start gap-2 rounded-[12px] border border-linea bg-superficie px-4 py-3 text-sm text-texto">
        <LoaderCircle className="mt-0.5 h-4 w-4 shrink-0 animate-spin" aria-hidden="true" />
        <div>
          <p>
            <strong>{t.pendiente}</strong> · {t.pendienteDetalle}
          </p>
          {onRevisar && (
            <button type="button" onClick={onRevisar} className="boton-secundario mt-3">
              <RefreshCw className="h-4 w-4" aria-hidden="true" />
              {t.revisarAhora}
            </button>
          )}
        </div>
      </div>
    )
  }
  if (pago.estado === 'rechazado') {
    return (
      <div className="flex items-start gap-2 rounded-[12px] border border-linea bg-superficie px-4 py-3 text-sm text-texto">
        <CircleAlert className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
        <p>
          <strong>{t.rechazado}</strong>
          {pago.motivo ? `: ${pago.motivo}` : ''}. {t.reintentar}
        </p>
      </div>
    )
  }
  return (
    <div className="flex items-start gap-2 rounded-[12px] border border-linea bg-superficie px-4 py-3 text-sm text-texto">
      <CircleCheck className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      <div>
        <p>
          <strong>{t.aprobado}</strong>
        </p>
        {detalle && (
          <p className="mt-1">
            Cobrado {centavos(pago.monto_cobrado)}
            {pago.monto_cobrado < pago.monto && ` (antes ${centavos(pago.monto)}, con el cupón ${pago.cupon})`} con la tarjeta terminada en{' '}
            {pago.tarjeta_final}.{pago.motivo ? ` Nota: ${pago.motivo}.` : ''}
          </p>
        )}
      </div>
    </div>
  )
}
