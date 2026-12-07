package eventosports

import (
	"context"
	"encoding/json"
	"errors"
	"eventosports/internal/negocio"
	"log/slog"
	"net/http"
)

// pagar: POST /inscripciones/{id}/pago. 202 Accepted: recibido, todavía no
// cobrado. El resultado llega después por el WebSocket (pago_aprobado o
// pago_rechazado) o con GET /inscripciones/{id}/pago.
func (m *Manejador) pagar(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	var p negocio.PedidoPago
	if !leerJSON(w, r, &p) {
		return
	}
	v, err := m.Servicio.Pagar(r.Context(), id, p, actor(r))
	if !resultado(w, err) {
		responder(w, http.StatusAccepted, v)
	}
}

// verPago: GET /inscripciones/{id}/pago, el último pago con tarjeta.
func (m *Manejador) verPago(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	v, err := m.Servicio.VerPago(r.Context(), id, actor(r))
	if !resultado(w, err) {
		responder(w, 200, v)
	}
}

// pagarLocal: POST /inscripciones/{id}/pago-local (cambio del cliente). 201:
// el pago queda por confirmar con su referencia; la inscripción no cambia.
func (m *Manejador) pagarLocal(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	var p negocio.PedidoPagoLocal
	if !leerJSON(w, r, &p) {
		return
	}
	v, err := m.Servicio.PagarLocal(r.Context(), id, p, actor(r))
	if !resultado(w, err) {
		responder(w, http.StatusCreated, v)
	}
}

// verPagoLocal: GET /inscripciones/{id}/pago-local, el último, con su estado a esta hora.
func (m *Manejador) verPagoLocal(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	v, err := m.Servicio.VerPagoLocal(r.Context(), id, actor(r))
	if !resultado(w, err) {
		responder(w, 200, v)
	}
}

// confirmarPagoLocal: POST /inscripciones/{id}/pago-local/confirmacion, solo
// el organizador del evento. Vencido o anulado: 409.
func (m *Manejador) confirmarPagoLocal(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	var c negocio.ConfirmacionPago
	if !leerJSON(w, r, &c) {
		return
	}
	v, err := m.Servicio.ConfirmarPagoLocal(r.Context(), id, c, actor(r))
	if !resultado(w, err) {
		responder(w, 200, v)
	}
}

// AtenderCobros es la tercera puerta del servicio, que no es HTTP: recibe el
// cuerpo de cobro_resuelto desde la cola y llama a ResolverPago, igual que un
// manejador. Un mensaje roto, o de una solicitud que la API no conoce, se
// descarta con un aviso en el registro (reintentarlo no lo arregla); un error
// de la base se devuelve y el mensaje se reintenta en la siguiente vuelta.
func AtenderCobros(s *negocio.Servicio) func(context.Context, []byte) error {
	return func(ctx context.Context, cuerpo []byte) error {
		var m negocio.CobroResuelto
		if err := json.Unmarshal(cuerpo, &m); err != nil {
			slog.Warn("cobro_resuelto descartado", "motivo", "JSON roto")
			return nil
		}
		err := s.ResolverPago(ctx, m)
		var e *negocio.Error
		switch {
		case err == nil:
			slog.Info("cobro_resuelto", "inscripcion", m.InscripcionID, "estado", m.Estado, "monto_cobrado", m.MontoCobrado)
			return nil
		case errors.As(err, &e), errors.Is(err, negocio.ErrNoExiste):
			slog.Warn("cobro_resuelto descartado", "inscripcion", m.InscripcionID, "motivo", err.Error())
			return nil
		default:
			return err
		}
	}
}
