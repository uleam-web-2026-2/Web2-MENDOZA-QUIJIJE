// Detalle del evento. GET /eventos/{id} (con token de jugador trae
// mi_inscripcion) · POST /eventos/{id}/inscripciones
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { CalendarDays, LoaderCircle, MapPin, Users } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { DEPORTES, GENEROS, NIVELES, fechaHora, precio } from '../formato'
import { Momentos, MensajeError } from '../componentes/Momentos'
import { EtiquetaEstado, IconoDeporte, Volver } from '../componentes/Piezas'
import { Acciones } from '../componentes/Acciones'
import { EstadoPago, usePago } from '../componentes/EstadoPago'
import { BotonesPagoLocal, EstadoPagoLocal, usePagoLocal } from '../componentes/PagoLocal'


function MiInscripcion({ inscripcion, evento, alCambiar }) {
  const conPrecio = evento.precio > 0
  const { pago } = usePago(inscripcion.id, conPrecio)
  const pendiente = pago?.estado === 'pendiente'
  const { pagoLocal, recargarLocal } = usePagoLocal(inscripcion.id, conPrecio)
  const localEnCurso = pagoLocal?.estado === 'por_confirmar'
  const cambiado = () => {
    recargarLocal()
    alCambiar?.()
  }
  return (
    <div className="space-y-4 border-t border-linea pt-5">
      <p className="flex flex-wrap items-center gap-2 font-medium">
        Tu inscripción: <EtiquetaEstado estado={inscripcion.estado} />
      </p>
      {inscripcion.estado === 'reservada' && !pendiente && (
        <p className="text-sm text-tenue">{conPrecio ? textos.evento.siguientePaso : textos.evento.siguientePasoGratis}</p>
      )}
      <EstadoPago pago={pago} />
      {conPrecio && <EstadoPagoLocal pago={pagoLocal} inscripcionId={inscripcion.id} rol="jugador" alCambiar={cambiado} />}
      {inscripcion.estado === 'reservada' && conPrecio && !pendiente && pagoLocal !== undefined && !localEnCurso && <BotonesPagoLocal inscripcionId={inscripcion.id} alPagar={cambiado} />}
      <Acciones inscripcion={inscripcion} evento={evento} rol="jugador" alCambiar={cambiado} pagoPendiente={pendiente} pagoLocalEnCurso={localEnCurso} />
      <Link to={`/inscripciones/${inscripcion.id}`} className="inline-block text-sm enlace">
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
    <div>
      <Volver a="/">Todos los eventos</Volver>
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
            <article>
              <header className="grid gap-6 border-b border-linea pb-10 lg:grid-cols-[.42fr_1.58fr] lg:gap-[clamp(28px,5vw,76px)]">
                <span className="etiqueta-num flex items-center gap-3 pt-2">
                  <span className="icono-fila h-11 w-11">
                    <IconoDeporte deporte={e.deporte} className="h-5 w-5" />
                  </span>
                  {DEPORTES[e.deporte] || e.deporte} · {NIVELES[e.nivel] || e.nivel} · {GENEROS[e.genero] || 'Mixto'}
                </span>
                <h1 className="titular">
                  {e.titulo}
                  <span className="remate">{e.sede ? `${e.sede.nombre}, ${e.sede.ciudad}.` : fechaHora(e.inicio)}</span>
                </h1>
              </header>
              <div className="grid gap-10 pt-10 lg:grid-cols-[.42fr_1fr_.58fr] lg:gap-[clamp(28px,5vw,76px)]">
                <span className="etiqueta-num max-lg:hidden">Detalle</span>
                <dl className="filas m-0 [&>div]:border-b [&>div]:border-linea [&>div]:py-4">
                  <div className="flex gap-3">
                    <dt className="sr-only">Fecha y hora</dt>
                    <CalendarDays className="h-5 w-5 shrink-0 text-tenue" aria-hidden="true" />
                    <dd>{fechaHora(e.inicio)}</dd>
                  </div>
                  {e.sede && (
                    <div className="flex gap-3">
                      <dt className="sr-only">Sede</dt>
                      <MapPin className="h-5 w-5 shrink-0 text-tenue" aria-hidden="true" />
                      <dd>
                        {e.sede.nombre}, {e.sede.ciudad}
                        {e.sede.referencia && <span className="block text-sm text-tenue">{e.sede.referencia}</span>}
                      </dd>
                    </div>
                  )}
                  <div className="flex gap-3">
                    <dt className="sr-only">Cupos</dt>
                    <Users className="h-5 w-5 shrink-0 text-tenue" aria-hidden="true" />
                    <dd>{libres > 0 ? `${libres} de ${e.cupos} cupos libres` : textos.evento.sinCupos}</dd>
                  </div>
                </dl>
                <div className="space-y-5">
                  <p className="tabular m-0 text-[2.4rem] font-[610] leading-none tracking-[-0.05em]">{precio(e.precio)}</p>
                  {recien && e.mi_inscripcion?.estado === 'reservada' && <p className="rounded-[12px] border border-linea bg-superficie px-4 py-3 text-sm text-texto">{textos.evento.inscrito}</p>}
                  {e.mi_inscripcion ? (
                    <MiInscripcion inscripcion={e.mi_inscripcion} evento={e} alCambiar={() => carga.refrescar()} />
                  ) : empezado ? (
                    <p className="text-tenue">{textos.evento.empezado}</p>
                  ) : !sesion ? (
                    <Link to={`/entrar?volver=/eventos/${e.id}`} className="boton-principal w-full">
                      {textos.evento.entrarParaInscribirte}
                    </Link>
                  ) : sesion.rol === 'jugador' ? (
                    libres > 0 ? (
                      <button type="button" onClick={inscribirme} disabled={inscribiendo} className="boton-principal w-full">
                        {inscribiendo && <LoaderCircle className="h-5 w-5 animate-spin" aria-hidden="true" />}
                        {inscribiendo ? textos.evento.inscribiendo : 'Inscribirme'}
                      </button>
                    ) : (
                      <p className="text-texto">{textos.evento.sinCupos}</p>
                    )
                  ) : propio ? (
                    <Link to={`/eventos/${e.id}/inscritos`} className="boton-principal w-full">
                      Ver inscritos
                    </Link>
                  ) : (
                    <p className="text-sm text-tenue">Para inscribirte, entra con una cuenta de jugador.</p>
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
