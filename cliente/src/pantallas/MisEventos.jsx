// Organizador: sus eventos. GET /eventos (los suyos: organizador_id = su id)
import { Link } from 'react-router'
import { Plus } from 'lucide-react'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { Momentos } from '../componentes/Momentos'
import { TarjetaEvento, Titulo } from '../componentes/Piezas'

export default function MisEventos() {
  const sesion = useSesion()
  const carga = useCarga(async () => (await api.eventos()).filter((e) => e.organizador_id === sesion.id), [sesion.id])

  useAvisos((a) => {
    if (a.tipo === 'inscripcion_nueva' || a.tipo === 'pago_aprobado') carga.refrescar()
  })

  return (
    <div>
      <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
        <Titulo sub="Lo que publicaste y cuánta gente se inscribió.">Mis eventos</Titulo>
        <Link to="/eventos/nuevo" className="boton-principal mb-6">
          <Plus className="h-4 w-4" aria-hidden="true" />
          Crear evento
        </Link>
      </div>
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
          <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {lista.map((e) => (
              <li key={e.id}>
                <TarjetaEvento evento={e}>
                  <p className="w-full text-sm text-slate-700">
                    {/* cupos_libres descuenta solo las confirmadas: una reserva no ocupa cupo. */}
                    <strong>{e.cupos - (e.cupos_libres ?? e.cupos)}</strong>{' '}
                    {e.cupos - (e.cupos_libres ?? e.cupos) === 1 ? 'cupo confirmado' : 'cupos confirmados'}
                  </p>
                  <Link to={`/eventos/${e.id}/inscritos`} className="boton-principal flex-1">
                    Ver inscritos
                  </Link>
                  <Link to={`/eventos/${e.id}`} className="boton-secundario">
                    Ver evento
                  </Link>
                </TarjetaEvento>
              </li>
            ))}
          </ul>
        )}
      </Momentos>
    </div>
  )
}
