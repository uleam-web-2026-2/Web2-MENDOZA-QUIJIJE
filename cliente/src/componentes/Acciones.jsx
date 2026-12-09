// Los botones que cada persona puede usar según el estado de la inscripción
// (máquina de estados de PATCH /inscripciones/{id}/estado). Solo se muestran
// los que tocan.
import { useState } from 'react'
import { Link } from 'react-router'
import { Check, CreditCard, Landmark, LoaderCircle, X } from 'lucide-react'
import { api } from '../api'
import { textos } from '../textos'
import { MensajeError } from './Momentos'

export function Acciones({ inscripcion, evento, rol, alCambiar, pagoPendiente = false, pagoLocalEnCurso = false }) {
  const [trabajando, setTrabajando] = useState('')
  const [error, setError] = useState(null)
  const [transferencia, setTransferencia] = useState(null) // {banco, referencia} cuando el formulario está abierto

  const { id, estado } = inscripcion
  const conPrecio = (evento?.precio || 0) > 0

  const cambiar = async (nuevo, extra = {}, confirmar) => {
    if (confirmar && !window.confirm(confirmar)) return
    setTrabajando(nuevo)
    setError(null)
    try {
      const i = await api.cambiarEstado(id, { estado: nuevo, ...extra })
      setTransferencia(null)
      alCambiar?.(i)
    } catch (e) {
      setError(e)
    } finally {
      setTrabajando('')
    }
  }

  const enviarTransferencia = (e) => {
    e.preventDefault()
    const banco = transferencia.banco.trim()
    const referencia = transferencia.referencia.trim()
    if (!banco || !referencia) {
      setError(textos.transferencia.faltan)
      return
    }
    cambiar('pago_por_verificar', { banco, referencia })
  }

  const cancelar = () => cambiar('cancelada', {}, '¿Seguro que quieres cancelar esta inscripción? No se puede deshacer.')
  const girando = (n) => trabajando === n && <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" />

  const botones = []
  if (rol === 'jugador') {
    if (estado === 'reservada' && conPrecio && !pagoPendiente && !pagoLocalEnCurso) {
      botones.push(
        <Link key="tarjeta" to={`/inscripciones/${id}/pago`} className="boton-principal">
          <CreditCard className="h-4 w-4" aria-hidden="true" />
          Pagar con tarjeta
        </Link>,
      )
      if (!transferencia) {
        botones.push(
          <button key="transferencia" type="button" className="boton-secundario" onClick={() => setTransferencia({ banco: '', referencia: '' })}>
            <Landmark className="h-4 w-4" aria-hidden="true" />
            Registrar transferencia
          </button>,
        )
      }
    }
    if (estado === 'reservada' && !conPrecio) {
      botones.push(
        <button key="confirmar" type="button" className="boton-principal" disabled={!!trabajando} onClick={() => cambiar('confirmada')}>
          {girando('confirmada') || <Check className="h-4 w-4" aria-hidden="true" />}
          Confirmar
        </button>,
      )
    }
  }
  if (rol === 'organizador' && estado === 'pago_por_verificar') {
    botones.push(
      <button key="aprobar" type="button" className="boton-principal" disabled={!!trabajando} onClick={() => cambiar('confirmada')}>
        {girando('confirmada') || <Check className="h-4 w-4" aria-hidden="true" />}
        Aprobar pago
      </button>,
      <button key="rechazar" type="button" className="boton-secundario" disabled={!!trabajando} onClick={() => cambiar('reservada', {}, '¿Rechazar este pago? La inscripción vuelve a quedar reservada.')}>
        {girando('reservada') || <X className="h-4 w-4" aria-hidden="true" />}
        Rechazar pago
      </button>,
    )
  }
  if (estado !== 'cancelada' && !(rol === 'jugador' && pagoPendiente)) {
    botones.push(
      <button key="cancelar" type="button" className="boton-peligro" disabled={!!trabajando} onClick={cancelar}>
        {girando('cancelada')}
        Cancelar
      </button>,
    )
  }

  return (
    <div className="space-y-3">
      {rol === 'jugador' && estado === 'pago_por_verificar' && <p className="text-sm text-texto">{textos.transferencia.revisando}</p>}

      {transferencia && (
        <form onSubmit={enviarTransferencia} className="space-y-3 rounded-[12px] border border-linea bg-superficie p-5">
          <p className="text-sm text-tenue">Escribe los datos de la transferencia que hiciste al organizador.</p>
          <div className="grid gap-3 sm:grid-cols-2">
            <div>
              <label htmlFor={`banco-${id}`} className="etiqueta">Banco</label>
              <input
                id={`banco-${id}`}
                value={transferencia.banco}
                onChange={(e) => setTransferencia((t) => ({ ...t, banco: e.target.value }))}
                placeholder="Banco Pichincha"
                maxLength={60}
                className="campo"
              />
            </div>
            <div>
              <label htmlFor={`ref-${id}`} className="etiqueta">Número de referencia</label>
              <input
                id={`ref-${id}`}
                value={transferencia.referencia}
                onChange={(e) => setTransferencia((t) => ({ ...t, referencia: e.target.value }))}
                placeholder="000123456"
                maxLength={40}
                className="campo"
              />
            </div>
          </div>
          <div className="flex flex-wrap gap-2">
            <button type="submit" className="boton-principal" disabled={!!trabajando}>
              {girando('pago_por_verificar')}
              {trabajando === 'pago_por_verificar' ? textos.transferencia.enviando : 'Enviar transferencia'}
            </button>
            <button type="button" className="boton-secundario" onClick={() => { setTransferencia(null); setError(null) }}>
              Cerrar
            </button>
          </div>
        </form>
      )}

      {botones.length > 0 && <div className="flex flex-wrap gap-2">{botones}</div>}
      <MensajeError error={error} />
    </div>
  )
}
