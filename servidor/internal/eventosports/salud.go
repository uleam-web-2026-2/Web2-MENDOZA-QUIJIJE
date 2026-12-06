package eventosports

import (
	"context"
	"net/http"
	"time"
)

// salud atiende GET /salud, pública. La piden Render (Health Check Path) y
// el programa de revisión del hito 3 (criterio 1.2) para saber si la API
// está viva. Responde 200 solo si la base también contesta: una API que no
// llega a su base no sirve, aunque el programa siga arriba.
func (m *Manejador) salud(w http.ResponseWriter, r *http.Request) {
	if m.Vivo != nil {
		// Neon duerme la base cuando no se usa; despertarla tarda menos de
		// un segundo. Tres segundos alcanzan y no dejan colgado al que pregunta.
		ctx, cancelar := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancelar()
		if err := m.Vivo(ctx); err != nil {
			responderError(w, http.StatusServiceUnavailable, "la base de datos no responde")
			return
		}
	}
	responder(w, http.StatusOK, map[string]string{"estado": "ok"})
}
