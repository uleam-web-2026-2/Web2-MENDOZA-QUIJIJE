// Pago de prueba con tarjeta. POST /inscripciones/{id}/pago → 202 pendiente.
// El resultado llega por el WebSocket (pago_aprobado / pago_rechazado) o con
// GET /inscripciones/{id}/pago. Nunca se cobra dinero real.
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { ArrowLeft, CreditCard, LoaderCircle, ShieldCheck, Tag } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { textos } from '../textos'
import { dinero, fechaHora } from '../formato'
import { CUPON, DESCUENTO, leerLlegada } from '../llegada'
import { Momentos, MensajeError } from '../componentes/Momentos'
import { EstadoPago, usePago } from '../componentes/EstadoPago'

const DEMO = ['4242424242424242', '4000000000000002']
const soloDigitos = (t) => t.replace(/\D/g, '')
const enGrupos = (t) => soloDigitos(t).slice(0, 16).replace(/(\d{4})(?=\d)/g, '$1 ')

function Formulario({ inscripcion, evento }) {
  const t = textos.pago
  const { pago, poner } = usePago(inscripcion.id)
  const [tarjeta, setTarjeta] = useState('')
  const [vence, setVence] = useState('')
  const [cvv, setCvv] = useState('')
  const [cupon, setCupon] = useState(leerLlegada() ? CUPON : '')
  const [aplicado, setAplicado] = useState(leerLlegada() ? CUPON : '')
  const [avisoCupon, setAvisoCupon] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [error, setError] = useState(null)

  const conDescuento = aplicado === CUPON
  const total = conDescuento ? Math.round(evento.precio * (100 - DESCUENTO)) / 100 : evento.precio

  const aplicar = () => {
    const c = cupon.trim().toUpperCase()
    if (!c) {
      setAplicado('')
      setAvisoCupon('')
    } else if (c === CUPON) {
      setAplicado(c)
      setAvisoCupon(t.cuponBien)
    } else {
      setAplicado('')
      setAvisoCupon(t.cuponMal)
    }
  }

  const pagar = async (e) => {
    e.preventDefault()
    if (!DEMO.includes(soloDigitos(tarjeta))) {
      setError(t.tarjetaMal)
      return
    }
    setEnviando(true)
    setError(null)
    try {
      const solicitud = await api.pagar(inscripcion.id, enGrupos(tarjeta), aplicado || undefined)
      poner(solicitud)
    } catch (err) {
      setError(err)
    } finally {
      setEnviando(false)
    }
  }

  // Ya hay un pago en curso o aprobado: se muestra su estado en vez del formulario.
  if (pago === undefined) return <p className="text-sm text-slate-600">{t.cargando}</p>
  if (!pago && inscripcion.estado !== 'reservada') return <p className="text-slate-700">{t.vacio}</p>
  if (pago && (pago.estado !== 'rechazado' || inscripcion.estado !== 'reservada')) {
    return (
      <div className="space-y-4">
        <EstadoPago pago={pago} detalle />
        <div className="flex flex-wrap gap-2">
          <Link to="/mis-inscripciones" className="boton-principal">
            Mis inscripciones
          </Link>
          <Link to={`/inscripciones/${inscripcion.id}`} className="boton-secundario">
            Ver la inscripción
          </Link>
        </div>
      </div>
    )
  }

  return (
    <form onSubmit={pagar} className="space-y-5" noValidate>
      {pago?.estado === 'rechazado' && <EstadoPago pago={pago} />}
      <div className="rounded-lg bg-blue-50 px-4 py-3 text-sm text-blue-900">
        <p className="flex items-center gap-2 font-semibold">
          <ShieldCheck className="h-4 w-4" aria-hidden="true" />
          {t.aviso}
        </p>
        <p className="mt-1">{t.tarjetas}</p>
      </div>
      <div>
        <label htmlFor="tarjeta" className="etiqueta">Número de tarjeta</label>
        <input
          id="tarjeta"
          inputMode="numeric"
          autoComplete="off"
          value={tarjeta}
          onChange={(e) => setTarjeta(enGrupos(e.target.value))}
          placeholder="4242 4242 4242 4242"
          className="campo font-mono tracking-wider"
        />
      </div>
      <div className="grid grid-cols-2 gap-3">
        <div>
          <label htmlFor="vence" className="etiqueta">Vencimiento</label>
          <input id="vence" inputMode="numeric" autoComplete="off" value={vence} onChange={(e) => setVence(e.target.value.slice(0, 5))} placeholder="12/29" className="campo" />
        </div>
        <div>
          <label htmlFor="cvv" className="etiqueta">CVV</label>
          <input id="cvv" inputMode="numeric" autoComplete="off" value={cvv} onChange={(e) => setCvv(soloDigitos(e.target.value).slice(0, 4))} placeholder="123" className="campo" />
        </div>
      </div>
      <div>
        <label htmlFor="cupon" className="etiqueta">Cupón <span className="font-normal text-slate-500">(opcional)</span></label>
        <div className="mt-1 flex gap-2">
          <input id="cupon" value={cupon} onChange={(e) => setCupon(e.target.value.toUpperCase())} className="campo mt-0 flex-1 font-mono" placeholder={CUPON} />
          <button type="button" onClick={aplicar} className="boton-secundario">
            <Tag className="h-4 w-4" aria-hidden="true" />
            Aplicar
          </button>
        </div>
        {avisoCupon && <p className={`mt-1 text-sm ${conDescuento ? 'text-green-800' : 'text-red-700'}`}>{avisoCupon}</p>}
      </div>
      <div className="rounded-lg bg-slate-50 p-4 ring-1 ring-slate-200">
        {conDescuento && (
          <p className="flex justify-between text-sm text-slate-600">
            <span>Precio</span>
            <span className="line-through">{dinero(evento.precio)}</span>
          </p>
        )}
        {conDescuento && (
          <p className="flex justify-between text-sm text-green-800">
            <span>Cupón {CUPON}</span>
            <span>−{DESCUENTO} %</span>
          </p>
        )}
        <p className="mt-1 flex justify-between text-lg font-bold">
          <span>Total</span>
          <span>{dinero(total)}</span>
        </p>
        <p className="mt-1 text-xs text-slate-600">El descuento lo aplica el sistema de pagos, una vez por persona.</p>
      </div>
      <MensajeError error={error} />
      <button type="submit" disabled={enviando} className="boton-naranja w-full text-lg">
        {enviando ? <LoaderCircle className="h-5 w-5 animate-spin" aria-hidden="true" /> : <CreditCard className="h-5 w-5" aria-hidden="true" />}
        {enviando ? t.enviando : `Pagar ${dinero(total)}`}
      </button>
    </form>
  )
}

