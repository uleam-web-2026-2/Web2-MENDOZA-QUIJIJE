// Jugador: sus inscripciones. GET /inscripciones (y el pago con tarjeta de
// las que esperan pago: GET /inscripciones/{id}/pago)
import { Link } from 'react-router'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { textos } from '../textos'
import { DEPORTES, fechaHora, precio } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { Encabezado, EtiquetaEstado, IconoDeporte } from '../componentes/Piezas'
import { Acciones } from '../componentes/Acciones'
import { EstadoPago, usePago } from '../componentes/EstadoPago'
import { BotonesPagoLocal, EstadoPagoLocal, usePagoLocal } from '../componentes/PagoLocal'

function Fila({ inscripcion, numero, alCambiar }) {
  const ev = inscripcion.evento || {}
  const esperaPago = inscripcion.estado === 'reservada' && ev.precio > 0
  const { pago } = usePago(inscripcion.id, esperaPago)
  const { pagoLocal, recargarLocal } = usePagoLocal(inscripcion.id, esperaPago)
  const localEnCurso = pagoLocal?.estado === 'por_confirmar'
  const cambiado = () => {
    recargarLocal()
    alCambiar?.()
  }
  return (
    <li className="fila">
      <div className="grid grid-cols-[36px_1fr] gap-x-4 gap-y-4 py-7 md:grid-cols-[48px_64px_minmax(0,1fr)_auto] md:gap-x-6">
        <span className="etiqueta-num pt-1 text-[.8rem]">{String(numero).padStart(2, '0')}</span>
        <span className="icono-fila max-md:hidden">
          <IconoDeporte deporte={ev.deporte} />
        </span>
        <div className="min-w-0 space-y-4">
          <div>
            <small className="mb-2 block text-[.78rem] text-tenue">{DEPORTES[ev.deporte] || ev.deporte}</small>
            <h2 className="titulo-fila">
              <Link to={`/eventos/${ev.id}`} className="hover:underline hover:underline-offset-4">
                {ev.titulo}
              </Link>
            </h2>
            <p className="mt-2 text-[.95rem] text-tenue">
              {ev.inicio && fechaHora(ev.inicio)} · {precio(ev.precio)}
            </p>
          </div>
          {esperaPago && <EstadoPago pago={pago} />}
          {esperaPago && <EstadoPagoLocal pago={pagoLocal} inscripcionId={inscripcion.id} rol="jugador" alCambiar={cambiado} />}
          {esperaPago && pago?.estado !== 'pendiente' && pagoLocal !== undefined && !localEnCurso && <BotonesPagoLocal inscripcionId={inscripcion.id} alPagar={cambiado} />}
          <Acciones inscripcion={inscripcion} evento={ev} rol="jugador" alCambiar={cambiado} pagoPendiente={pago?.estado === 'pendiente'} pagoLocalEnCurso={localEnCurso} />
          <Link to={`/inscripciones/${inscripcion.id}`} className="enlace inline-block text-sm">
            Ver detalle
          </Link>
        </div>
        <div className="col-start-2 md:col-start-auto">
          <EtiquetaEstado estado={inscripcion.estado} />
        </div>
      </div>
    </li>
  )
}

export default function MisInscripciones() {
  const carga = useCarga(() => api.misInscripciones(), [])

  useAvisos((a) => {
    if (a.tipo === 'estado_cambiado' || a.tipo?.startsWith('pago_')) carga.refrescar()
  })

  return (
    <div>
      <Encabezado etiqueta="01 / Jugador" titulo="Mis inscripciones." remate="Tu cupo y lo que falta." texto="Una reserva se asegura cuando pagas con tarjeta, o cuando el organizador confirma tu pago con DeUna, en efectivo o por transferencia." />
      <Momentos
        carga={carga}
        t={textos.misInscripciones}
        esVacio={(l) => !l || l.length === 0}
        vacio={
          <Link to="/" className="boton-principal">
            Explorar eventos
          </Link>
        }
      >
        {(lista) => (
          <ul className="filas">
            {lista.map((i, n) => (
              <Fila key={i.id} inscripcion={i} numero={n + 1} alCambiar={() => carga.refrescar()} />
            ))}
          </ul>
        )}
      </Momentos>
    </div>
  )
}
