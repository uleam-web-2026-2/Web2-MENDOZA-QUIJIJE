// Pago de prueba con tarjeta. POST /inscripciones/{id}/pago → 202 pendiente.
// El resultado llega por el WebSocket (pago_aprobado / pago_rechazado) o con
// GET /inscripciones/{id}/pago. Nunca se cobra dinero real.
import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { ArrowRight, CreditCard, LoaderCircle, ShieldCheck, Tag } from 'lucide-react'
import { api, despertarPagos } from '../api'
import { useCarga } from '../useCarga'
import { textos } from '../textos'
import { dinero, fechaHora } from '../formato'
import { CUPON, DESCUENTO, leerLlegada } from '../llegada'
import { Momentos, MensajeError } from '../componentes/Momentos'
import { EstadoPago, usePago } from '../componentes/EstadoPago'
import { Volver } from '../componentes/Piezas'

const DEMO = ['4242424242424242', '4000000000000002']
const soloDigitos = (t) => t.replace(/\D/g, '')
const enGrupos = (t) => soloDigitos(t).slice(0, 16).replace(/(\d{4})(?=\d)/g, '$1 ')

function Formulario({ inscripcion, evento }) {
  const t = textos.pago
  const { pago, poner, recargar } = usePago(inscripcion.id)
  const [tarjeta, setTarjeta] = useState('')
  const [vence, setVence] = useState('')
  const [cvv, setCvv] = useState('')
  const [cupon, setCupon] = useState(leerLlegada() ? CUPON : '')
  const [aplicado, setAplicado] = useState(leerLlegada() ? CUPON : '')
  const [avisoCupon, setAvisoCupon] = useState('')
  const [enviando, setEnviando] = useState(false)
  const [error, setError] = useState(null)
  // Pagos duerme en Render: se le despierta mientras se escribe la tarjeta.
  useEffect(() => despertarPagos(), [])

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
  if (pago === undefined) return <p className="text-sm text-tenue">{t.cargando}</p>
  if (!pago && inscripcion.estado !== 'reservada') return <p className="text-tenue">{t.vacio}</p>
  if (pago && (pago.estado !== 'rechazado' || inscripcion.estado !== 'reservada')) {
    return (
      <div className="space-y-4">
        <EstadoPago pago={pago} detalle onRevisar={recargar} />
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
      <div className="rounded-[12px] border border-linea bg-superficie px-5 py-4 text-sm leading-relaxed">
        <p className="flex items-center gap-2 font-semibold">
          <ShieldCheck className="h-4 w-4" aria-hidden="true" />
          {t.aviso}
        </p>
        <p className="mt-1 text-tenue">{t.tarjetas}</p>
        <button
          type="button"
          onClick={() => {
            setTarjeta(enGrupos(DEMO[0]))
            setVence('12/29')
            setCvv('123')
            setError(null)
          }}
          className="boton-secundario mt-3"
        >
          <CreditCard className="h-4 w-4" aria-hidden="true" />
          {t.usarDemo}
        </button>
        <p className="mt-2 text-xs text-tenue">{t.pasos}</p>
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
        <label htmlFor="cupon" className="etiqueta">Cupón <span className="font-normal text-tenue">(opcional)</span></label>
        <div className="mt-1 flex gap-2">
          <input id="cupon" value={cupon} onChange={(e) => setCupon(e.target.value.toUpperCase())} className="campo mt-0 flex-1 font-mono" placeholder={CUPON} />
          <button type="button" onClick={aplicar} className="boton-secundario">
            <Tag className="h-4 w-4" aria-hidden="true" />
            Aplicar
          </button>
        </div>
        {avisoCupon && <p className="mt-2 text-sm text-tenue">{avisoCupon}</p>}
      </div>
      <div className="border-y border-linea py-5">
        {conDescuento && (
          <p className="flex justify-between text-sm text-tenue">
            <span>Precio</span>
            <span className="line-through">{dinero(evento.precio)}</span>
          </p>
        )}
        {conDescuento && (
          <p className="flex justify-between text-sm text-texto">
            <span>Cupón {CUPON}</span>
            <span>−{DESCUENTO} %</span>
          </p>
        )}
        <p className="tabular mt-1 flex items-baseline justify-between">
          <span className="font-semibold">Total</span>
          <span className="text-[1.8rem] font-semibold tracking-[-0.04em]">{dinero(total)}</span>
        </p>
        <p className="mt-1 text-xs text-tenue">El descuento lo aplica el sistema de pagos, una vez por persona.</p>
      </div>
      <MensajeError error={error} />
      <button type="submit" disabled={enviando} className="boton-principal w-full">
        {enviando ? t.enviando : `Pagar ${dinero(total)}`}
        {enviando ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <ArrowRight className="h-4 w-4" aria-hidden="true" />}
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
    <div>
      <Volver a="/mis-inscripciones">Mis inscripciones</Volver>
      <div className="grid gap-12 lg:grid-cols-[1fr_minmax(0,480px)] lg:gap-24">
        <header>
          <span className="etiqueta-num">Pago con tarjeta</span>
          <h1 className="titular mt-6">
            {textos.pago.titulo}.<span className="remate">No se cobra dinero real.</span>
          </h1>
        </header>
        <div className="lg:pt-2">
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
            <div className="space-y-6">
              <p className="border-b border-linea pb-5">
                <strong className="block text-[1.15rem] font-semibold tracking-[-0.025em]">{evento.titulo}</strong>
                <span className="mt-1 block text-sm text-tenue">{fechaHora(evento.inicio)}</span>
              </p>
              <Formulario inscripcion={inscripcion} evento={evento} />
            </div>
          )}
        </Momentos>
        </div>
      </div>
    </div>
  )
}
