// Jugador: sus inscripciones. GET /inscripciones (y el pago con tarjeta de
// las que esperan pago: GET /inscripciones/{id}/pago)
import { Link } from 'react-router'
import { CalendarDays } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { textos } from '../textos'
import { fechaHora, precio } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { EtiquetaEstado, IconoDeporte, Titulo } from '../componentes/Piezas'
import { Acciones } from '../componentes/Acciones'
import { EstadoPago, usePago } from '../componentes/EstadoPago'

function Fila({ inscripcion, alCambiar }) {
  const ev = inscripcion.evento || {}
  const esperaPago = inscripcion.estado === 'reservada' && ev.precio > 0
  const { pago } = usePago(inscripcion.id, esperaPago)
  return (
    <article className="tarjeta space-y-3">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <h2 className="flex items-center gap-2 text-lg font-semibold">
            <IconoDeporte deporte={ev.deporte} />
            <Link to={`/eventos/${ev.id}`} className="hover:underline">
              {ev.titulo}
            </Link>
          </h2>
          <p className="mt-1 flex items-center gap-2 text-sm text-slate-700">
            <CalendarDays className="h-4 w-4" aria-hidden="true" />
            {ev.inicio && fechaHora(ev.inicio)} · {precio(ev.precio)}
          </p>
        </div>
        <EtiquetaEstado estado={inscripcion.estado} />
      </div>
      {esperaPago && <EstadoPago pago={pago} />}
      <Acciones inscripcion={inscripcion} evento={ev} rol="jugador" alCambiar={alCambiar} pagoPendiente={pago?.estado === 'pendiente'} />
      <Link to={`/inscripciones/${inscripcion.id}`} className="inline-block text-sm font-semibold text-cancha-oscuro underline">
        Ver detalle
      </Link>
    </article>
  )
}

export default function MisInscripciones() {
  const carga = useCarga(() => api.misInscripciones(), [])

  useAvisos((a) => {
    if (a.tipo === 'estado_cambiado' || a.tipo?.startsWith('pago_')) carga.refrescar()
  })

  return (
    <div>
      <Titulo sub="Tus cupos, su estado y lo que falta para asegurarlos.">Mis inscripciones</Titulo>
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
          <div className="space-y-4">
            {lista.map((i) => (
              <Fila key={i.id} inscripcion={i} alCambiar={() => carga.refrescar()} />
            ))}
          </div>
        )}
      </Momentos>
    </div>
  )
}
