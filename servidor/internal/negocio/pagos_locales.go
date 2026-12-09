package negocio

// Cambio del cliente · pagos que confirma el organizador a mano, dentro de
// la API principal (no en pagos/). DeUna (criterios 1 a 7): el jugador ve la
// referencia, transfiere desde su celular y el organizador confirma con el
// número de comprobante; si nadie confirma en 24 horas, se vence. Criterio 8: en efectivo en el local, sin
// comprobante; si nadie lo confirma en 2 horas, se vence. Criterio 9: si la
// inscripción se cancela con el pago por confirmar, ese pago se anula y una
// confirmación posterior responde 409.
//
// El vencimiento no necesita un proceso aparte: un pago por_confirmar cuya
// hora Vence ya pasó según el reloj del servicio (Servicio.Ahora) cuenta como
// vencido. Así la prueba lo comprueba moviendo el reloj, sin esperar.

import (
	"context"
	"crypto/rand"
	"errors"
	"eventosports/internal/modelo"
	"strings"
	"time"
)

// Medios de pago que confirma el organizador.
const (
	MedioDeuna    = "deuna"
	MedioEfectivo = "efectivo"
)

// Estados de un pago local (no de la inscripción).
const (
	LocalPorConfirmar = "por_confirmar"
	LocalConfirmado   = "confirmado"
	LocalVencido      = "vencido"
	LocalAnulado      = "anulado"
)

// PagoAnulado: la solicitud con tarjeta de una inscripción que se canceló
// mientras el cobro estaba pendiente.
const PagoAnulado = "anulado"

// plazos dice cuánto espera cada medio a que el organizador confirme.
var plazos = map[string]time.Duration{
	MedioDeuna:    24 * time.Hour,
	MedioEfectivo: 2 * time.Hour,
}

// PedidoPagoLocal es el cuerpo de POST /inscripciones/{id}/pago-local.
type PedidoPagoLocal struct {
	Medio string `json:"medio"`
}

// ConfirmacionPago es el cuerpo de POST /inscripciones/{id}/pago-local/confirmacion.
type ConfirmacionPago struct {
	Comprobante string `json:"comprobante"`
}

// OperacionLocal es lo que el pago local necesita dentro de la transacción.
type OperacionLocal interface {
	CrearPagoLocal(*modelo.PagoLocal) error
	// UltimoPagoLocalBloqueado: el pago local más nuevo de la inscripción,
	// con FOR UPDATE.
	UltimoPagoLocalBloqueado(inscripcionID uint) (modelo.PagoLocal, error)
	GuardarPagoLocal(modelo.PagoLocal) error
	PorConfirmar
}

// PorConfirmar lo usa también CambiarEstado (cancelar) y el registro de una
// transferencia. Un doble de prueba que no lo tenga sigue funcionando.
type PorConfirmar interface {
	// PagosLocalesActivos cuenta los pagos locales confirmados o por
	// confirmar que todavía no vencieron a la hora ahora.
	PagosLocalesActivos(inscripcionID uint, ahora time.Time) (int64, error)
	// AnularPorConfirmar anula el pago local por confirmar y la solicitud con
	// tarjeta pendiente de la inscripción (criterio 9).
	AnularPorConfirmar(inscripcionID uint, ahora time.Time) error
}

// EstadoAl devuelve el estado del pago a esa hora: uno por confirmar cuyo
// plazo ya pasó está vencido aunque la fila todavía no lo diga.
func EstadoAl(p modelo.PagoLocal, ahora time.Time) string {
	if p.Estado == LocalPorConfirmar && !ahora.Before(p.Vence) {
		return LocalVencido
	}
	return p.Estado
}

// referencia: única y fácil de dictar en el local.
func referencia() string { return "ES-" + rand.Text()[:10] }

// PagarLocal crea el pago por confirmar. La inscripción no cambia de estado.
func (s *Servicio) PagarLocal(ctx context.Context, id uint, p PedidoPagoLocal, a Actor) (modelo.PagoLocal, error) {
	var pago modelo.PagoLocal
	if a.Rol != "jugador" {
		return pago, rechazar(Prohibido, "solo el jugador paga su inscripción")
	}
	medio := strings.ToLower(strings.TrimSpace(p.Medio))
	plazo, ok := plazos[medio]
	if !ok {
		return pago, rechazar(Invalido, "medio de pago desconocido: use deuna o efectivo")
	}
	if s.cobros == nil {
		return pago, errors.New("pagos sin conectar")
	}
	err := s.cobros.TransaccionCobro(ctx, func(tx OperacionCobro) error {
		i, err := tx.Inscripcion(id)
		if err != nil {
			return err
		}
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
		ahora := s.reloj()
		if err := sePuedePagar(tx, i, e, ahora); err != nil {
			return err
		}
		anterior, err := tx.UltimoPagoLocalBloqueado(i.ID)
		switch {
		case errors.Is(err, ErrNoExiste):
		case err != nil:
			return err
		case anterior.Estado == LocalPorConfirmar && EstadoAl(anterior, ahora) == LocalVencido:
			// Criterio 6 y 8: el vencido deja la inscripción libre; se anota.
			anterior.Estado, anterior.Resuelto = LocalVencido, &ahora
			if err := tx.GuardarPagoLocal(anterior); err != nil {
				return err
			}
		}
		pago = modelo.PagoLocal{InscripcionID: i.ID, Medio: medio, Referencia: referencia(), Monto: centavos(e.Precio), Estado: LocalPorConfirmar, Creado: ahora, Vence: ahora.Add(plazo)}
		return tx.CrearPagoLocal(&pago)
	})
	return pago, err
}

