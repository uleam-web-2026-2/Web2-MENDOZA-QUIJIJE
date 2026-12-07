// Inicio: los eventos con filtros y la búsqueda con IA.
// GET /eventos?deporte=&nivel=&ciudad=  ·  POST /eventos/interpretar
import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router'
import { ArrowRight, LoaderCircle, Sparkles, X } from 'lucide-react'
import { api, ErrorApi } from '../api'
import { useCarga } from '../useCarga'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { DEPORTES, NIVELES, diaDe, diaLargo, hoy } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { Encabezado, FilaEvento } from '../componentes/Piezas'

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
    <section aria-labelledby="titulo-ia" className="border-y border-linea bg-superficie px-5 py-7 sm:px-8">
      <div className="grid gap-5 lg:grid-cols-[.42fr_1.58fr] lg:gap-[clamp(28px,5vw,76px)]">
        <h2 id="titulo-ia" className="m-0 flex items-start gap-2 text-[.75rem] font-semibold text-tenue">
          <Sparkles className="h-4 w-4" aria-hidden="true" />
          {t.titulo}
        </h2>
        <div>
          {sesion ? (
            <form onSubmit={enviar} className="flex flex-col gap-3 sm:flex-row">
              <label htmlFor="frase" className="sr-only">
                Qué quieres jugar, cuándo y dónde
              </label>
              <input
                id="frase"
                value={texto}
                onChange={(e) => setTexto(e.target.value)}
                maxLength={300}
                placeholder={t.ejemplo}
                className="campo mt-0 min-h-[50px] flex-1 text-[1.05rem]"
              />
              <button type="submit" className="boton-principal" disabled={estado.fase === 'cargando'}>
                Buscar
                {estado.fase === 'cargando' ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <ArrowRight className="h-4 w-4" aria-hidden="true" />}
              </button>
            </form>
          ) : (
            <p className="m-0 text-[1.05rem] leading-relaxed">
              Escribe «{t.ejemplo}» y llenamos los filtros por ti.{' '}
              <Link to="/entrar?volver=/" className="enlace">
                {t.sinSesion}
              </Link>
            </p>
          )}
          <div aria-live="polite" className="mt-3 min-h-5 text-sm">
            {estado.fase === 'cargando' && <p className="text-tenue">{t.cargando}</p>}
            {estado.fase === 'aviso' && <p>{estado.mensaje}</p>}
            {estado.fase === 'listo' && (
              <p className="text-tenue">
                {t.entendimos}{' '}
                <strong className="font-semibold text-texto">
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
        </div>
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
    setFiltros({ deporte: s.deporte || '', nivel: s.nivel || '', ciudad: s.ciudad || '', dia: s.fecha || '' })
  }

  return (
    <div>
      <Encabezado
        portada
        etiqueta="01 / Eventos en Manabí"
        titulo="Encuentra tu próximo partido."
        remate="Inscríbete en un minuto."
        texto="Fútbol, pádel, tenis, básquet y natación en Manabí. Elige un evento, reserva tu cupo y paga en línea."
      />

      <BuscadorIA alEntender={alEntender} />

      <section aria-label="Filtros" className="mt-10 grid grid-cols-2 gap-4 sm:grid-cols-[1fr_1fr_1fr_1fr_auto] sm:items-end">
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
          <input id="f-ciudad" list="ciudades" value={filtros.ciudad} onChange={cambiar('ciudad')} placeholder="Todas" className="campo" />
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

      <div className="mt-12">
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
            <>
              <p className="etiqueta-num mb-4">
                {lista.length} {lista.length === 1 ? 'evento' : 'eventos'}
              </p>
              <ul className="filas m-0 list-none p-0">
                {lista.map((e, i) => (
                  <FilaEvento key={e.id} evento={e} numero={i + 1} a={`/eventos/${e.id}`} />
                ))}
              </ul>
            </>
          )}
        </Momentos>
      </div>
    </div>
  )
}
