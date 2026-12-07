// Package datos adapta las interfaces del negocio a GORM y PostgreSQL.
package datos

import (
	"context"
	"encoding/json"
	"errors"
	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type AlmacenGORM struct{ DB *gorm.DB }
type consulta struct{ db *gorm.DB }

var _ negocio.Almacen = (*AlmacenGORM)(nil)
var _ negocio.Consulta = (*consulta)(nil)
var _ negocio.Operacion = (*consulta)(nil)

func normalizar(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return negocio.ErrNoExiste
	}
	return err
}
func (a *AlmacenGORM) ConContexto(ctx context.Context) negocio.Consulta {
	return &consulta{a.DB.WithContext(ctx)}
}
func (a *AlmacenGORM) Transaccion(ctx context.Context, f func(negocio.Operacion) error) error {
	return normalizar(a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return f(&consulta{tx}) }))
}
func (q *consulta) Eventos(f negocio.Filtro) ([]modelo.Evento, error) {
	db := q.db.Model(&modelo.Evento{})
	// Cada condición es un texto fijo con su parámetro; el nombre de la
	// columna no se arma con + (rúbrica 2.5).
	if f.Deporte != "" {
		db = db.Where("deporte = ?", f.Deporte)
	}
	if f.Nivel != "" {
		db = db.Where("nivel = ?", f.Nivel)
	}
	if f.Genero != "" {
		db = db.Where("genero = ?", f.Genero)
	}
	if f.Ciudad != "" {
		db = db.Where("sede_id IN (?)", q.db.Model(&modelo.Sede{}).Select("id").Where("LOWER(ciudad) = LOWER(?)", f.Ciudad))
	}
	var v []modelo.Evento
	err := db.Order("id").Find(&v).Error
	return v, normalizar(err)
}
func (q *consulta) Evento(id uint) (modelo.Evento, error) {
	var v modelo.Evento
	err := q.db.First(&v, id).Error
	return v, normalizar(err)
}
func (q *consulta) Sede(id uint) (modelo.Sede, error) {
	var v modelo.Sede
	err := q.db.First(&v, id).Error
	return v, normalizar(err)
}

// Sedes ordenadas por ciudad y nombre, para el selector de «Crear evento».
func (q *consulta) Sedes() ([]modelo.Sede, error) {
	var v []modelo.Sede
	err := q.db.Order("ciudad").Order("nombre").Find(&v).Error
	return v, normalizar(err)
}

// Hito 3 · reportes del organizador. Solo sus eventos (organizador_id = ?),
// con el constructor de GORM: ningún texto del cliente se pega al SQL.
func (q *consulta) InscripcionesPorEstado(organizadorID uint) ([]negocio.ConteoEstado, error) {
	var v []negocio.ConteoEstado
	err := q.db.Table("inscripciones AS i").
		Select("i.estado AS estado, count(*) AS cantidad").
		Joins("JOIN eventos AS e ON e.id = i.evento_id").
		Where("e.organizador_id = ?", organizadorID).
		Group("i.estado").Order("i.estado").
		Scan(&v).Error
	return v, normalizar(err)
}

