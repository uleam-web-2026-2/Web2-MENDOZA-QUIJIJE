// Organizador: reportes por GraphQL (POST /graphql). Las consultas están en
// src/reportes.graphql y se mandan con su operationName.
import { useState } from 'react'
import { Link } from 'react-router'
import { Bar, BarChart, CartesianGrid, LabelList, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import consultas from '../reportes.graphql?raw'
import { api } from '../api'
import { useCarga } from '../useCarga'
import { useAvisos } from '../avisos'
import { textos } from '../textos'
import { DEPORTES, ESTADOS, fechaCorta } from '../formato'
import { Momentos } from '../componentes/Momentos'
import { Encabezado, IconoDeporte } from '../componentes/Piezas'

// Los colores del gráfico salen de las variables del tema (ver .grafico en
// index.css), así sirven igual en claro y en oscuro.
const GLOBO = {
  contentStyle: { background: 'var(--page)', border: '1px solid var(--line)', borderRadius: 10, color: 'var(--text)', fontSize: 13 },
  labelStyle: { color: 'var(--muted-text)', marginBottom: 2 },
  itemStyle: { color: 'var(--text)' },
}

// Sección de reporte: etiqueta numerada a la izquierda, contenido a la derecha.
function Seccion({ id, numero, titulo, texto, extra, children }) {
  return (
    <section className="grid gap-6 border-t border-linea pt-10 lg:grid-cols-[.42fr_1.58fr] lg:gap-[clamp(28px,5vw,76px)]" aria-labelledby={id}>
      <span className="etiqueta-num pt-1">{numero}</span>
      <div>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h2 id={id} className="titulo-fila">
              {titulo}
            </h2>
            <p className="mt-2 text-[.95rem] text-tenue">{texto}</p>
          </div>
          {extra}
        </div>
        {children}
      </div>
    </section>
  )
}

function PorEstado({ datos }) {
  // Siempre los cuatro estados, en el orden del flujo, aunque alguno esté en 0.
  const filas = Object.keys(ESTADOS).map((e) => ({
    estado: ESTADOS[e],
    cantidad: datos.find((d) => d.estado === e)?.cantidad || 0,
  }))
  const total = filas.reduce((s, f) => s + f.cantidad, 0)
  return (
    <Seccion id="t-estado" numero="01 / Por estado" titulo="Inscripciones por estado" texto={`${total} ${total === 1 ? 'inscripción' : 'inscripciones'} en todos tus eventos.`}>
      <div className="grafico mt-8 h-60" role="img" aria-label={filas.map((f) => `${f.estado}: ${f.cantidad}`).join(', ')}>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={filas} layout="vertical" margin={{ top: 0, right: 40, bottom: 0, left: 8 }} barCategoryGap={10}>
            <CartesianGrid horizontal={false} strokeWidth={1} />
            <XAxis type="number" allowDecimals={false} tick={{ fontSize: 12 }} axisLine={false} tickLine={false} />
            <YAxis type="category" dataKey="estado" width={140} tick={{ fontSize: 13 }} axisLine={false} tickLine={false} />
            <Tooltip cursor={{ fill: 'var(--surface)' }} formatter={(v) => [v, 'Inscripciones']} {...GLOBO} />
            <Bar dataKey="cantidad" radius={[0, 4, 4, 0]} maxBarSize={26} isAnimationActive={false}>
              <LabelList dataKey="cantidad" position="right" fontSize={13} />
            </Bar>
          </BarChart>
        </ResponsiveContainer>
      </div>
      {/* La misma información como tabla, para lectores de pantalla y para imprimir. */}
      <table className="sr-only">
        <caption>Inscripciones por estado</caption>
        <thead>
          <tr>
            <th>Estado</th>
            <th>Cantidad</th>
          </tr>
        </thead>
        <tbody>
          {filas.map((f) => (
            <tr key={f.estado}>
              <td>{f.estado}</td>
              <td>{f.cantidad}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </Seccion>
  )
}

function MasPedidos({ eventos, limite, alCambiarLimite }) {
  return (
    <Seccion
      id="t-pedidos"
      numero="02 / Más pedidos"
      titulo="Eventos más pedidos"
      texto="Por inscritos, sin contar las cancelaciones."
      extra={
        <div>
          <label htmlFor="limite" className="etiqueta">Mostrar</label>
          <select id="limite" value={limite} onChange={(e) => alCambiarLimite(Number(e.target.value))} className="campo">
            {[5, 10, 20].map((n) => (
              <option key={n} value={n}>
                {n} eventos
              </option>
            ))}
          </select>
        </div>
      }
    >
      {eventos.length === 0 ? (
        <p className="mt-8 text-tenue">{textos.reportes.vacio}</p>
      ) : (
        <ol className="filas mt-8">
          {eventos.map((e, i) => {
            const pct = Math.round((e.ocupacion || 0) * 100)
            return (
              <li key={e.id} className="fila flex gap-4 py-5 md:gap-6">
                <span className="etiqueta-num w-9 shrink-0 pt-1 text-[.8rem]">{String(i + 1).padStart(2, '0')}</span>
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <Link to={`/eventos/${e.id}/inscritos`} className="flex items-center gap-2 text-[1.05rem] font-semibold tracking-[-0.02em] hover:underline hover:underline-offset-4">
                      <IconoDeporte deporte={e.deporte} className="h-4 w-4" />
                      {e.titulo}
                    </Link>
                    <span className="text-sm text-tenue">
                      {DEPORTES[e.deporte] || e.deporte} · {fechaCorta(e.inicio)}
                    </span>
                  </div>
                  <div
                    className="mt-3 h-2 overflow-hidden rounded-full bg-superficie shadow-[inset_0_0_0_1px_var(--line)]"
                    role="meter"
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={pct}
                    aria-label={`Ocupación de ${e.titulo}`}
                    title={`${e.inscritos} de ${e.cupos} cupos`}
                  >
                    <div className="h-full rounded-full bg-texto" style={{ width: `${Math.min(pct, 100)}%` }} />
                  </div>
                  <p className="tabular mt-2 text-sm text-tenue">
                    <strong className="font-semibold text-texto">{e.inscritos}</strong> de {e.cupos} cupos ({pct} %) · {e.confirmadas} confirmadas
                  </p>
                </div>
              </li>
            )
          })}
        </ol>
      )}
    </Seccion>
  )
}

export default function Reportes() {
  const [limite, setLimite] = useState(5)
  const carga = useCarga(async () => {
    const [a, b] = await Promise.all([
      api.reporte(consultas, 'InscripcionesPorEstado'),
      api.reporte(consultas, 'EventosMasPedidos', { limite }),
    ])
    return { porEstado: a.inscripcionesPorEstado || [], eventos: b.eventosMasPedidos || [] }
  }, [limite])

  useAvisos((a) => {
    if (a.tipo === 'inscripcion_nueva' || a.tipo === 'pago_aprobado') carga.refrescar()
  })

  return (
    <div>
      <Encabezado etiqueta="02 / Reportes" titulo="Reportes." remate="Cómo van tus eventos." texto="Los números salen de tus eventos en este momento y se actualizan cuando llega una inscripción o un pago." />
      <Momentos
        carga={carga}
        t={textos.reportes}
        filas={2}
        esVacio={(d) => d.porEstado.length === 0 && d.eventos.length === 0}
        vacio={
          <Link to="/mis-eventos" className="boton-principal">
            Mis eventos
          </Link>
        }
      >
        {(d) => (
          <div className="space-y-16">
            <PorEstado datos={d.porEstado} />
            <MasPedidos eventos={d.eventos} limite={limite} alCambiarLimite={setLimite} />
          </div>
        )}
      </Momentos>
    </div>
  )
}
