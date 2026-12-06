// Inicio: los eventos con filtros y la búsqueda con IA.
// GET /eventos?deporte=&nivel=&ciudad=  ·  POST /eventos/interpretar
import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router'
import { LoaderCircle, Search, Sparkles, X } from 'lucide-react'
import { api, ErrorApi } from '../api'
import { useCarga } from '../useCarga'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { DEPORTES, NIVELES, diaDe, diaLargo, hoy } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { TarjetaEvento } from '../componentes/Piezas'

const SIN_FILTROS = { deporte: '', nivel: '', ciudad: '', dia: '' }

function BuscadorIA({ alEntender }) {
  const sesion = useSesion()
  const [texto, setTexto] = useState('')
  const [estado, setEstado] = useState({ fase: 'quieto' })
  const t = textos.ia

  const enviar = async (e) => {
    e.preventDefault()
    if (!texto.trim()) {
      setEstado({ fase: 'aviso', mensaje: t.vacia })
      return
    }
    setEstado({ fase: 'cargando' })
    try {
      const s = await api.interpretar(texto.trim())
      alEntender(s)
      setEstado({ fase: 'listo', sugerencia: s })
    } catch (err) {
      const n = err instanceof ErrorApi ? err.estado : 0
      const mensaje =
        n === 422 ? t.noEntendio : n === 429 ? t.limite : n === 503 ? t.caida : n === 0 ? textos.general.sinConexion : t.error
      setEstado({ fase: 'aviso', mensaje })
    }
  }

  return (
    <section aria-labelledby="titulo-ia" className="rounded-2xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
      <h2 id="titulo-ia" className="flex items-center gap-2 text-lg font-semibold">
        <Sparkles className="h-5 w-5 text-naranja" aria-hidden="true" />
        {t.titulo}
      </h2>
      {sesion ? (
        <form onSubmit={enviar} className="mt-3 flex flex-col gap-2 sm:flex-row">
          <label htmlFor="frase" className="sr-only">
            Qué quieres jugar, cuándo y dónde
          </label>
          <input
            id="frase"
            value={texto}
            onChange={(e) => setTexto(e.target.value)}
            maxLength={300}
            placeholder={`Por ejemplo: ${t.ejemplo}`}
            className="campo mt-0 flex-1"
          />
          <button type="submit" className="boton-principal" disabled={estado.fase === 'cargando'}>
            {estado.fase === 'cargando' ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <Search className="h-4 w-4" aria-hidden="true" />}
            Buscar
          </button>
        </form>
      ) : (
        <p className="mt-2 text-slate-700">
          <Link to="/entrar?volver=/" className="font-semibold text-cancha-oscuro underline">
            {t.sinSesion}
          </Link>{' '}
          Escribe, por ejemplo, «{t.ejemplo}» y llenamos los filtros por ti.
        </p>
      )}
      <div aria-live="polite" className="mt-2 text-sm">
        {estado.fase === 'cargando' && <p className="text-slate-600">{t.cargando}</p>}
        {estado.fase === 'aviso' && <p className="text-amber-800">{estado.mensaje}</p>}
        {estado.fase === 'listo' && (
          <p className="text-slate-700">
            {t.entendimos}{' '}
            <strong>
              {[
                DEPORTES[estado.sugerencia.deporte],
                NIVELES[estado.sugerencia.nivel],
                estado.sugerencia.ciudad,
                estado.sugerencia.fecha && diaLargo(estado.sugerencia.fecha),
              ]
                .filter(Boolean)
                .join(' · ') || '—'}
            </strong>
            . Puedes cambiar los filtros abajo.
          </p>
        )}
      </div>
    </section>
  )
}

