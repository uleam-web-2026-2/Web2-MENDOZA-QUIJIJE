// Inicio: los eventos con filtros y la búsqueda con IA.
// GET /eventos?deporte=&nivel=&ciudad=  ·  POST /eventos/interpretar
import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router'
import { ArrowRight, LayoutGrid, LoaderCircle, Sparkles, X } from 'lucide-react'
import { api, ErrorApi } from '../api'
import { useCarga } from '../useCarga'
import { useSesion } from '../sesion'
import { textos } from '../textos'
import { DEPORTES, GENEROS, NIVELES, diaDe, diaLargo, hoy } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { IconoDeporte, TarjetaEvento } from '../componentes/Piezas'

const SIN_FILTROS = { deporte: '', nivel: '', genero: '', ciudad: '', dia: '' }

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
    <section aria-labelledby="titulo-ia" className="mt-8 rounded-[20px] border border-white/15 bg-white/10 p-4 backdrop-blur-md sm:p-5">
      <div>
        <h2 id="titulo-ia" className="m-0 mb-3 flex items-center gap-2 text-[.8rem] font-bold text-lima">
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
              <button type="submit" className="boton-principal boton-lima" disabled={estado.fase === 'cargando'}>
                Buscar
                {estado.fase === 'cargando' ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <ArrowRight className="h-4 w-4" aria-hidden="true" />}
              </button>
            </form>
          ) : (
            <p className="m-0 text-[1.02rem] leading-relaxed text-white/85">
              Escribe «{t.ejemplo}» y llenamos los filtros por ti.{' '}
              <Link to="/entrar?volver=/" className="font-bold text-lima underline underline-offset-4">
                {t.sinSesion}
              </Link>
            </p>
          )}
          <div aria-live="polite" className="mt-3 min-h-5 text-sm text-white/80">
            {estado.fase === 'cargando' && <p>{t.cargando}</p>}
            {estado.fase === 'aviso' && <p className="text-white">{estado.mensaje}</p>}
            {estado.fase === 'listo' && (
              <p>
                {t.entendimos}{' '}
                <strong className="font-semibold text-white">
                  {[
                    DEPORTES[estado.sugerencia.deporte],
                    NIVELES[estado.sugerencia.nivel],
                    GENEROS[estado.sugerencia.genero],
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

  const carga = useCarga(() => api.eventos({ deporte: filtros.deporte, nivel: filtros.nivel, genero: filtros.genero, ciudad }), [filtros.deporte, filtros.nivel, filtros.genero, ciudad])

  // Las ciudades que aparecen, para sugerirlas en el filtro.
  useEffect(() => {
    if (carga.fase !== 'listo') return
    setCiudades((antes) => [...new Set([...antes, ...(carga.datos || []).map((e) => e.sede?.ciudad).filter(Boolean)])].sort())
  }, [carga.fase, carga.datos])

  // GET /eventos no filtra por día: ese filtro se aplica aquí, en hora de Ecuador,
  // y la lista va del más próximo al más lejano.
  const visibles = useMemo(
    () =>
      (carga.datos || [])
        .filter((e) => !filtros.dia || diaDe(e.inicio) === filtros.dia)
        .sort((a, b) => new Date(a.inicio) - new Date(b.inicio)),
    [carga.datos, filtros.dia],
  )

  const hayFiltros = Object.values(filtros).some(Boolean)
  const cambiar = (campo) => (e) => setFiltros((f) => ({ ...f, [campo]: e.target.value }))

  const alEntender = (s) => {
    setFiltros({ deporte: s.deporte || '', nivel: s.nivel || '', genero: s.genero || '', ciudad: s.ciudad || '', dia: s.fecha || '' })
  }

  return (
    <div>
      <section className="cancha -mx-5 -mt-12 px-5 pb-8 pt-10 md:mx-0 md:-mt-6 md:rounded-[28px] md:px-12 md:pb-12 md:pt-14">
        <div className="grid gap-10 lg:grid-cols-[1.35fr_.65fr] lg:items-end">
          <div>
            <span className="inline-flex items-center gap-2 rounded-full bg-white/12 px-3 py-1.5 text-[.75rem] font-bold">
              <span className="h-2 w-2 rounded-full bg-lima" aria-hidden="true" />
              Eventos en Manabí
            </span>
            <h1 className="titular-portada mt-5 text-white">
              Encuentra tu próximo partido.
              <span className="block text-lima">Inscríbete en un minuto.</span>
            </h1>
            <p className="m-0 mt-5 max-w-[560px] text-[1.05rem] leading-[1.6] text-white/80">
              Fútbol, pádel, tenis, básquet y natación en Manabí. Elige un evento, reserva tu cupo y paga en línea.
            </p>
          </div>
          <ul className="m-0 hidden list-none grid-cols-3 gap-3 p-0 lg:grid lg:grid-cols-1">
            {[
              [carga.fase === 'listo' ? String(visibles.length) : '—', visibles.length === 1 ? 'evento abierto' : 'eventos abiertos'],
              ['5', 'deportes'],
              ['1 min', 'para inscribirte'],
            ].map(([n, t]) => (
              <li key={t} className="flex items-baseline gap-3 rounded-2xl border border-white/15 bg-white/8 px-5 py-4">
                <strong className="tabular text-[1.9rem] font-[720] tracking-[-0.04em] text-lima">{n}</strong>
                <span className="text-sm text-white/80">{t}</span>
              </li>
            ))}
          </ul>
        </div>
        <BuscadorIA alEntender={alEntender} />
      </section>

      <section aria-label="Filtros" className="mt-8">
        <div role="group" aria-label="Deporte" className="-mx-5 flex gap-2 overflow-x-auto px-5 pb-2 [scrollbar-width:none] md:mx-0 md:flex-wrap md:px-0">
          <button type="button" aria-pressed={!filtros.deporte} onClick={() => setFiltros((f) => ({ ...f, deporte: '' }))} className="ficha">
            <span className="ficha-icono">
              <LayoutGrid className="h-4 w-4" aria-hidden="true" />
            </span>
            Todos
          </button>
          {Object.entries(DEPORTES).map(([v, n]) => (
            <button
              key={v}
              type="button"
              aria-pressed={filtros.deporte === v}
              onClick={() => setFiltros((f) => ({ ...f, deporte: f.deporte === v ? '' : v }))}
              className={`ficha deporte-${v}`}
            >
              <span className="ficha-icono">
                <IconoDeporte deporte={v} className="h-4 w-4" />
              </span>
              {n}
            </button>
          ))}
        </div>

        <div className="mt-4 grid grid-cols-2 gap-3 rounded-[20px] border border-linea bg-superficie p-4 sm:grid-cols-[1fr_1fr_1fr_1fr_auto] sm:items-end sm:gap-4">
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
            <label htmlFor="f-genero" className="etiqueta">Categoría</label>
            <select id="f-genero" value={filtros.genero} onChange={cambiar('genero')} className="campo">
              <option value="">Todas</option>
              {Object.entries(GENEROS).map(([v, n]) => (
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
        </div>
      </section>

      <div className="mt-10">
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
              <h2 className="mb-5 flex items-center gap-3 text-[1.5rem] font-[650] tracking-[-0.035em]">
                Próximos eventos
                <span className="tabular rounded-full bg-marca-suave px-3 py-1 text-[.8rem] font-bold text-marca-tinta">
                  {lista.length} {lista.length === 1 ? 'evento' : 'eventos'}
                </span>
              </h2>
              <ul className="m-0 grid list-none gap-5 p-0 sm:grid-cols-2 lg:grid-cols-3">
                {lista.map((e) => (
                  <TarjetaEvento key={e.id} evento={e} a={`/eventos/${e.id}`} />
                ))}
              </ul>
            </>
          )}
        </Momentos>
      </div>
    </div>
  )
}