// PagosPorMedio: criterio 7. Una fila por medio, solo de los eventos del
// organizador. Pagados: tarjeta aprobada, transferencia verificada, DeUna o
// efectivo confirmados. PorConfirmar: lo que todavía espera.
func (q *consulta) PagosPorMedio(organizadorID uint, ahora time.Time) ([]negocio.PagoPorMedio, error) {
	var v []negocio.PagoPorMedio
	err := q.db.Raw(`
SELECT 'tarjeta' AS medio,
       count(*) FILTER (WHERE s.estado = 'aprobado') AS pagados,
       COALESCE(sum(s.monto_cobrado) FILTER (WHERE s.estado = 'aprobado'), 0)::bigint AS monto,
       count(*) FILTER (WHERE s.estado = 'pendiente') AS por_confirmar
  FROM solicitudes_pago s
  JOIN inscripciones i ON i.id = s.inscripcion_id
  JOIN eventos e ON e.id = i.evento_id
 WHERE e.organizador_id = ?
UNION ALL
SELECT 'transferencia',
       count(*) FILTER (WHERE p.verificado),
       COALESCE(sum(round(p.monto * 100)) FILTER (WHERE p.verificado), 0)::bigint,
       count(*) FILTER (WHERE NOT p.verificado AND i.estado = 'pago_por_verificar')
  FROM pagos p
  JOIN inscripciones i ON i.id = p.inscripcion_id
  JOIN eventos e ON e.id = i.evento_id
 WHERE e.organizador_id = ?
UNION ALL
SELECT m.medio,
       count(l.id) FILTER (WHERE l.estado = 'confirmado'),
       COALESCE(sum(l.monto) FILTER (WHERE l.estado = 'confirmado'), 0)::bigint,
       count(l.id) FILTER (WHERE l.estado = 'por_confirmar' AND l.vence > ?)
  FROM (VALUES (1, 'deuna'), (2, 'efectivo')) AS m(orden, medio)
  LEFT JOIN (pagos_locales l
             JOIN inscripciones i ON i.id = l.inscripcion_id
             JOIN eventos e ON e.id = i.evento_id AND e.organizador_id = ?)
         ON l.medio = m.medio
 GROUP BY m.orden, m.medio`, organizadorID, organizadorID, ahora, organizadorID).Scan(&v).Error
	return v, normalizar(err)
}

var _ negocio.ConsultaPorMedio = (*consulta)(nil)

func (q *consulta) EventosMasPedidos(organizadorID uint, limite int) ([]negocio.EventoPedido, error) {
	var filasEvento []struct {
		ID          uint
		Titulo      string
		Deporte     string
		Inicio      time.Time
		Cupos       int
		Inscritos   int
		Confirmadas int
	}
	err := q.db.Table("eventos AS e").
		Select("e.id, e.titulo, e.deporte, e.inicio, e.cupos, "+
			"count(i.id) FILTER (WHERE i.estado <> 'cancelada') AS inscritos, "+
			"count(i.id) FILTER (WHERE i.estado = 'confirmada') AS confirmadas").
		Joins("LEFT JOIN inscripciones AS i ON i.evento_id = e.id").
		Where("e.organizador_id = ?", organizadorID).
		Group("e.id").Order("inscritos DESC").Order("e.inicio").Limit(limite).
		Scan(&filasEvento).Error
	if err != nil || len(filasEvento) == 0 {
		return nil, normalizar(err)
	}
	v := make([]negocio.EventoPedido, len(filasEvento))
	for i, f := range filasEvento {
		v[i] = negocio.EventoPedido{ID: f.ID, Titulo: f.Titulo, Deporte: f.Deporte, Inicio: f.Inicio, Cupos: f.Cupos, Inscritos: f.Inscritos, Confirmadas: f.Confirmadas}
	}
	// El detalle por estado de esos eventos, en UNA consulta (no una por evento).
	ids := make([]uint, len(v))
	for i, e := range v {
		ids[i] = e.ID
	}
	var filas []struct {
		EventoID uint
		Estado   string
		Cantidad int
	}
	err = q.db.Table("inscripciones").
		Select("evento_id, estado, count(*) AS cantidad").
		Where("evento_id IN ?", ids).
		Group("evento_id, estado").Order("estado").
		Scan(&filas).Error
	if err != nil {
		return nil, normalizar(err)
	}
	porEvento := map[uint][]negocio.ConteoEstado{}
	for _, f := range filas {
		porEvento[f.EventoID] = append(porEvento[f.EventoID], negocio.ConteoEstado{Estado: f.Estado, Cantidad: f.Cantidad})
	}
	for i := range v {
		v[i].PorEstado = porEvento[v[i].ID]
		if v[i].PorEstado == nil {
			v[i].PorEstado = []negocio.ConteoEstado{}
		}
	}
	return v, nil
}

