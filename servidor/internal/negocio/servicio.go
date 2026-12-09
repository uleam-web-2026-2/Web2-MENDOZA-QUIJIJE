package negocio

import (
	"context"
	"errors"
	"eventosports/internal/modelo"
	"strings"
)

func vista(q Consulta, e modelo.Evento) (EventoVista, error) {
	sede, err := q.Sede(e.SedeID)
	if err != nil {
		return EventoVista{}, err
	}
	n, err := q.Confirmadas(e.ID)
	if err != nil {
		return EventoVista{}, err
	}
	return EventoVista{Evento: e, Sede: sede, CuposLibres: e.Cupos - int(n)}, nil
}
func (s *Servicio) ListarEventos(ctx context.Context, f Filtro) ([]EventoVista, error) {
	if (f.Deporte != "" && !deportes[f.Deporte]) || (f.Nivel != "" && !niveles[f.Nivel]) || (f.Genero != "" && !generos[f.Genero]) {
		return nil, rechazar(Regla, "filtro fuera de la lista")
	}
	q := s.Almacen.ConContexto(ctx)
	eventos, err := q.Eventos(f)
	if err != nil {
		return nil, err
	}
	lista := []EventoVista{}
	for _, e := range eventos {
		v, err := vista(q, e)
		if err != nil {
			return nil, err
		}
		lista = append(lista, v)
	}
	return lista, nil
}

// ListarSedes: el rol lo revisa la ruta (solo organizador); las sedes no
// son de nadie, así que no hay propiedad que revisar.
func (s *Servicio) ListarSedes(ctx context.Context) ([]modelo.Sede, error) {
	v, err := s.Almacen.ConContexto(ctx).Sedes()
	if v == nil {
		v = []modelo.Sede{}
	}
	return v, err
}
func (s *Servicio) VerEvento(ctx context.Context, id uint, a Actor) (EventoVista, error) {
	q := s.Almacen.ConContexto(ctx)
	e, err := q.Evento(id)
	if err != nil {
		return EventoVista{}, err
	}
	v, err := vista(q, e)
	if err != nil {
		return v, err
	}
	if a.Rol == "jugador" {
		i, err := q.UltimaInscripcion(id, a.ID)
		if err == nil {
			v.MiInscripcion = &i
		} else if !errors.Is(err, ErrNoExiste) {
			return v, err
		}
	}
	return v, nil
}
func (s *Servicio) CrearEvento(ctx context.Context, c CrearEvento, a Actor) (EventoVista, error) {
	if c.Genero == "" {
		c.Genero = GeneroPorDefecto
	}
	if strings.TrimSpace(c.Titulo) == "" || !deportes[c.Deporte] || !niveles[c.Nivel] || !generos[c.Genero] || c.Cupos <= 0 || c.Precio < 0 || !c.Inicio.After(s.reloj()) {
		return EventoVista{}, rechazar(Regla, "datos del evento invalidos: revise titulo, deporte, nivel, genero, cupos, precio e inicio futuro")
	}
	if a.Rol != "organizador" {
		return EventoVista{}, rechazar(Prohibido, "solo un organizador puede publicar eventos")
	}
	q := s.Almacen.ConContexto(ctx)
	_, err := q.Sede(c.SedeID)
	if errors.Is(err, ErrNoExiste) {
		return EventoVista{}, rechazar(Regla, "la sede no existe")
	}
	if err != nil {
		return EventoVista{}, err
	}
	e := modelo.Evento{Titulo: c.Titulo, Deporte: c.Deporte, Nivel: c.Nivel, Genero: c.Genero, Inicio: c.Inicio, Cupos: c.Cupos, Precio: c.Precio, SedeID: c.SedeID, OrganizadorID: a.ID}
	if err := q.CrearEvento(&e); err != nil {
		return EventoVista{}, err
	}
	return vista(q, e)
}
func (s *Servicio) CrearInscripcion(ctx context.Context, id uint, a Actor) (modelo.Inscripcion, error) {
	if a.Rol != "jugador" {
		return modelo.Inscripcion{}, rechazar(Prohibido, "solo un jugador puede inscribirse")
	}
	var nueva modelo.Inscripcion
	var organizador uint // el dueño del evento: a él le llega el aviso
	err := s.Almacen.Transaccion(ctx, func(tx Operacion) error {
		e, err := tx.EventoBloqueado(id)
		if err != nil {
			return err
		}
		organizador = e.OrganizadorID
		if !e.Inicio.After(s.reloj()) {
			return rechazar(Conflicto, "el evento ya empezo")
		}
		n, err := tx.Activas(id, a.ID)
		if err != nil {
			return err
		}
		if n > 0 {
			return rechazar(Conflicto, "ya tienes una inscripcion activa")
		}
		confirmadas, err := tx.Confirmadas(id)
		if err != nil {
			return err
		}
		if int64(e.Cupos) <= confirmadas {
			return rechazar(Conflicto, "no quedan cupos")
		}
		nueva = modelo.Inscripcion{EventoID: id, JugadorID: a.ID, Estado: "reservada", Creado: s.reloj()}
		return tx.CrearInscripcion(&nueva)
	})
	if err != nil {
		return nueva, err
	}
	// Después del COMMIT, como en CambiarEstado. Solo al organizador dueño
	// del evento: los demás organizadores no tienen por qué saber quién se
	// inscribe en eventos ajenos, ni el jugador que se acaba de inscribir.
	if s.avisos != nil {
		s.avisos.Enviar(organizador, Aviso{Tipo: "inscripcion_nueva", ID: nueva.ID, Estado: nueva.Estado, EventoID: nueva.EventoID})
	}
	return nueva, nil
}
func (s *Servicio) VerInscripcion(ctx context.Context, id uint, a Actor) (modelo.Inscripcion, error) {
	q := s.Almacen.ConContexto(ctx)
	i, err := q.Inscripcion(id)
	if err != nil {
		return i, err
	}
	e, err := q.Evento(i.EventoID)
	if err != nil {
		return i, err
	}
	if !(a.Rol == "jugador" && a.ID == i.JugadorID) && !(a.Rol == "organizador" && a.ID == e.OrganizadorID) {
		return i, rechazar(Prohibido, "esta inscripcion no es tuya ni de tus eventos")
	}
	return i, nil
}

