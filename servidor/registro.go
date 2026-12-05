package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// registrarPeticiones anota cada petición con slog: método, ruta, estado,
// duración e IP. Reemplaza a middleware.Logger, que escribía la URL completa
// y con ella el ?token= de GET /ws: cualquiera con acceso a los registros
// (los de Render, por ejemplo) habría podido usar ese token durante 1 hora.
// Solo se guarda r.URL.Path; nunca la consulta, las cabeceras (Authorization)
// ni el cuerpo (la clave del login).
func registrarPeticiones(registro *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			inicio := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			estado := ww.Status()
			if estado == 0 {
				estado = http.StatusOK // el manejador no llamó a WriteHeader
			}
			registro.Info("peticion",
				"metodo", r.Method,
				"ruta", r.URL.Path,
				"estado", estado,
				"duracion_ms", time.Since(inicio).Milliseconds(),
				"ip", middleware.GetClientIP(r.Context()),
			)
		})
	}
}
