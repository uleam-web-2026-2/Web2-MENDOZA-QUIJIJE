// Organizador: los inscritos de su evento. GET /eventos/{id} ·
// GET /eventos/{id}/inscripciones · PATCH /inscripciones/{id}/estado
import { Link, useParams } from 'react-router'
import { RefreshCw } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { textos } from '../textos'
import { ESTADOS, dinero, fechaCorta, fechaHora, precio } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { Encabezado, EtiquetaEstado, Volver } from '../componentes/Piezas'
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
    <div>
      <Volver a="/mis-eventos">Mis eventos</Volver>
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
            <Encabezado
              etiqueta="Inscritos"
              titulo={evento.titulo}
              remate={`${inscritos.length} ${inscritos.length === 1 ? 'inscrito' : 'inscritos'}.`}
              texto={`${fechaHora(evento.inicio)} · ${precio(evento.precio)} · ${evento.cupos_libres ?? evento.cupos} de ${evento.cupos} cupos libres`}
            >
              <p className="text-sm text-tenue">{resumen(inscritos)}</p>
              <button type="button" onClick={carga.recargar} className="boton-secundario boton-chico">
                <RefreshCw className="h-4 w-4" aria-hidden="true" />
                Actualizar
              </button>
            </Encabezado>
            <ul className="filas">
              {inscritos.map((i, n) => (
                <li key={i.id} className="fila">
                  <div className="grid grid-cols-[36px_1fr] gap-x-4 gap-y-4 py-7 md:grid-cols-[48px_minmax(0,1fr)_auto] md:gap-x-6">
                    <span className="etiqueta-num pt-1 text-[.8rem]">{String(n + 1).padStart(2, '0')}</span>
                    <div className="min-w-0 space-y-4">
                      <div>
                        {/* En el celular el estado va junto al nombre; en pantalla ancha, a la derecha. */}
                        <div className="flex items-start justify-between gap-3">
                          <p className="titulo-fila">{i.jugador?.nombre || `Jugador ${i.jugador_id}`}</p>
                          <span className="md:hidden">
                            <EtiquetaEstado estado={i.estado} />
                          </span>
                        </div>
                        <p className="mt-2 text-[.95rem] text-tenue">Inscrito el {fechaCorta(i.creado)}</p>
                      </div>
                      {i.ultimo_pago && (
                        <p className="rounded-[12px] border border-linea bg-superficie px-4 py-3 text-sm leading-relaxed">
                          Transferencia: <strong className="font-semibold">{i.ultimo_pago.banco}</strong> · referencia{' '}
                          <strong className="font-semibold">{i.ultimo_pago.referencia}</strong>
                          {i.ultimo_pago.monto > 0 && <> · {dinero(i.ultimo_pago.monto)}</>}
                        </p>
                      )}
                      <Acciones inscripcion={i} evento={evento} rol="organizador" alCambiar={() => carga.refrescar()} />
                      <Link to={`/inscripciones/${i.id}`} className="enlace inline-block text-sm">
                        Ver detalle del pago
                      </Link>
                    </div>
                    <div className="max-md:hidden">
                      <EtiquetaEstado estado={i.estado} />
                    </div>
                  </div>
                </li>
              ))}
            </ul>
          </>
        )}
      </Momentos>
    </div>
  )
}
