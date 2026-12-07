package negocio

// Hito 3 · reportes del organizador (4.4). Se consultan por GraphQL, pero
// la regla vive aquí: solo un organizador, y solo con SUS eventos. El
// paquete reportes (GraphQL) no decide quién ve qué; pregunta al servicio.

import (
	"context"
	"time"
)

// ConteoEstado: cuántas inscripciones hay en un estado.
type ConteoEstado struct {
	Estado   string
	Cantidad int
}

// EventoPedido: un evento del organizador con cuántos lo pidieron.
// Inscritos cuenta las que no están canceladas.
type EventoPedido struct {
	ID          uint
	Titulo      string
	Deporte     string
	Inicio      time.Time
	Cupos       int
	Inscritos   int
	Confirmadas int
	PorEstado   []ConteoEstado
}

// LimiteReporte es el máximo de eventos que devuelve eventosMasPedidos.
const LimiteReporte = 20

func soloOrganizador(a Actor) error {
	if a.Rol != "organizador" {
		return rechazar(Prohibido, "los reportes son solo para organizadores")
	}
	return nil
}

// ReporteInscripcionesPorEstado suma las inscripciones de todos los
// eventos del organizador, por estado.
func (s *Servicio) ReporteInscripcionesPorEstado(ctx context.Context, a Actor) ([]ConteoEstado, error) {
	if err := soloOrganizador(a); err != nil {
		return nil, err
	}
	v, err := s.Almacen.ConContexto(ctx).InscripcionesPorEstado(a.ID)
	if v == nil {
		v = []ConteoEstado{}
	}
	return v, err
}

// ReporteEventosMasPedidos devuelve los eventos del organizador del más
// pedido al menos, con el detalle por estado de cada uno.
func (s *Servicio) ReporteEventosMasPedidos(ctx context.Context, a Actor, limite int) ([]EventoPedido, error) {
	if err := soloOrganizador(a); err != nil {
		return nil, err
	}
	if limite < 1 || limite > LimiteReporte {
		return nil, rechazar(Invalido, "el límite va de 1 a 20")
	}
	v, err := s.Almacen.ConContexto(ctx).EventosMasPedidos(a.ID, limite)
	if v == nil {
		v = []EventoPedido{}
	}
	return v, err
}
