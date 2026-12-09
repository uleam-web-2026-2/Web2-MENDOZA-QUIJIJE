// Detalle de una inscripción, para el jugador dueño o el organizador del
// evento. GET /inscripciones/{id} · GET /eventos/{id} · GET /inscripciones/{id}/pago
import { Link, Navigate, useLocation, useParams } from 'react-router'
import { CalendarClock, CalendarDays, MapPin, Wallet } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { DEPORTES, ESTADOS, fechaCorta, fechaHora, precio } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { EtiquetaEstado, IconoDeporte, Volver } from '../componentes/Piezas'
import { Acciones } from '../componentes/Acciones'
import { EstadoPago, usePago } from '../componentes/EstadoPago'
import { BotonesPagoLocal, EstadoPagoLocal, usePagoLocal } from '../componentes/PagoLocal'

function Detalle({ inscripcion, evento, rol, alCambiar }) {
  const { pago, recargar } = usePago(inscripcion.id, evento.precio > 0)
  const { pagoLocal, recargarLocal } = usePagoLocal(inscripcion.id, evento.precio > 0)
  // Un pago local por confirmar ocupa la inscripción: no se ofrece otro medio.
  const localEnCurso = pagoLocal?.estado === 'por_confirmar'
  const ofrecerLocal = rol === 'jugador' && inscripcion.estado === 'reservada' && evento.precio > 0 && pago?.estado !== 'pendiente' && pagoLocal !== undefined && !localEnCurso
  const cambiado = () => {
    recargarLocal()
    alCambiar()
  }
  return (
    <article>
      <header className="grid gap-6 border-b border-linea pb-10 lg:grid-cols-[.42fr_1.58fr] lg:gap-[clamp(28px,5vw,76px)]">
        <span className="etiqueta-num flex items-center gap-3 pt-2">
          <span className="icono-fila h-11 w-11">
            <IconoDeporte deporte={evento.deporte} className="h-5 w-5" />
          </span>
          Inscripción n.º {inscripcion.id} · {DEPORTES[evento.deporte] || evento.deporte}
        </span>
        <h1 className="titular">
          <Link to={`/eventos/${evento.id}`} className="hover:underline hover:decoration-1 hover:underline-offset-8">
            {evento.titulo}
          </Link>
          <span className="remate">{ESTADOS[inscripcion.estado] || inscripcion.estado}.</span>
        </h1>
      </header>
      <div className="grid gap-10 pt-10 lg:grid-cols-[.42fr_1fr_.58fr] lg:gap-[clamp(28px,5vw,76px)]">
        <span className="etiqueta-num max-lg:hidden">Detalle</span>
        <dl className="filas m-0 [&>div]:flex [&>div]:gap-3 [&>div]:border-b [&>div]:border-linea [&>div]:py-4">
          <div>
            <dt className="sr-only">Fecha y hora</dt>
            <CalendarDays className="h-5 w-5 shrink-0 text-tenue" aria-hidden="true" />
            <dd>{fechaHora(evento.inicio)}</dd>
          </div>
          {evento.sede && (
            <div>
              <dt className="sr-only">Sede</dt>
              <MapPin className="h-5 w-5 shrink-0 text-tenue" aria-hidden="true" />
              <dd>
                {evento.sede.nombre}, {evento.sede.ciudad}
              </dd>
            </div>
          )}
          <div>
            <dt className="sr-only">Precio</dt>
            <Wallet className="h-5 w-5 shrink-0 text-tenue" aria-hidden="true" />
            <dd>{precio(evento.precio)}</dd>
          </div>
          <div>
            <dt className="sr-only">Fecha de inscripción</dt>
            <CalendarClock className="h-5 w-5 shrink-0 text-tenue" aria-hidden="true" />
            <dd>Inscrito el {fechaCorta(inscripcion.creado)}</dd>
          </div>
        </dl>
        <div className="space-y-5">
          <EtiquetaEstado estado={inscripcion.estado} />
          {evento.precio > 0 && <EstadoPago pago={pago} detalle onRevisar={recargar} />}
          {evento.precio > 0 && <EstadoPagoLocal pago={pagoLocal} inscripcionId={inscripcion.id} rol={rol} alCambiar={cambiado} />}
          {ofrecerLocal && <BotonesPagoLocal inscripcionId={inscripcion.id} alPagar={cambiado} />}
          <Acciones inscripcion={inscripcion} evento={evento} rol={rol} alCambiar={cambiado} pagoPendiente={pago?.estado === 'pendiente'} pagoLocalEnCurso={localEnCurso} />
        </div>
      </div>
    </article>
  )
}

export default function Inscripcion() {
  const { id } = useParams()
  const sesion = useSesion()
  const { pathname } = useLocation()
  const carga = useCarga(async () => {
    const inscripcion = await api.inscripcion(id)
    const evento = await api.evento(inscripcion.evento_id)
    return { inscripcion, evento }
  }, [id])

  useAvisos((a) => {
    if (a.id === Number(id)) carga.refrescar()
  })

  if (!sesion) return <Navigate to={`/entrar?volver=${encodeURIComponent(pathname)}`} replace />

  const volver = sesion.rol === 'organizador' ? { a: carga.datos ? `/eventos/${carga.datos.evento.id}/inscritos` : '/mis-eventos', texto: 'Inscritos del evento' } : { a: '/mis-inscripciones', texto: 'Mis inscripciones' }

  return (
    <div>
      <Volver a={volver.a}>{volver.texto}</Volver>
      <Momentos
        carga={carga}
        t={textos.inscripcion}
        filas={2}
        vacio={
          <Link to={volver.a} className="boton-principal">
            {volver.texto}
          </Link>
        }
      >
        {({ inscripcion, evento }) => <Detalle inscripcion={inscripcion} evento={evento} rol={sesion.rol} alCambiar={() => carga.refrescar()} />}
      </Momentos>
    </div>
  )
}
