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
import { IconoDeporte, Titulo } from '../componentes/Piezas'

const VERDE = '#16a34a'
const TINTA = '#334155'

function PorEstado({ datos }) {
  // Siempre los cuatro estados, en el orden del flujo, aunque alguno esté en 0.
  const filas = Object.keys(ESTADOS).map((e) => ({
    estado: ESTADOS[e],
    cantidad: datos.find((d) => d.estado === e)?.cantidad || 0,
  }))
  const total = filas.reduce((s, f) => s + f.cantidad, 0)
  return (
    <section className="tarjeta" aria-labelledby="t-estado">
      <h2 id="t-estado" className="text-lg font-semibold">Inscripciones por estado</h2>
      <p className="text-sm text-slate-600">
        {total} {total === 1 ? 'inscripción' : 'inscripciones'} en todos tus eventos
      </p>
      <div className="mt-4 h-56" role="img" aria-label={filas.map((f) => `${f.estado}: ${f.cantidad}`).join(', ')}>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={filas} layout="vertical" margin={{ top: 0, right: 40, bottom: 0, left: 8 }} barCategoryGap={10}>
            <CartesianGrid horizontal={false} stroke="#e2e8f0" />
            <XAxis type="number" allowDecimals={false} tick={{ fill: TINTA, fontSize: 12 }} axisLine={false} tickLine={false} />
            <YAxis type="category" dataKey="estado" width={130} tick={{ fill: TINTA, fontSize: 13 }} axisLine={false} tickLine={false} />
            <Tooltip cursor={{ fill: '#f1f5f9' }} formatter={(v) => [v, 'Inscripciones']} />
            <Bar dataKey="cantidad" fill={VERDE} radius={[0, 4, 4, 0]} maxBarSize={28} isAnimationActive={false}>
              <LabelList dataKey="cantidad" position="right" fill={TINTA} fontSize={13} />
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
    </section>
  )
}

function MasPedidos({ eventos, limite, alCambiarLimite }) {
  return (
    <section className="tarjeta" aria-labelledby="t-pedidos">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 id="t-pedidos" className="text-lg font-semibold">Eventos más pedidos</h2>
          <p className="text-sm text-slate-600">Por inscritos (sin contar las cancelaciones).</p>
        </div>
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
      </div>
      {eventos.length === 0 ? (
        <p className="mt-4 text-slate-700">{textos.reportes.vacio}</p>
      ) : (
        <ol className="mt-4 space-y-4">
          {eventos.map((e, i) => {
            const pct = Math.round((e.ocupacion || 0) * 100)
            return (
              <li key={e.id} className="flex gap-3">
                <span className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-slate-100 text-sm font-bold">{i + 1}</span>
                <div className="flex-1">
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <Link to={`/eventos/${e.id}/inscritos`} className="flex items-center gap-2 font-semibold hover:underline">
                      <IconoDeporte deporte={e.deporte} className="h-4 w-4" />
                      {e.titulo}
                    </Link>
                    <span className="text-sm text-slate-600">
                      {DEPORTES[e.deporte] || e.deporte} · {fechaCorta(e.inicio)}
                    </span>
                  </div>
                  <div
                    className="mt-2 h-2.5 overflow-hidden rounded-full bg-slate-100"
                    role="meter"
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={pct}
                    aria-label={`Ocupación de ${e.titulo}`}
                    title={`${e.inscritos} de ${e.cupos} cupos`}
                  >
                    <div className="h-full rounded-full bg-cancha" style={{ width: `${Math.min(pct, 100)}%` }} />
                  </div>
                  <p className="mt-1 text-sm text-slate-700">
                    <strong>{e.inscritos}</strong> de {e.cupos} cupos ({pct} %) · {e.confirmadas} confirmadas
                  </p>
                </div>
              </li>
            )
          })}
        </ol>
      )}
    </section>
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
      <Titulo sub="Cómo van las inscripciones de tus eventos.">Reportes</Titulo>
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
          <div className="grid gap-4 lg:grid-cols-2">
            <PorEstado datos={d.porEstado} />
            <MasPedidos eventos={d.eventos} limite={limite} alCambiarLimite={setLimite} />
          </div>
        )}
      </Momentos>
    </div>
  )
}