export default function Eventos() {
  const [filtros, setFiltros] = useState(SIN_FILTROS)
  const [ciudad, setCiudad] = useState('') // la que se consulta, con una pausa al escribir
  const [ciudades, setCiudades] = useState([])

  useEffect(() => {
    const t = setTimeout(() => setCiudad(filtros.ciudad.trim()), 400)
    return () => clearTimeout(t)
  }, [filtros.ciudad])

  const carga = useCarga(() => api.eventos({ deporte: filtros.deporte, nivel: filtros.nivel, ciudad }), [filtros.deporte, filtros.nivel, ciudad])

  // Las ciudades que aparecen, para sugerirlas en el filtro.
  useEffect(() => {
    if (carga.fase !== 'listo') return
    setCiudades((antes) => [...new Set([...antes, ...(carga.datos || []).map((e) => e.sede?.ciudad).filter(Boolean)])].sort())
  }, [carga.fase, carga.datos])

  // GET /eventos no filtra por día: ese filtro se aplica aquí, en hora de Ecuador.
  const visibles = useMemo(
    () => (carga.datos || []).filter((e) => !filtros.dia || diaDe(e.inicio) === filtros.dia),
    [carga.datos, filtros.dia],
  )

  const hayFiltros = Object.values(filtros).some(Boolean)
  const cambiar = (campo) => (e) => setFiltros((f) => ({ ...f, [campo]: e.target.value }))

  const alEntender = (s) => {
    setFiltros({
      deporte: s.deporte || '',
      nivel: s.nivel || '',
      ciudad: s.ciudad || '',
      dia: s.fecha || '',
    })
  }

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-3xl font-bold sm:text-4xl">Encuentra tu próximo partido en Manabí</h1>
        <p className="mt-2 text-slate-600">Fútbol, pádel, tenis, básquet y natación. Elige, inscríbete y juega.</p>
      </header>

      <BuscadorIA alEntender={alEntender} />

      <section aria-label="Filtros" className="grid grid-cols-2 gap-3 sm:grid-cols-5 sm:items-end">
        <div>
          <label htmlFor="f-deporte" className="etiqueta">Deporte</label>
          <select id="f-deporte" value={filtros.deporte} onChange={cambiar('deporte')} className="campo">
            <option value="">Todos</option>
            {Object.entries(DEPORTES).map(([v, n]) => (
              <option key={v} value={v}>{n}</option>
            ))}
          </select>
        </div>
        <div>
          <label htmlFor="f-nivel" className="etiqueta">Nivel</label>
          <select id="f-nivel" value={filtros.nivel} onChange={cambiar('nivel')} className="campo">
            <option value="">Todos</option>
            {Object.entries(NIVELES).map(([v, n]) => (
              <option key={v} value={v}>{n}</option>
            ))}
          </select>
        </div>
        <div>
          <label htmlFor="f-ciudad" className="etiqueta">Ciudad</label>
          <input id="f-ciudad" list="ciudades" value={filtros.ciudad} onChange={cambiar('ciudad')} placeholder="Manta" className="campo" />
          <datalist id="ciudades">
            {ciudades.map((c) => (
              <option key={c} value={c} />
            ))}
          </datalist>
        </div>
        <div>
          <label htmlFor="f-dia" className="etiqueta">Día</label>
          <input id="f-dia" type="date" min={hoy()} value={filtros.dia} onChange={cambiar('dia')} className="campo" />
        </div>
        <button type="button" onClick={() => setFiltros(SIN_FILTROS)} disabled={!hayFiltros} className="boton-secundario col-span-2 sm:col-span-1">
          <X className="h-4 w-4" aria-hidden="true" />
          Quitar filtros
        </button>
      </section>

      <Momentos
        carga={{ ...carga, datos: visibles }}
        t={{ ...textos.eventos, vacio: hayFiltros ? textos.eventos.vacioConFiltros : textos.eventos.vacio }}
        esVacio={(l) => l.length === 0}
        vacio={
          hayFiltros && (
            <button type="button" onClick={() => setFiltros(SIN_FILTROS)} className="boton-secundario">
              Quitar filtros
            </button>
          )
        }
      >
        {(lista) => (
          <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {lista.map((e) => (
              <li key={e.id}>
                <TarjetaEvento evento={e}>
                  <Link to={`/eventos/${e.id}`} className="boton-principal w-full">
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