export default function Pago() {
  const { id } = useParams()
  const carga = useCarga(async () => {
    const inscripcion = await api.inscripcion(id)
    const evento = await api.evento(inscripcion.evento_id)
    return { inscripcion, evento }
  }, [id])

  return (
    <div className="mx-auto max-w-lg space-y-4">
      <Link to="/mis-inscripciones" className="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-slate-700 hover:text-noche">
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        Mis inscripciones
      </Link>
      <div className="tarjeta p-6">
        <h1 className="text-2xl font-bold">{textos.pago.titulo}</h1>
        <Momentos
          carga={carga}
          t={textos.pago}
          filas={2}
          esVacio={(d) => !(d.evento.precio > 0) || (d.inscripcion.estado !== 'reservada' && d.inscripcion.estado !== 'confirmada')}
          vacio={
            <Link to="/mis-inscripciones" className="boton-principal">
              Mis inscripciones
            </Link>
          }
        >
          {({ inscripcion, evento }) => (
            <div className="mt-4 space-y-5">
              <p className="text-slate-700">
                <strong>{evento.titulo}</strong>
                <span className="block text-sm">{fechaHora(evento.inicio)}</span>
              </p>
              <Formulario inscripcion={inscripcion} evento={evento} />
            </div>
          )}
        </Momentos>
      </div>
    </div>
  )
}
