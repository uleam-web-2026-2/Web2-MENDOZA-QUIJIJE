// Organizador: sus eventos. GET /eventos (los suyos: organizador_id = su id)
import { Link } from 'react-router'
import { ArrowRight } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { Momentos } from '../componentes/Momentos'
import { BotonCompartir, Encabezado, TarjetaEvento } from '../componentes/Piezas'

export default function MisEventos() {
  const sesion = useSesion()
  const carga = useCarga(async () => (await api.eventos()).filter((e) => e.organizador_id === sesion.id), [sesion.id])

  useAvisos((a) => {
    if (a.tipo === 'inscripcion_nueva' || a.tipo === 'pago_aprobado') carga.refrescar()
  })

  return (
    <div>
      <Encabezado etiqueta="01 / Organizador" titulo="Mis eventos." remate="Lo que publicaste." texto="Cada tarjeta muestra los cupos confirmados. Entra a un evento para ver quién se inscribió y aprobar los pagos.">
        <Link to="/eventos/nuevo" className="boton-principal">
          Crear evento
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </Encabezado>
      <Momentos
        carga={carga}
        t={textos.misEventos}
        esVacio={(l) => l.length === 0}
        vacio={
          <Link to="/eventos/nuevo" className="boton-principal">
            Crear evento
          </Link>
        }
      >
        {(lista) => (
          <ul className="m-0 grid list-none gap-5 p-0 sm:grid-cols-2 lg:grid-cols-3">
            {lista.map((e) => {
              // cupos_libres descuenta solo las confirmadas: una reserva no ocupa cupo.
              const confirmados = e.cupos - (e.cupos_libres ?? e.cupos)
              return (
                <TarjetaEvento key={e.id} evento={e} a={`/eventos/${e.id}/inscritos`}>
                  <p className="tabular w-full text-[.9rem] text-tenue">
                    <strong className="font-semibold text-texto">{confirmados}</strong>{' '}
                    {confirmados === 1 ? 'cupo confirmado' : 'cupos confirmados'}
                  </p>
                  <Link to={`/eventos/${e.id}/inscritos`} className="boton-principal boton-chico">
                    Ver inscritos
                    <ArrowRight className="h-4 w-4 max-sm:hidden" aria-hidden="true" />
                  </Link>
                  <Link to={`/eventos/${e.id}`} className="boton-secundario boton-chico">
                    Ver evento
                  </Link>
                  <BotonCompartir evento={e} className="ml-auto" />
                </TarjetaEvento>
              )
            })}
          </ul>
        )}
      </Momentos>
    </div>
  )
}
