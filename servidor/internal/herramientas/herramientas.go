// Package herramientas es el servidor MCP de EventoSports: la puerta por la
// que un asistente de IA usa el negocio, con los permisos de la persona.
//
// Es otra puerta, como internal/eventosports (HTTP): llama al servicio de
// internal/negocio y nunca a la base. Por eso no importa gorm, database/sql
// ni internal/datos (criterio 2.7 [R]). Las reglas de quién puede qué viven
// en el servicio, así que valen igual por HTTP y por MCP.
package herramientas

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"eventosports/internal/sesion"
)

// Lo que ve el asistente. Son copias planas de las vistas del negocio: así
// el esquema que lee el asistente no depende de los structs de GORM.
type (
	Evento struct {
		ID          uint      `json:"id"`
		Titulo      string    `json:"titulo"`
		Deporte     string    `json:"deporte"`
		Nivel       string    `json:"nivel"`
		Genero      string    `json:"genero"`
		Inicio      time.Time `json:"inicio"`
		Precio      float64   `json:"precio"`
		Cupos       int       `json:"cupos"`
		CuposLibres int       `json:"cupos_libres"`
		Sede        string    `json:"sede"`
		Ciudad      string    `json:"ciudad"`
		// Solo en ver_evento, si quien pregunta es un jugador inscrito.
		MiInscripcion *Inscripcion `json:"mi_inscripcion,omitempty"`
	}
	Inscripcion struct {
		ID        uint      `json:"id"`
		EventoID  uint      `json:"evento_id"`
		JugadorID uint      `json:"jugador_id"`
		Estado    string    `json:"estado"`
		Creado    time.Time `json:"creado"`
		// En mis_inscripciones, el título del evento; en
		// inscritos_de_mi_evento, el nombre del jugador.
		Evento  string `json:"evento,omitempty"`
		Jugador string `json:"jugador,omitempty"`
	}
	ListaDeEventos struct {
		Eventos []Evento `json:"eventos"`
	}
	ListaDeInscripciones struct {
		Inscripciones []Inscripcion `json:"inscripciones"`
	}
)

// Los parámetros de cada herramienta. La etiqueta jsonschema es la
// descripción que lee el asistente: está escrita para él.
type (
	FiltroEventos struct {
		Deporte string `json:"deporte,omitempty" jsonschema:"opcional: futbol, padel, tenis, basquet o natacion"`
		Nivel   string `json:"nivel,omitempty" jsonschema:"opcional: casual, amateur o competitivo"`
		Genero  string `json:"genero,omitempty" jsonschema:"opcional: masculino, femenino o mixto"`
		Ciudad  string `json:"ciudad,omitempty" jsonschema:"opcional: la ciudad de la sede, por ejemplo Manta"`
	}
	ConEvento struct {
		EventoID uint `json:"evento_id" jsonschema:"el número del evento (sale en buscar_eventos)"`
	}
	FiltroMisInscripciones struct {
		Estado string `json:"estado,omitempty" jsonschema:"opcional: reservada, pago_por_verificar, confirmada o cancelada"`
	}
	CambioDeEstado struct {
		ID         uint   `json:"id" jsonschema:"el número de la inscripción"`
		Estado     string `json:"estado" jsonschema:"el estado nuevo: pago_por_verificar, confirmada, reservada o cancelada"`
		Banco      string `json:"banco,omitempty" jsonschema:"solo para pago_por_verificar: el banco de la transferencia"`
		Referencia string `json:"referencia,omitempty" jsonschema:"solo para pago_por_verificar: el número de la transferencia"`
	}
)

func deEvento(v negocio.EventoVista) Evento {
	e := Evento{ID: v.ID, Titulo: v.Titulo, Deporte: v.Deporte, Nivel: v.Nivel, Genero: v.Genero, Inicio: v.Inicio, Precio: v.Precio,
		Cupos: v.Cupos, CuposLibres: v.CuposLibres, Sede: v.Sede.Nombre, Ciudad: v.Sede.Ciudad}
	if v.MiInscripcion != nil {
		i := deInscripcion(*v.MiInscripcion)
		e.MiInscripcion = &i
	}
	return e
}

func deInscripcion(i modelo.Inscripcion) Inscripcion {
	return Inscripcion{ID: i.ID, EventoID: i.EventoID, JugadorID: i.JugadorID, Estado: i.Estado, Creado: i.Creado}
}

