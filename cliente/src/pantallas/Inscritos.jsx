// Organizador: los inscritos de su evento. GET /eventos/{id} ·
// GET /eventos/{id}/inscripciones · PATCH /inscripciones/{id}/estado
import { Link, useParams } from 'react-router'
import { ArrowLeft, RefreshCw } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { textos } from '../textos'
import { ESTADOS, dinero, fechaCorta, fechaHora, precio } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { EtiquetaEstado } from '../componentes/Piezas'
import { Acciones } from '../componentes/Acciones'

export default function Inscritos() {
  const { id } = useParams()
  const carga = useCarga(async () => {
    const [evento, inscritos] = await Promise.all([api.evento(id), api.inscritos(id)])
    return { evento, inscritos: inscritos || [] }
  }, [id])

  useAvisos((a) => {
    if (a.evento_id === Number(id) || carga.datos?.inscritos.some((i) => i.id === a.id)) carga.refrescar()
  })

  const resumen = (lista) => {
    const c = {}
    for (const i of lista) c[i.estado] = (c[i.estado] || 0) + 1
    return Object.keys(ESTADOS)
      .filter((e) => c[e])
      .map((e) => `${c[e]} ${ESTADOS[e].toLowerCase()}`)
      .join(' · ')
  }

  return (
    <div className="space-y-4">
      <Link to="/mis-eventos" className="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-slate-700 hover:text-noche">
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        Mis eventos
      </Link>
      <Momentos
        carga={carga}
        t={textos.inscritos}
        esVacio={(d) => d.inscritos.length === 0}
        vacio={
          <Link to={`/eventos/${id}`} className="boton-secundario">
            Ver el evento
          </Link>
        }
      >
        {({ evento, inscritos }) => (
          <>
            <header className="flex flex-wrap items-end justify-between gap-3">
              <div>
                <h1 className="text-2xl font-bold sm:text-3xl">{evento.titulo}</h1>
                <p className="mt-1 text-slate-600">
                  {fechaHora(evento.inicio)} · {precio(evento.precio)} · {evento.cupos_libres ?? evento.cupos} de {evento.cupos} cupos libres
                </p>
                <p className="mt-1 text-sm text-slate-700">{resumen(inscritos)}</p>
              </div>
              <button type="button" onClick={carga.recargar} className="boton-secundario">
                <RefreshCw className="h-4 w-4" aria-hidden="true" />
                Actualizar
              </button>
            </header>
            <ul className="space-y-3">
              {inscritos.map((i) => (
                <li key={i.id} className="tarjeta space-y-3">
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div>
                      <p className="text-lg font-semibold">{i.jugador?.nombre || `Jugador ${i.jugador_id}`}</p>
                      <p className="text-sm text-slate-600">Inscrito el {fechaCorta(i.creado)}</p>
                    </div>
                    <EtiquetaEstado estado={i.estado} />
                  </div>
                  {i.ultimo_pago && (
                    <p className="rounded-lg bg-slate-50 px-3 py-2 text-sm text-slate-800 ring-1 ring-slate-200">
                      Transferencia: <strong>{i.ultimo_pago.banco}</strong> · referencia <strong>{i.ultimo_pago.referencia}</strong>
                      {i.ultimo_pago.monto > 0 && <> · {dinero(i.ultimo_pago.monto)}</>}
                    </p>
                  )}
                  <Acciones inscripcion={i} evento={evento} rol="organizador" alCambiar={() => carga.refrescar()} />
                  <Link to={`/inscripciones/${i.id}`} className="inline-block text-sm font-semibold text-cancha-oscuro underline">
                    Ver detalle y pago con tarjeta
                  </Link>
                </li>
              ))}
            </ul>
          </>
        )}
      </Momentos>
    </div>
  )
}
