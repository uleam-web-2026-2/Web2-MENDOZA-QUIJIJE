// Detalle del evento. GET /eventos/{id} (con token de jugador trae
// mi_inscripcion) · POST /eventos/{id}/inscripciones
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { ArrowLeft, CalendarDays, LoaderCircle, MapPin, Users } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { DEPORTES, NIVELES, fechaHora, precio } from '../formato'
import { Momentos, MensajeError } from '../componentes/Momentos'
import { EtiquetaEstado, IconoDeporte } from '../componentes/Piezas'
import { Acciones } from '../componentes/Acciones'
import { EstadoPago, usePago } from '../componentes/EstadoPago'

const FRANJAS = {
  futbol: 'from-green-600 to-emerald-500',
  padel: 'from-sky-600 to-cyan-500',
  tenis: 'from-lime-600 to-green-500',
  basquet: 'from-orange-600 to-amber-500',
  natacion: 'from-blue-600 to-sky-500',
}

function MiInscripcion({ inscripcion, evento, alCambiar }) {
  const conPrecio = evento.precio > 0
  const { pago } = usePago(inscripcion.id, conPrecio)
  const pendiente = pago?.estado === 'pendiente'
  return (
    <div className="space-y-3 rounded-xl bg-slate-50 p-4 ring-1 ring-slate-200">
      <p className="flex flex-wrap items-center gap-2 font-medium">
        Tu inscripción: <EtiquetaEstado estado={inscripcion.estado} />
      </p>
      {inscripcion.estado === 'reservada' && !pendiente && (
        <p className="text-sm text-slate-700">{conPrecio ? textos.evento.siguientePaso : textos.evento.siguientePasoGratis}</p>
      )}
      <EstadoPago pago={pago} />
      <Acciones inscripcion={inscripcion} evento={evento} rol="jugador" alCambiar={alCambiar} pagoPendiente={pendiente} />
      <Link to={`/inscripciones/${inscripcion.id}`} className="inline-block text-sm font-semibold text-cancha-oscuro underline">
        Ver mi inscripción
      </Link>
    </div>
  )
}

export default function Evento() {
  const { id } = useParams()
  const sesion = useSesion()
  const carga = useCarga(() => api.evento(id), [id, sesion?.token])
  const [inscribiendo, setInscribiendo] = useState(false)
  const [error, setError] = useState(null)
  const [recien, setRecien] = useState(false)

  useAvisos((a) => {
    if (carga.datos?.mi_inscripcion?.id === a.id || a.evento_id === Number(id)) carga.refrescar()
  })

  const inscribirme = async () => {
    setInscribiendo(true)
    setError(null)
    try {
      await api.inscribirme(id)
      setRecien(true)
      carga.refrescar()
    } catch (e) {
      setError(e)
    } finally {
      setInscribiendo(false)
    }
  }

  return (
    <div className="space-y-4">
      <Link to="/" className="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-slate-700 hover:text-noche">
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        Todos los eventos
      </Link>
      <Momentos
        carga={carga}
        t={textos.evento}
        filas={2}
        vacio={
          <Link to="/" className="boton-principal">
            Ver los eventos
          </Link>
        }
      >
        {(e) => {
          const libres = e.cupos_libres ?? e.cupos
          const empezado = new Date(e.inicio) <= new Date()
          const propio = sesion?.rol === 'organizador' && sesion.id === e.organizador_id
          return (
            <article className="overflow-hidden rounded-2xl bg-white shadow-sm ring-1 ring-slate-200">
              <div className={`flex items-center gap-3 bg-gradient-to-r p-6 text-white ${FRANJAS[e.deporte] || FRANJAS.futbol}`}>
                <IconoDeporte deporte={e.deporte} className="h-10 w-10" />
                <div>
                  <p className="text-sm opacity-90">
                    {DEPORTES[e.deporte] || e.deporte} · {NIVELES[e.nivel] || e.nivel}
                  </p>
                  <h1 className="text-2xl font-bold sm:text-3xl">{e.titulo}</h1>
                </div>
              </div>
              <div className="grid gap-6 p-6 sm:grid-cols-2">
                <dl className="space-y-3">
                  <div className="flex gap-3">
                    <dt className="sr-only">Fecha y hora</dt>
                    <CalendarDays className="h-5 w-5 shrink-0 text-slate-500" aria-hidden="true" />
                    <dd>{fechaHora(e.inicio)}</dd>
                  </div>
                  {e.sede && (
                    <div className="flex gap-3">
                      <dt className="sr-only">Sede</dt>
                      <MapPin className="h-5 w-5 shrink-0 text-slate-500" aria-hidden="true" />
                      <dd>
                        {e.sede.nombre}, {e.sede.ciudad}
                        {e.sede.referencia && <span className="block text-sm text-slate-600">{e.sede.referencia}</span>}
                      </dd>
                    </div>
                  )}
                  <div className="flex gap-3">
                    <dt className="sr-only">Cupos</dt>
                    <Users className="h-5 w-5 shrink-0 text-slate-500" aria-hidden="true" />
                    <dd>{libres > 0 ? `${libres} de ${e.cupos} cupos libres` : textos.evento.sinCupos}</dd>
                  </div>
                </dl>
                <div className="space-y-4">
                  <p className="text-3xl font-bold">{precio(e.precio)}</p>
                  {recien && e.mi_inscripcion?.estado === 'reservada' && <p className="rounded-lg bg-green-50 px-3 py-2 text-sm text-green-900">{textos.evento.inscrito}</p>}
                  {e.mi_inscripcion ? (
                    <MiInscripcion inscripcion={e.mi_inscripcion} evento={e} alCambiar={() => carga.refrescar()} />
                  ) : empezado ? (
                    <p className="text-slate-700">{textos.evento.empezado}</p>
                  ) : !sesion ? (
                    <Link to={`/entrar?volver=/eventos/${e.id}`} className="boton-principal w-full">
                      {textos.evento.entrarParaInscribirte}
                    </Link>
                  ) : sesion.rol === 'jugador' ? (
                    libres > 0 ? (
                      <button type="button" onClick={inscribirme} disabled={inscribiendo} className="boton-principal w-full text-lg">
                        {inscribiendo && <LoaderCircle className="h-5 w-5 animate-spin" aria-hidden="true" />}
                        {inscribiendo ? textos.evento.inscribiendo : 'Inscribirme'}
                      </button>
                    ) : (
                      <p className="text-red-700">{textos.evento.sinCupos}</p>
                    )
                  ) : propio ? (
                    <Link to={`/eventos/${e.id}/inscritos`} className="boton-principal w-full">
                      Ver inscritos
                    </Link>
                  ) : (
                    <p className="text-sm text-slate-600">Para inscribirte, entra con una cuenta de jugador.</p>
                  )}
                  <MensajeError error={error} />
                </div>
              </div>
            </article>
          )
        }}
      </Momentos>
    </div>
  )
}
