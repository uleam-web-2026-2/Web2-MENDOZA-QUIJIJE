package negocio

// Hito 3 · pagos con tarjeta (Guía 1). La API no llama a pagos por HTTP:
// Pagar guarda la solicitud y deja el mensaje cobro_pedido en la cola, en la
// misma transacción, y responde 202 sin esperar. Pagos cobra y contesta con
// cobro_resuelto; ResolverPago lo atiende y, si se aprobó, confirma la
// inscripción (confirmada es el estado de pagado de EventoSports).

import (
	"context"
	"crypto/rand"
	"errors"
	"eventosports/internal/modelo"
	"math"
	"regexp"
	"strings"
	"time"
)

// Los temas de la cola: el mismo texto en la API y en pagos.
const (
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

// Estados de una solicitud de pago (no de la inscripción).
const (
	PagoPendiente = "pendiente"
	PagoAprobado  = "aprobado"
	PagoRechazado = "rechazado"
)

// Las dos tarjetas de prueba del curso. Ninguna otra entra: así una tarjeta
// real que alguien escriba por error no llega a la base ni a la cola.
const (
	TarjetaAprobada  = "4242424242424242"
	TarjetaRechazada = "4000000000000002"
)

// PedidoCobro es el mensaje cobro_pedido (API → pagos). Son los campos de
// la parte 4 de la hoja, ni más ni menos.
type PedidoCobro struct {
	Clave         string `json:"clave"`
	InscripcionID uint   `json:"inscripcion_id"`
	JugadorID     uint   `json:"jugador_id"`
	Monto         int    `json:"monto"` // centavos
	Cupon         string `json:"cupon"`
	Tarjeta       string `json:"tarjeta"`
}

// CobroResuelto es el mensaje cobro_resuelto (pagos → API).
type CobroResuelto struct {
	Clave         string `json:"clave"`
	InscripcionID uint   `json:"inscripcion_id"`
	Estado        string `json:"estado"` // aprobado | rechazado
	Monto         int    `json:"monto"`
	Cupon         string `json:"cupon"`
	MontoCobrado  int    `json:"monto_cobrado"`
	Motivo        string `json:"motivo"`
}

// PedidoPago es el cuerpo de POST /inscripciones/{id}/pago.
type PedidoPago struct {
	Tarjeta string `json:"tarjeta"`
	Cupon   string `json:"cupon"`
}

// OperacionCobro es lo que el pago necesita dentro de una transacción:
// lo de siempre (la inscripción, el evento bloqueado) más la solicitud y la
// cola.
type OperacionCobro interface {
	Operacion
	// Cambio del cliente: los pagos que confirma el organizador.
	OperacionLocal
	// PedirCobro guarda la solicitud y el mensaje cobro_pedido juntos.
	PedirCobro(*modelo.SolicitudPago, PedidoCobro) error
	SolicitudBloqueada(clave string) (modelo.SolicitudPago, error)
	// ResolverSolicitud cambia la solicitud solo si seguía pendiente; dice
	// si cambió algo (un mensaje repetido ya no la encuentra pendiente).
	ResolverSolicitud(modelo.SolicitudPago) (bool, error)
	// CompletarEmbudo anota cuándo el usuario completó la operación con el
	// cupón, solo la primera vez.
	CompletarEmbudo(usuarioID uint, cuando time.Time) error
}

// Cobros es el almacén de los pagos con tarjeta.
type Cobros interface {
	TransaccionCobro(context.Context, func(OperacionCobro) error) error
	UltimaSolicitud(ctx context.Context, inscripcionID uint) (modelo.SolicitudPago, error)
	UltimoPagoLocal(ctx context.Context, inscripcionID uint) (modelo.PagoLocal, error)
}

// CobrarCon conecta los pagos con tarjeta. Sin llamarla, Pagar responde 500.
func (s *Servicio) CobrarCon(c Cobros) { s.cobros = c }

var patronCupon = regexp.MustCompile(`^[A-Z0-9]{3,30}$`)

// centavos pasa el precio del evento (numeric(8,2)) a un entero.
func centavos(precio float64) int { return int(math.Round(precio * 100)) }

// Pagar crea la solicitud pendiente y deja el pedido en la cola. No espera a
// pagos: la respuesta es 202 con estado pendiente.
func (s *Servicio) Pagar(ctx context.Context, id uint, p PedidoPago, a Actor) (modelo.SolicitudPago, error) {
	var sol modelo.SolicitudPago
	if a.Rol != "jugador" {
		return sol, rechazar(Prohibido, "solo el jugador paga su inscripción")
	}
	tarjeta := strings.NewReplacer(" ", "", "-", "").Replace(p.Tarjeta)
	if tarjeta == "" {
		return sol, rechazar(Invalido, "falta la tarjeta")
	}
	if tarjeta != TarjetaAprobada && tarjeta != TarjetaRechazada {
		return sol, rechazar(Regla, "es un pago de prueba: use 4242 4242 4242 4242 o 4000 0000 0000 0002")
	}
	cupon := strings.ToUpper(strings.TrimSpace(p.Cupon))
	if cupon != "" && !patronCupon.MatchString(cupon) {
		return sol, rechazar(Invalido, "el cupón lleva de 3 a 30 letras y números")
	}
	if s.cobros == nil {
		return sol, errors.New("pagos sin conectar")
	}
	err := s.cobros.TransaccionCobro(ctx, func(tx OperacionCobro) error {
		i, err := tx.Inscripcion(id)
		if err != nil {
			return err
		}
		// El mismo orden de bloqueo que CambiarEstado: evento, inscripción.
		e, err := tx.EventoBloqueado(i.EventoID)
		if err != nil {
			return err
		}
		if i, err = tx.InscripcionBloqueada(id); err != nil {
			return err
		}
		if i.JugadorID != a.ID {
			return rechazar(Prohibido, "esta inscripción no es tuya")
		}
		if i.Estado != "reservada" {
			return rechazar(Regla, "solo se paga una inscripción reservada; esta está "+i.Estado)
		}
		if e.Precio <= 0 {
			return rechazar(Conflicto, "el evento es gratuito: se confirma directamente")
		}
		if !e.Inicio.After(s.reloj()) {
			return rechazar(Conflicto, "el evento ya empezo")
		}
		confirmadas, err := tx.Confirmadas(e.ID)
		if err != nil {
			return err
		}
		if int64(e.Cupos) <= confirmadas {
			return rechazar(Conflicto, "no quedan cupos")
		}
		activas, err := tx.SolicitudesActivas(i.ID)
		if err != nil {
			return err
		}
		if activas > 0 {
			return rechazar(Conflicto, "esta inscripción ya tiene un pago pendiente o aprobado")
		}
		// Cambio del cliente: tampoco con un pago en efectivo por confirmar.
		locales, err := tx.PagosLocalesActivos(i.ID, s.reloj())
		if err != nil {
			return err
		}
		if locales > 0 {
			return rechazar(Conflicto, "esta inscripción ya tiene un pago por confirmar")
		}
		sol = modelo.SolicitudPago{
			InscripcionID: i.ID,
			Clave:         rand.Text(), // la clave de idempotencia: nueva en cada pago
			Monto:         centavos(e.Precio),
			Cupon:         cupon,
			TarjetaFinal:  tarjeta[len(tarjeta)-4:],
			Estado:        PagoPendiente,
			Creado:        s.reloj(),
		}
		return tx.PedirCobro(&sol, PedidoCobro{Clave: sol.Clave, InscripcionID: i.ID, JugadorID: i.JugadorID, Monto: sol.Monto, Cupon: cupon, Tarjeta: tarjeta})
	})
	return sol, err
}

// VerPago devuelve la última solicitud de la inscripción, al jugador dueño o
// al organizador del evento. Sirve si el aviso del WebSocket no llegó.
func (s *Servicio) VerPago(ctx context.Context, id uint, a Actor) (modelo.SolicitudPago, error) {
	if _, err := s.VerInscripcion(ctx, id, a); err != nil {
		return modelo.SolicitudPago{}, err
	}
	if s.cobros == nil {
		return modelo.SolicitudPago{}, errors.New("pagos sin conectar")
	}
	return s.cobros.UltimaSolicitud(ctx, id)
}

// ResolverPago atiende cobro_resuelto. Un mensaje repetido no cambia nada ni
// vuelve a avisar: la solicitud ya no está pendiente. Si se aprobó, la
// inscripción pasa a confirmada (si sigue reservada o con transferencia por
// verificar y quedan cupos) y, si se usó un cupón, se completa el embudo.
func (s *Servicio) ResolverPago(ctx context.Context, m CobroResuelto) error {
	if m.Clave == "" || (m.Estado != PagoAprobado && m.Estado != PagoRechazado) {
		return rechazar(Invalido, "cobro_resuelto sin clave o con un estado que no existe")
	}
	if s.cobros == nil {
		return errors.New("pagos sin conectar")
	}
	var i modelo.Inscripcion
	var e modelo.Evento
	var cambio, confirmo bool
	motivo := m.Motivo
	err := s.cobros.TransaccionCobro(ctx, func(tx OperacionCobro) error {
		sol, err := tx.SolicitudBloqueada(m.Clave)
		if err != nil {
			return err
		}
		if sol.Estado == PagoAnulado {
			// Criterio 9: la inscripción se canceló con el cobro pendiente.
			return rechazar(Conflicto, "el pago se anuló porque la inscripción se canceló")
		}
		if sol.Estado != PagoPendiente {
			return nil // repetido: ya se resolvió
		}
		if i, err = tx.Inscripcion(sol.InscripcionID); err != nil {
			return err
		}
		if e, err = tx.EventoBloqueado(i.EventoID); err != nil {
			return err
		}
		if i, err = tx.InscripcionBloqueada(i.ID); err != nil {
			return err
		}
		ahora := s.reloj()
		if m.Estado == PagoAprobado {
			switch i.Estado {
			case "reservada", "pago_por_verificar":
				confirmadas, err := tx.Confirmadas(e.ID)
				if err != nil {
					return err
				}
				if int64(e.Cupos) > confirmadas {
					i.Estado = "confirmada"
					if err := tx.GuardarEstado(i); err != nil {
						return err
					}
					confirmo = true
				} else {
					motivo = "se cobró, pero ya no quedaban cupos: el organizador debe devolver el pago"
				}
			default:
				motivo = "se cobró con la inscripción " + i.Estado + ": el organizador debe devolver el pago"
			}
			if m.Cupon != "" {
				if err := tx.CompletarEmbudo(i.JugadorID, ahora); err != nil {
					return err
				}
			}
		}
		sol.Estado, sol.MontoCobrado, sol.Motivo, sol.Resuelto = m.Estado, m.MontoCobrado, motivo, &ahora
		cambio, err = tx.ResolverSolicitud(sol)
		return err
	})
	if err != nil || !cambio {
		return err
	}
	// Después del COMMIT. Al jugador, siempre; al organizador del evento,
	// solo si su inscripción quedó pagada.
	if s.avisos != nil {
		tipo := "pago_" + m.Estado // pago_aprobado | pago_rechazado
		s.avisos.Enviar(i.JugadorID, Aviso{Tipo: tipo, ID: i.ID, Estado: i.Estado, Motivo: motivo})
		if confirmo {
			s.avisos.Enviar(e.OrganizadorID, Aviso{Tipo: tipo, ID: i.ID, Estado: i.Estado, EventoID: e.ID})
		}
	}
	return nil
}