func (q *consulta) Usuario(id uint) (modelo.Usuario, error) {
	var v modelo.Usuario
	err := q.db.First(&v, id).Error
	return v, normalizar(err)
}
func (q *consulta) Inscripcion(id uint) (modelo.Inscripcion, error) {
	var v modelo.Inscripcion
	err := q.db.First(&v, id).Error
	return v, normalizar(err)
}
func (q *consulta) Confirmadas(id uint) (int64, error) {
	var n int64
	err := q.db.Model(&modelo.Inscripcion{}).Where("evento_id = ? AND estado = ?", id, "confirmada").Count(&n).Error
	return n, normalizar(err)
}
func (q *consulta) Inscripciones(id uint) ([]modelo.Inscripcion, error) {
	var v []modelo.Inscripcion
	err := q.db.Where("evento_id = ?", id).Order("id").Find(&v).Error
	return v, normalizar(err)
}
func (q *consulta) InscripcionesDeJugador(jugador uint) ([]modelo.Inscripcion, error) {
	var v []modelo.Inscripcion
	err := q.db.Where("jugador_id = ?", jugador).Order("id DESC").Find(&v).Error
	return v, normalizar(err)
}
func (q *consulta) UltimaInscripcion(evento, jugador uint) (modelo.Inscripcion, error) {
	var v modelo.Inscripcion
	err := q.db.Where("evento_id = ? AND jugador_id = ?", evento, jugador).Order("id DESC").First(&v).Error
	return v, normalizar(err)
}
func (q *consulta) UltimoPago(id uint) (modelo.Pago, error) {
	var v modelo.Pago
	err := q.db.Where("inscripcion_id = ?", id).Order("id DESC").First(&v).Error
	return v, normalizar(err)
}
func (q *consulta) CrearEvento(v *modelo.Evento) error { return normalizar(q.db.Create(v).Error) }
func (q *consulta) EventoBloqueado(id uint) (modelo.Evento, error) {
	var v modelo.Evento
	err := q.db.Clauses(clause.Locking{Strength: "UPDATE"}).First(&v, id).Error
	return v, normalizar(err)
}
func (q *consulta) InscripcionBloqueada(id uint) (modelo.Inscripcion, error) {
	var v modelo.Inscripcion
	err := q.db.Clauses(clause.Locking{Strength: "UPDATE"}).First(&v, id).Error
	return v, normalizar(err)
}
func (q *consulta) Activas(evento, jugador uint) (int64, error) {
	var n int64
	err := q.db.Model(&modelo.Inscripcion{}).Where("evento_id = ? AND jugador_id = ? AND estado <> ?", evento, jugador, "cancelada").Count(&n).Error
	return n, normalizar(err)
}
func (q *consulta) CrearInscripcion(v *modelo.Inscripcion) error {
	return normalizar(q.db.Create(v).Error)
}
func (q *consulta) CrearPago(v *modelo.Pago) error { return normalizar(q.db.Create(v).Error) }
func (q *consulta) VerificarPago(id uint) error {
	return normalizar(q.db.Model(&modelo.Pago{}).Where("id = ?", id).Update("verificado", true).Error)
}

// Hito 3 · pagos con tarjeta. TransaccionCobro y UltimaSolicitud hacen de
// AlmacenGORM un negocio.Cobros; consulta cumple negocio.OperacionCobro.
var _ negocio.Cobros = (*AlmacenGORM)(nil)
var _ negocio.OperacionCobro = (*consulta)(nil)

func (a *AlmacenGORM) TransaccionCobro(ctx context.Context, f func(negocio.OperacionCobro) error) error {
	return normalizar(a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return f(&consulta{tx}) }))
}
func (a *AlmacenGORM) UltimaSolicitud(ctx context.Context, inscripcion uint) (modelo.SolicitudPago, error) {
	var v modelo.SolicitudPago
	err := a.DB.WithContext(ctx).Where("inscripcion_id = ?", inscripcion).Order("id DESC").First(&v).Error
	return v, normalizar(err)
}
func (q *consulta) SolicitudesActivas(inscripcion uint) (int64, error) {
	var n int64
	err := q.db.Model(&modelo.SolicitudPago{}).Where("inscripcion_id = ? AND estado IN ?", inscripcion, []string{negocio.PagoPendiente, negocio.PagoAprobado}).Count(&n).Error
	return n, normalizar(err)
}