// Nuevo arma el servidor MCP con sus seis herramientas. Tres consultan
// (buscar_eventos, ver_evento, mis_inscripciones), una consulta solo para
// el organizador (inscritos_de_mi_evento) y dos cambian algo (inscribirme y
// cambiar_estado).
func Nuevo(s *negocio.Servicio) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "eventosports", Version: "1.0.0"}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "buscar_eventos",
		Description: "Busca los eventos deportivos publicados, con sus cupos libres. Se puede filtrar por deporte, nivel, categoría (masculino, femenino o mixto) y ciudad.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in FiltroEventos) (*mcp.CallToolResult, ListaDeEventos, error) {
		p := quien(req)
		lista, err := s.ListarEventos(ctx, negocio.Filtro{Deporte: in.Deporte, Nivel: in.Nivel, Genero: in.Genero, Ciudad: in.Ciudad})
		salida := ListaDeEventos{Eventos: []Evento{}}
		for _, v := range lista {
			salida.Eventos = append(salida.Eventos, deEvento(v))
		}
		return nil, salida, registrar("buscar_eventos", p, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "ver_evento",
		Description: "Muestra un evento por su número, con su sede y cupos libres. Si la persona es jugadora y está inscrita, trae también su inscripción.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ConEvento) (*mcp.CallToolResult, Evento, error) {
		p := quien(req)
		v, err := s.VerEvento(ctx, in.EventoID, actor(p))
		return nil, deEvento(v), registrar("ver_evento", p, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mis_inscripciones",
		Description: "Lista las inscripciones de la persona (solo jugadores), de la más nueva a la más vieja, con el título de cada evento.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in FiltroMisInscripciones) (*mcp.CallToolResult, ListaDeInscripciones, error) {
		p := quien(req)
		lista, err := s.MisInscripciones(ctx, actor(p))
		salida := ListaDeInscripciones{Inscripciones: []Inscripcion{}}
		for _, v := range lista {
			if in.Estado != "" && v.Estado != in.Estado {
				continue
			}
			i := deInscripcion(v.Inscripcion)
			i.Evento = v.Evento.Titulo
			salida.Inscripciones = append(salida.Inscripciones, i)
		}
		return nil, salida, registrar("mis_inscripciones", p, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "inscribirme",
		Description: "Inscribe a la persona (solo jugadores) en un evento. Queda reservada; si el evento tiene precio, después hay que registrar el pago con cambiar_estado.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ConEvento) (*mcp.CallToolResult, Inscripcion, error) {
		p := quien(req)
		i, err := s.CrearInscripcion(ctx, in.EventoID, actor(p))
		return nil, deInscripcion(i), registrar("inscribirme", p, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name: "cambiar_estado",
		Description: "Cambia el estado de una inscripción. El jugador dueño registra su pago (pago_por_verificar, con banco y referencia), " +
			"confirma un evento gratuito o cancela; el organizador del evento confirma o rechaza el pago y puede cancelar.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CambioDeEstado) (*mcp.CallToolResult, Inscripcion, error) {
		p := quien(req)
		i, err := s.CambiarEstado(ctx, in.ID, negocio.CambioEstado{Estado: in.Estado, Banco: in.Banco, Referencia: in.Referencia}, actor(p))
		return nil, deInscripcion(i), registrar("cambiar_estado", p, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "inscritos_de_mi_evento",
		Description: "Lista las inscripciones de un evento, con el nombre de cada jugador. Solo para el organizador dueño de ese evento.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ConEvento) (*mcp.CallToolResult, ListaDeInscripciones, error) {
		p := quien(req)
		lista, err := s.ListarInscripciones(ctx, in.EventoID, actor(p))
		salida := ListaDeInscripciones{Inscripciones: []Inscripcion{}}
		for _, v := range lista {
			i := deInscripcion(v.Inscripcion)
			i.Jugador = v.Jugador.Nombre
			salida.Inscripciones = append(salida.Inscripciones, i)
		}
		return nil, salida, registrar("inscritos_de_mi_evento", p, err)
	})

	return srv
}

// quien sale del token que revisó el guardia (puerta.go), igual que la
// sesión en HTTP: el asistente es la persona, nunca más que ella.
func quien(req *mcp.CallToolRequest) sesion.Sesion {
	if req.Extra == nil || req.Extra.TokenInfo == nil {
		return sesion.Sesion{}
	}
	s, _ := req.Extra.TokenInfo.Extra["sesion"].(sesion.Sesion)
	return s
}

// actor traduce la sesión a lo que entiende el negocio, como actor(r) en HTTP.
func actor(s sesion.Sesion) negocio.Actor {
	return negocio.Actor{ID: s.UsuarioID, Rol: s.Rol}
}

// registrar deja constancia con slog de lo que hizo la IA, para quién y con
// qué resultado (criterio 2.7 [R]), y traduce el error del negocio a un
// mensaje con el mismo código que daría la API. Nunca se registra el token.
func registrar(herramienta string, s sesion.Sesion, err error) error {
	codigo, mensaje := traducir(err)
	resultado := "ok"
	if err != nil {
		resultado = strconv.Itoa(codigo) + ": " + mensaje
	}
	slog.Info("mcp", "herramienta", herramienta, "usuario", s.Nombre, "rol", s.Rol, "resultado", resultado)
	if err == nil {
		return nil
	}
	return errors.New(resultado)
}

// traducir usa la misma tabla que internal/eventosports.resultado.
func traducir(err error) (int, string) {
	if err == nil {
		return 200, ""
	}
	var e *negocio.Error
	switch {
	case errors.As(err, &e):
		switch e.Tipo {
		case negocio.Invalido:
			return 400, e.Mensaje
		case negocio.Prohibido:
			return 403, e.Mensaje
		case negocio.Conflicto:
			return 409, e.Mensaje
		case negocio.Regla:
			return 422, e.Mensaje
		}
	case errors.Is(err, negocio.ErrNoExiste):
		return 404, "el recurso no existe"
	}
	return 500, "no se pudo completar la operación"
}
