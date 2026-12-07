package eventosports

// Hito 3 · IA (guía 2, paso 2.1, adaptado): POST /eventos/interpretar
// convierte una frase en el filtro del buscador. Va dentro del grupo del
// guardia, y el límite por hora va DESPUÉS de Autenticar: cuenta por usuario
// del token, no por IP.

import (
	"errors"
	"eventosports/internal/asistente"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/httprate"
)

// limitePorUsuario deja pasar n llamadas por hora a cada usuario; la
// siguiente responde 429 con el mensaje de la app.
func limitePorUsuario(n int) func(http.Handler) http.Handler {
	return httprate.Limit(n, time.Hour,
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
			return strconv.FormatUint(uint64(actor(r).ID), 10), nil
		}),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			responderError(w, http.StatusTooManyRequests,
				"Usó el asistente muchas veces en la última hora. Puede seguir usando los filtros a mano.")
		}))
}

func (m *Manejador) interpretar(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Texto string `json:"texto"`
	}
	if !leerJSON(w, r, &pedido) {
		return
	}
	inicio := time.Now()
	sug, err := m.Asistente.Interpretar(r.Context(), pedido.Texto, inicio)
	// Al registro van el usuario, el tiempo y el resultado; la frase no.
	slog.Info("ia", "usuario", actor(r).ID, "ms", time.Since(inicio).Milliseconds(), "resultado", resultadoIA(err))
	switch {
	case err == nil:
		responder(w, http.StatusOK, sug)
	case errors.Is(err, asistente.ErrFraseInvalida):
		responderError(w, http.StatusUnprocessableEntity, "Escriba qué evento busca, en menos de 300 letras.")
	case errors.Is(err, asistente.ErrNoEntendio):
		responderError(w, http.StatusUnprocessableEntity,
			"No entendimos la frase. Pruebe con algo como «fútbol casual el sábado en Manta», o use los filtros.")
	case errors.Is(err, asistente.ErrNoDisponible):
		slog.Warn("ia no disponible", "detalle", err.Error()) // el detalle, al registro
		responderError(w, http.StatusServiceUnavailable,
			"El asistente no está disponible en este momento. Puede usar los filtros a mano.")
	default:
		responderError(w, http.StatusInternalServerError, "error interno")
	}
}

func resultadoIA(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
