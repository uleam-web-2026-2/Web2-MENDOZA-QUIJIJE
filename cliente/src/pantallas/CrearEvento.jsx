// Organizador: publicar un evento. GET /sedes (selector) · POST /eventos
import { useState } from 'react'
import { useNavigate } from 'react-router'
import { ArrowRight, LoaderCircle } from 'lucide-react'
import { api, mensajeDe } from '../api'
import { useCarga } from '../useCarga'
import { useMostrarAviso } from '../avisos'
import { textos } from '../textos'
import { DEPORTES, GENEROS, NIVELES } from '../formato'
import { Momentos, MensajeError } from '../componentes/Momentos'
import { Encabezado, Volver } from '../componentes/Piezas'

// La hora que se escribe es la de Ecuador (UTC−5, sin horario de verano).
const aInicio = (local) => `${local}:00-05:00`
// El mínimo del selector de fecha: ahora en Ecuador, como AAAA-MM-DDTHH:MM.
const ahoraEcuador = () => new Date(Date.now() - 5 * 3600 * 1000).toISOString().slice(0, 16)

export default function CrearEvento() {
  const t = textos.crearEvento
  const navegar = useNavigate()
  const mostrar = useMostrarAviso()
  const sedes = useCarga(() => api.sedes(), [])
  const [d, setD] = useState({ titulo: '', deporte: 'futbol', nivel: 'casual', genero: 'mixto', inicio: '', cupos: '10', precio: '0', sede_id: '' })
  const [errores, setErrores] = useState({})
  const [enviando, setEnviando] = useState(false)
  const [error, setError] = useState(null)

  const cambiar = (campo) => (e) => setD((x) => ({ ...x, [campo]: e.target.value }))

  // Validación en vivo: se revisa cada vez que cambia un dato.
  const revisar = (x) => {
    const m = {}
    if (!x.titulo.trim()) m.titulo = t.titulo
    if (!x.inicio || new Date(aInicio(x.inicio)) <= new Date()) m.inicio = t.fecha
    if (!(Number(x.cupos) >= 1) || !Number.isInteger(Number(x.cupos))) m.cupos = t.cupos
    if (x.precio === '' || Number(x.precio) < 0 || Number.isNaN(Number(x.precio))) m.precio = t.precio
    if (!x.sede_id) m.sede_id = t.sede
    return m
  }
  const [tocado, setTocado] = useState({})
  const vivos = revisar(d)
  const mostrarError = (campo) => (tocado[campo] || errores[campo]) && vivos[campo]

  const enviar = async (e) => {
    e.preventDefault()
    setErrores(vivos)
    setTocado({ titulo: true, inicio: true, cupos: true, precio: true, sede_id: true })
    if (Object.keys(vivos).length) return
    setEnviando(true)
    setError(null)
    try {
      const nuevo = await api.crearEvento({
        titulo: d.titulo.trim(),
        deporte: d.deporte,
        nivel: d.nivel,
        genero: d.genero,
        inicio: aInicio(d.inicio),
        cupos: Number(d.cupos),
        precio: Math.round(Number(d.precio) * 100) / 100,
        sede_id: Number(d.sede_id),
      })
      mostrar({ texto: t.creado, bien: true })
      navegar(`/eventos/${nuevo.id}`)
    } catch (err) {
      setError(mensajeDe(err, textos.general.errorDesconocido))
      setEnviando(false)
    }
  }

  const campo = (nombre, etiqueta, entrada) => (
    <div>
      <label htmlFor={nombre} className="etiqueta">{etiqueta}</label>
      {entrada}
      {mostrarError(nombre) && (
        <p id={`${nombre}-error`} className="mt-1 text-sm text-texto">
          {vivos[nombre]}
        </p>
      )}
    </div>
  )
  const tocar = (nombre) => () => setTocado((x) => ({ ...x, [nombre]: true }))

  return (
    <div>
      <Volver a="/mis-eventos">Mis eventos</Volver>
      <Encabezado etiqueta="Nuevo evento" titulo="Crea un evento." remate="Empieza a recibir inscripciones." texto="La fecha y la hora van en hora de Ecuador. Si el evento es gratis, deja el precio en 0." />
      <Momentos carga={sedes} t={t} filas={2} esVacio={(l) => !l || l.length === 0}>
        {(lista) => (
          <form onSubmit={enviar} className="mx-auto max-w-2xl space-y-6 border-t border-linea pt-10" noValidate>
            {campo(
              'titulo',
              'Título',
              <input id="titulo" maxLength={120} value={d.titulo} onChange={cambiar('titulo')} onBlur={tocar('titulo')} placeholder="Fútbol de los sábados" className="campo" />,
            )}
            <div className="grid gap-4 sm:grid-cols-3">
              {campo(
                'deporte',
                'Deporte',
                <select id="deporte" value={d.deporte} onChange={cambiar('deporte')} className="campo">
                  {Object.entries(DEPORTES).map(([v, n]) => (
                    <option key={v} value={v}>{n}</option>
                  ))}
                </select>,
              )}
              {campo(
                'nivel',
                'Nivel',
                <select id="nivel" value={d.nivel} onChange={cambiar('nivel')} className="campo">
                  {Object.entries(NIVELES).map(([v, n]) => (
                    <option key={v} value={v}>{n}</option>
                  ))}
                </select>,
              )}
              {campo(
                'genero',
                'Categoría',
                <select id="genero" value={d.genero} onChange={cambiar('genero')} className="campo">
                  {Object.entries(GENEROS).map(([v, n]) => (
                    <option key={v} value={v}>{n}</option>
                  ))}
                </select>,
              )}
            </div>
            {campo(
              'inicio',
              'Fecha y hora (hora de Ecuador)',
              <input id="inicio" type="datetime-local" min={ahoraEcuador()} value={d.inicio} onChange={cambiar('inicio')} onBlur={tocar('inicio')} className="campo" />,
            )}
            {campo(
              'sede_id',
              'Sede',
              <select id="sede_id" value={d.sede_id} onChange={cambiar('sede_id')} onBlur={tocar('sede_id')} className="campo">
                <option value="">Elige una sede</option>
                {lista.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.nombre} · {s.ciudad}
                  </option>
                ))}
              </select>,
            )}
            <div className="grid gap-4 sm:grid-cols-2">
              {campo(
                'cupos',
                'Cupos',
                <input id="cupos" type="number" min="1" step="1" inputMode="numeric" value={d.cupos} onChange={cambiar('cupos')} onBlur={tocar('cupos')} className="campo" />,
              )}
              {campo(
                'precio',
                'Precio en dólares (0 si es gratis)',
                <input id="precio" type="number" min="0" step="0.25" inputMode="decimal" value={d.precio} onChange={cambiar('precio')} onBlur={tocar('precio')} className="campo" />,
              )}
            </div>
            <MensajeError error={error} />
            <button type="submit" disabled={enviando} className="boton-principal w-full">
              {enviando ? t.enviando : 'Publicar evento'}
              {enviando ? <LoaderCircle className="h-4 w-4 animate-spin" aria-hidden="true" /> : <ArrowRight className="h-4 w-4" aria-hidden="true" />}
            </button>
          </form>
        )}
      </Momentos>
    </div>
  )
}