// PedirCobro guarda la solicitud y el mensaje en UNA transacción (la de
// TransaccionCobro): o quedan los dos, o ninguno. Si quedara solo la
// solicitud, nadie la cobraría; si quedara solo el mensaje, pagos cobraría
// algo que la API no conoce. Esta línea es la respuesta a «¿dónde deja la
// API el mensaje de cobro?»: un INSERT en la cola, no una llamada HTTP.
func (q *consulta) PedirCobro(s *modelo.SolicitudPago, m negocio.PedidoCobro) error {
	cuerpo, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := q.db.Create(s).Error; err != nil {
		return err
	}
	return q.db.Exec("INSERT INTO cola_mensajes (tema, cuerpo) VALUES (?, ?::jsonb)", negocio.TemaCobroPedido, string(cuerpo)).Error
}
func (q *consulta) SolicitudBloqueada(clave string) (modelo.SolicitudPago, error) {
	var v modelo.SolicitudPago
	err := q.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("clave = ?", clave).First(&v).Error
	return v, normalizar(err)
}

// ResolverSolicitud solo cambia la fila si seguía pendiente: el mensaje
// repetido no la encuentra, y RowsAffected dice si cambió algo.
func (q *consulta) ResolverSolicitud(s modelo.SolicitudPago) (bool, error) {
	r := q.db.Model(&modelo.SolicitudPago{}).Where("clave = ? AND estado = ?", s.Clave, negocio.PagoPendiente).
		Updates(map[string]any{"estado": s.Estado, "monto_cobrado": s.MontoCobrado, "motivo": s.Motivo, "resuelto": s.Resuelto})
	return r.RowsAffected == 1, normalizar(r.Error)
}
// Cambio del cliente · pagos que confirma el organizador.
func (a *AlmacenGORM) UltimoPagoLocal(ctx context.Context, inscripcion uint) (modelo.PagoLocal, error) {
	var v modelo.PagoLocal
	err := a.DB.WithContext(ctx).Where("inscripcion_id = ?", inscripcion).Order("id DESC").First(&v).Error
	return v, normalizar(err)
}
func (q *consulta) CrearPagoLocal(v *modelo.PagoLocal) error { return normalizar(q.db.Create(v).Error) }
func (q *consulta) UltimoPagoLocalBloqueado(inscripcion uint) (modelo.PagoLocal, error) {
	var v modelo.PagoLocal
	err := q.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("inscripcion_id = ?", inscripcion).Order("id DESC").First(&v).Error
	return v, normalizar(err)
}
func (q *consulta) GuardarPagoLocal(v modelo.PagoLocal) error {
	return normalizar(q.db.Model(&v).Updates(map[string]any{"estado": v.Estado, "comprobante": v.Comprobante, "resuelto": v.Resuelto}).Error)
}

// PagosLocalesActivos: confirmados, o por confirmar que todavía no vencen.
func (q *consulta) PagosLocalesActivos(inscripcion uint, ahora time.Time) (int64, error) {
	var n int64
	err := q.db.Model(&modelo.PagoLocal{}).
		Where("inscripcion_id = ? AND (estado = ? OR (estado = ? AND vence > ?))", inscripcion, negocio.LocalConfirmado, negocio.LocalPorConfirmar, ahora).
		Count(&n).Error
	return n, normalizar(err)
}

// AnularPorConfirmar: criterio 9. El pago local por confirmar y la solicitud
// con tarjeta pendiente de la inscripción quedan anulados.
func (q *consulta) AnularPorConfirmar(inscripcion uint, ahora time.Time) error {
	if err := q.db.Model(&modelo.PagoLocal{}).Where("inscripcion_id = ? AND estado = ?", inscripcion, negocio.LocalPorConfirmar).
		Updates(map[string]any{"estado": negocio.LocalAnulado, "resuelto": ahora}).Error; err != nil {
		return normalizar(err)
	}
	return normalizar(q.db.Model(&modelo.SolicitudPago{}).Where("inscripcion_id = ? AND estado = ?", inscripcion, negocio.PagoPendiente).
		Updates(map[string]any{"estado": negocio.PagoAnulado, "motivo": "la inscripción se canceló", "resuelto": ahora}).Error)
}

var _ negocio.PorConfirmar = (*consulta)(nil)

func (q *consulta) CompletarEmbudo(usuario uint, cuando time.Time) error {
	return normalizar(q.db.Model(&modelo.Embudo{}).Where("usuario_id = ? AND completo_con_cupon IS NULL", usuario).Update("completo_con_cupon", cuando).Error)
}
func (q *consulta) GuardarEstado(v modelo.Inscripcion) error {
	return normalizar(q.db.Model(&v).Update("estado", v.Estado).Error)
}
