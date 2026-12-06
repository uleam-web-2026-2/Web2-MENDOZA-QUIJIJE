// Detalle de una inscripción, para el jugador dueño o el organizador del
// evento. GET /inscripciones/{id} · GET /eventos/{id} · GET /inscripciones/{id}/pago
import { Link, Navigate, useLocation, useParams } from 'react-router'
import { ArrowLeft, CalendarDays, MapPin } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { fechaCorta, fechaHora, precio } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { EtiquetaEstado, IconoDeporte } from '../componentes/Piezas'
import { Acciones } from '../componentes/Acciones'
import { EstadoPago, usePago } from '../componentes/EstadoPago'

function Detalle({ inscripcion, evento, rol, alCambiar }) {
  const { pago } = usePago(inscripcion.id, evento.precio > 0)
  return (
    <article className="tarjeta space-y-5 p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="text-sm text-slate-600">Inscripción n.º {inscripcion.id}</p>
          <h1 className="mt-1 flex items-center gap-2 text-2xl font-bold">
            <IconoDeporte deporte={evento.deporte} className="h-6 w-6" />
            <Link to={`/eventos/${evento.id}`} className="hover:underline">
              {evento.titulo}
            </Link>
          </h1>
        </div>
        <EtiquetaEstado estado={inscripcion.estado} />
      </div>
      <dl className="grid gap-3 text-sm sm:grid-cols-2">
        <div className="flex gap-2">
          <CalendarDays className="h-4 w-4 shrink-0 text-slate-500" aria-hidden="true" />
          <div>
            <dt className="font-medium">Cuándo</dt>
            <dd>{fechaHora(evento.inicio)}</dd>
          </div>
        </div>
        {evento.sede && (
          <div className="flex gap-2">
            <MapPin className="h-4 w-4 shrink-0 text-slate-500" aria-hidden="true" />
            <div>
              <dt className="font-medium">Dónde</dt>
              <dd>
                {evento.sede.nombre}, {evento.sede.ciudad}
              </dd>
            </div>
          </div>
        )}
        <div>
          <dt className="font-medium">Precio</dt>
          <dd>{precio(evento.precio)}</dd>
        </div>
        <div>
          <dt className="font-medium">Inscrito el</dt>
          <dd>{fechaCorta(inscripcion.creado)}</dd>
        </div>
      </dl>
      {evento.precio > 0 && <EstadoPago pago={pago} detalle />}
      <Acciones inscripcion={inscripcion} evento={evento} rol={rol} alCambiar={alCambiar} pagoPendiente={pago?.estado === 'pendiente'} />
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
    <div className="space-y-4">
      <Link to={volver.a} className="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-slate-700 hover:text-noche">
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        {volver.texto}
      </Link>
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