// MisInscripciones: las inscripciones del jugador de la sesión, de la más
// nueva a la más vieja, cada una con su evento. El id sale del token (Actor),
// no de la dirección: nadie puede pedir las de otro jugador.
func (s *Servicio) MisInscripciones(ctx context.Context, a Actor) ([]MiInscripcionVista, error) {
	if a.Rol != "jugador" {
		return nil, rechazar(Prohibido, "solo un jugador tiene inscripciones propias")
	}
	q := s.Almacen.ConContexto(ctx)
	inscripciones, err := q.InscripcionesDeJugador(a.ID)
	if err != nil {
		return nil, err
	}
	lista := []MiInscripcionVista{}
	for _, i := range inscripciones {
		e, err := q.Evento(i.EventoID)
		if err != nil {
			return nil, err
		}
		lista = append(lista, MiInscripcionVista{Inscripcion: i, Evento: EventoResumen{ID: e.ID, Titulo: e.Titulo, Deporte: e.Deporte, Inicio: e.Inicio, Precio: e.Precio}})
	}
	return lista, nil
}
func (s *Servicio) ListarInscripciones(ctx context.Context, id uint, a Actor) ([]InscripcionVista, error) {
	q := s.Almacen.ConContexto(ctx)
	e, err := q.Evento(id)
	if err != nil {
		return nil, err
	}
	if a.Rol != "organizador" || e.OrganizadorID != a.ID {
		return nil, rechazar(Prohibido, "el evento pertenece a otro organizador")
	}
	inscripciones, err := q.Inscripciones(id)
	if err != nil {
		return nil, err
	}
	lista := []InscripcionVista{}
	for _, i := range inscripciones {
		u, err := q.Usuario(i.JugadorID)
		if err != nil {
			return nil, err
		}
		v := InscripcionVista{Inscripcion: i, Jugador: JugadorVista{u.ID, u.Nombre}}
		p, err := q.UltimoPago(i.ID)
		if err == nil {
			v.UltimoPago = &p
		} else if !errors.Is(err, ErrNoExiste) {
			return nil, err
		}
		lista = append(lista, v)
	}
	return lista, nil
}
func (s *Servicio) CambiarEstado(ctx context.Context, id uint, c CambioEstado, a Actor) (modelo.Inscripcion, error) {
	if !estados[c.Estado] {
		return modelo.Inscripcion{}, rechazar(Regla, "estado fuera de la lista")
	}
	var i modelo.Inscripcion
	err := s.Almacen.Transaccion(ctx, func(tx Operacion) error {
		var err error
		i, err = tx.Inscripcion(id)
		if err != nil {
			return err
		}
		// Todos los cambios de cupos bloquean el evento antes de la inscripcion.
		e, err := tx.EventoBloqueado(i.EventoID)
		if err != nil {
			return err
		}
		i, err = tx.InscripcionBloqueada(id)
		if err != nil {
			return err
		}
		n, err := tx.Confirmadas(e.ID)
		if err != nil {
			return err
		}
		ahora := s.reloj()
		if err := ValidarCambio(i, e, a, c, n, ahora); err != nil {
			return err
		}
		if i.Estado == "reservada" && c.Estado == "pago_por_verificar" {
			// Hito 3: si ya pagó con tarjeta (o el cobro está en curso), no
			// se registra además una transferencia.
			activas, err := tx.SolicitudesActivas(i.ID)
			if err != nil {
				return err
			}
			if activas > 0 {
				return rechazar(Conflicto, "esta inscripción ya tiene un pago con tarjeta pendiente o aprobado")
			}
			// Cambio del cliente: ni con un pago en efectivo por confirmar.
			if pc, ok := tx.(PorConfirmar); ok {
				locales, err := pc.PagosLocalesActivos(i.ID, ahora)
				if err != nil {
					return err
				}
				if locales > 0 {
					return rechazar(Conflicto, "esta inscripción ya tiene un pago por confirmar")
				}
			}
			p := modelo.Pago{InscripcionID: i.ID, Monto: e.Precio, Banco: c.Banco, Referencia: c.Referencia, Creado: ahora}
			if err := tx.CrearPago(&p); err != nil {
				return err
			}
		}
		if i.Estado == "pago_por_verificar" && c.Estado == "confirmada" {
			p, err := tx.UltimoPago(i.ID)
			if err != nil {
				return err
			}
			if err := tx.VerificarPago(p.ID); err != nil {
				return err
			}
		}
		// Criterio 9: al cancelar, el pago por confirmar (en efectivo o con
		// tarjeta pendiente) se anula en la misma transacción.
		if c.Estado == "cancelada" {
			if pc, ok := tx.(PorConfirmar); ok {
				if err := pc.AnularPorConfirmar(i.ID, ahora); err != nil {
					return err
				}
			}
		}
		i.Estado = c.Estado
		return tx.GuardarEstado(i)
	})
	if err != nil {
		return i, err
	}
	// Después de guardar: Transaccion ya hizo COMMIT, así que no se avisa de
	// algo que no quedó en la base (si la regla o GuardarEstado fallan, err
	// no es nil y se sale arriba). Se le avisa al dueño de la inscripción,
	// el jugador que la creó con su token (JugadorID), y a nadie más.
	if s.avisos != nil {
		s.avisos.Enviar(i.JugadorID, Aviso{Tipo: "estado_cambiado", ID: i.ID, Estado: i.Estado})
	}
	return i, nil
}