// sePuedePagar: las reglas comunes a todos los medios. Criterio 4: una
// inscripción ya pagada, por cualquier medio, no se vuelve a pagar.
func sePuedePagar(tx OperacionCobro, i modelo.Inscripcion, e modelo.Evento, ahora time.Time) error {
	switch i.Estado {
	case "reservada":
	case "confirmada":
		return rechazar(Conflicto, "esta inscripción ya está pagada")
	case "pago_por_verificar":
		return rechazar(Conflicto, "esta inscripción ya tiene una transferencia por verificar")
	default:
		return rechazar(Regla, "solo se paga una inscripción reservada; esta está "+i.Estado)
	}
	if e.Precio <= 0 {
		return rechazar(Conflicto, "el evento es gratuito: se confirma directamente")
	}
	if !e.Inicio.After(ahora) {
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
	locales, err := tx.PagosLocalesActivos(i.ID, ahora)
	if err != nil {
		return err
	}
	if activas+locales > 0 {
		return rechazar(Conflicto, "esta inscripción ya tiene un pago por confirmar, pendiente o aprobado")
	}
	return nil
}

// ConfirmarPagoLocal: solo el organizador del evento confirma, y la
// inscripción pasa a confirmada, como con tarjeta. DeUna se confirma con el
// número de comprobante (criterio 2); el pago en efectivo no lleva
// comprobante. Vencido, anulado o ya confirmado: 409.
func (s *Servicio) ConfirmarPagoLocal(ctx context.Context, id uint, c ConfirmacionPago, a Actor) (modelo.PagoLocal, error) {
	var pago modelo.PagoLocal
	if a.Rol != "organizador" {
		return pago, rechazar(Prohibido, "solo el organizador del evento confirma el pago")
	}
	if s.cobros == nil {
		return pago, errors.New("pagos sin conectar")
	}
	var i modelo.Inscripcion
	var e modelo.Evento
	err := s.cobros.TransaccionCobro(ctx, func(tx OperacionCobro) error {
		var err error
		if i, err = tx.Inscripcion(id); err != nil {
			return err
		}
		if e, err = tx.EventoBloqueado(i.EventoID); err != nil {
			return err
		}
		if i, err = tx.InscripcionBloqueada(id); err != nil {
			return err
		}
		if e.OrganizadorID != a.ID {
			return rechazar(Prohibido, "el evento pertenece a otro organizador")
		}
		if pago, err = tx.UltimoPagoLocalBloqueado(i.ID); err != nil {
			return err
		}
		ahora := s.reloj()
		switch EstadoAl(pago, ahora) {
		case LocalAnulado:
			return rechazar(Conflicto, "el pago se anuló: la inscripción está "+i.Estado)
		case LocalVencido:
			return rechazar(Conflicto, "el pago se venció sin confirmar")
		case LocalConfirmado:
			return rechazar(Conflicto, "el pago ya estaba confirmado")
		}
		if i.Estado != "reservada" {
			return rechazar(Conflicto, "la inscripción está "+i.Estado)
		}
		comprobante := ""
		if pago.Medio == MedioDeuna {
			if comprobante = strings.TrimSpace(c.Comprobante); comprobante == "" {
				return rechazar(Regla, "falta el número de comprobante de DeUna")
			}
		}
		confirmadas, err := tx.Confirmadas(e.ID)
		if err != nil {
			return err
		}
		if int64(e.Cupos) <= confirmadas {
			return rechazar(Conflicto, "no quedan cupos")
		}
		pago.Estado, pago.Resuelto, pago.Comprobante = LocalConfirmado, &ahora, comprobante
		if err := tx.GuardarPagoLocal(pago); err != nil {
			return err
		}
		i.Estado = "confirmada"
		return tx.GuardarEstado(i)
	})
	if err != nil {
		return pago, err
	}
	// Después del COMMIT, el mismo aviso que con tarjeta.
	if s.avisos != nil {
		s.avisos.Enviar(i.JugadorID, Aviso{Tipo: "pago_aprobado", ID: i.ID, Estado: i.Estado})
		s.avisos.Enviar(e.OrganizadorID, Aviso{Tipo: "pago_aprobado", ID: i.ID, Estado: i.Estado, EventoID: e.ID})
	}
	return pago, nil
}

// VerPagoLocal: el último pago local, al jugador dueño o al organizador del
// evento, con el estado que tiene a esta hora.
func (s *Servicio) VerPagoLocal(ctx context.Context, id uint, a Actor) (modelo.PagoLocal, error) {
	if _, err := s.VerInscripcion(ctx, id, a); err != nil {
		return modelo.PagoLocal{}, err
	}
	if s.cobros == nil {
		return modelo.PagoLocal{}, errors.New("pagos sin conectar")
	}
	p, err := s.cobros.UltimoPagoLocal(ctx, id)
	p.Estado = EstadoAl(p, s.reloj())
	return p, err
}
