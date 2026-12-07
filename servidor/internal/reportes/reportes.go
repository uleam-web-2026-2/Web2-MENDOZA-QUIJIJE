// Package reportes es la puerta GraphQL de los reportes del organizador
// (hito 3, 4.4). El esquema está en esquema.graphql; los resolvedores solo
// traducen: quién puede ver qué lo decide negocio.Servicio, y la consulta a
// la base vive en datos. El resto de la API sigue siendo REST.
package reportes

import (
	"context"
	_ "embed"
	"net/http"
	"strconv"
	"time"

	"eventosports/internal/negocio"
	"eventosports/internal/sesion"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
)

//go:embed esquema.graphql
var Esquema string

// ProfundidadMaxima es el límite contra las consultas anidadas a propósito
// para tumbar el servidor (el riesgo propio de GraphQL). La rúbrica pide 8
// o menos; ninguna consulta legítima de este esquema pasa de 3.
const ProfundidadMaxima = 8

// Manejador atiende POST /graphql. Va detrás de Autenticar y de
// SoloRol(organizador) (eventosports.Rutas): sin token, 401; con otro rol,
// 403. Igual, cada resolvedor le pasa el actor al servicio, que lo revisa.
func Manejador(s *negocio.Servicio) http.Handler {
	esquema := graphql.MustParseSchema(Esquema, &raiz{s: s},
		graphql.MaxDepth(ProfundidadMaxima),
		graphql.MaxParallelism(4),
	)
	return &relay.Handler{Schema: esquema}
}

type raiz struct{ s *negocio.Servicio }

// actor sale de la sesión que dejó el guardia en el contexto de la petición.
func actor(ctx context.Context) negocio.Actor {
	r := (&http.Request{}).WithContext(ctx)
	s, _ := sesion.De(r)
	return negocio.Actor{ID: s.UsuarioID, Rol: s.Rol}
}

func (r *raiz) InscripcionesPorEstado(ctx context.Context) ([]*conteo, error) {
	v, err := r.s.ReporteInscripcionesPorEstado(ctx, actor(ctx))
	if err != nil {
		return nil, err
	}
	return conteos(v), nil
}

// limite trae 5 si la consulta no lo dice (el valor por defecto del esquema).
func (r *raiz) EventosMasPedidos(ctx context.Context, args struct{ Limite int32 }) ([]*eventoPedido, error) {
	v, err := r.s.ReporteEventosMasPedidos(ctx, actor(ctx), int(args.Limite))
	if err != nil {
		return nil, err
	}
	out := make([]*eventoPedido, len(v))
	for i := range v {
		out[i] = &eventoPedido{v[i]}
	}
	return out, nil
}

// PagosPorMedio: criterio 7 del cambio del cliente.
func (r *raiz) PagosPorMedio(ctx context.Context) ([]*pagoPorMedio, error) {
	v, err := r.s.ReportePagosPorMedio(ctx, actor(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*pagoPorMedio, len(v))
	for i := range v {
		out[i] = &pagoPorMedio{v[i]}
	}
	return out, nil
}

type pagoPorMedio struct{ p negocio.PagoPorMedio }

func (p *pagoPorMedio) Medio() string       { return p.p.Medio }
func (p *pagoPorMedio) Pagados() int32      { return int32(p.p.Pagados) }
func (p *pagoPorMedio) Monto() int32        { return int32(p.p.Monto) }
func (p *pagoPorMedio) PorConfirmar() int32 { return int32(p.p.PorConfirmar) }

type conteo struct{ c negocio.ConteoEstado }

func (c *conteo) Estado() string  { return c.c.Estado }
func (c *conteo) Cantidad() int32 { return int32(c.c.Cantidad) }

func conteos(v []negocio.ConteoEstado) []*conteo {
	out := make([]*conteo, len(v))
	for i := range v {
		out[i] = &conteo{v[i]}
	}
	return out
}

type eventoPedido struct{ e negocio.EventoPedido }

func (e *eventoPedido) ID() graphql.ID       { return graphql.ID(strconv.FormatUint(uint64(e.e.ID), 10)) }
func (e *eventoPedido) Titulo() string       { return e.e.Titulo }
func (e *eventoPedido) Deporte() string      { return e.e.Deporte }
func (e *eventoPedido) Inicio() string       { return e.e.Inicio.UTC().Format(time.RFC3339) }
func (e *eventoPedido) Cupos() int32         { return int32(e.e.Cupos) }
func (e *eventoPedido) Inscritos() int32     { return int32(e.e.Inscritos) }
func (e *eventoPedido) Confirmadas() int32   { return int32(e.e.Confirmadas) }
func (e *eventoPedido) PorEstado() []*conteo { return conteos(e.e.PorEstado) }
func (e *eventoPedido) Ocupacion() float64 {
	if e.e.Cupos <= 0 {
		return 0
	}
	return float64(e.e.Inscritos) / float64(e.e.Cupos)
}
