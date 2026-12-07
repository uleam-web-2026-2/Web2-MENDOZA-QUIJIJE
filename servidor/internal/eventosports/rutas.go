package eventosports

import (
	"eventosports/internal/sesion"
	"github.com/go-chi/chi/v5"
	"net/http"
)

// Rutas es la misma matriz de seguridad en main y en las pruebas.
func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	// Pública y sin token: la piden Render y el programa de revisión.
	r.Get("/salud", m.salud)
	r.Get("/eventos", m.listarEventos)
	// La consulta sigue siendo publica. Si se envia token, se valida para
	// incluir la inscripcion del jugador, como en el detalle del hito 1.
	r.With(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" {
				tokens.Autenticar(next).ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}).Get("/eventos/{id}", m.verEvento)
	// Pública, pero con límite: solo esta ruta, con r.With. Con r.Use, las
	// seis peticiones de Bruno chocarían con el tope.
	if m.LimiteLogin != nil {
		r.With(m.LimiteLogin).Post("/login", m.Sesion.Login)
	} else {
		r.Post("/login", m.Sesion.Login)
	}
	// Hito 3 · registro con el origen del embudo. Público y con su propio límite.
	if m.LimiteRegistro != nil {
		r.With(m.LimiteRegistro).Post("/registro", m.Sesion.Registrar)
	} else {
		r.Post("/registro", m.Sesion.Registrar)
	}
	// WebSocket de avisos: FUERA del grupo del guardia. Autenticar busca la
	// cabecera Authorization, que el navegador no deja poner en un
	// WebSocket; Conectar revisa el token de la dirección antes de Accept.
	if m.Avisos != nil {
		r.Get("/ws", m.Avisos.Conectar)
	}
	r.Group(func(r chi.Router) {
		r.Use(tokens.Autenticar)
		r.With(sesion.SoloRol(sesion.RolOrganizador)).Post("/eventos", m.crearEvento)
		// Las sedes, para el selector de «Crear evento». El jugador ve la
		// sede dentro de cada evento: no necesita la lista.
		r.With(sesion.SoloRol(sesion.RolOrganizador)).Get("/sedes", m.listarSedes)
		r.With(sesion.SoloRol(sesion.RolJugador)).Post("/eventos/{id}/inscripciones", m.crearInscripcion)
		r.With(sesion.SoloRol(sesion.RolOrganizador)).Get("/eventos/{id}/inscripciones", m.listarInscripciones)
		// Mis inscripciones: las del jugador del token, nunca las de otro.
		r.With(sesion.SoloRol(sesion.RolJugador)).Get("/inscripciones", m.misInscripciones)
		// Ambos roles pueden entrar; la transicion y la propiedad deciden el permiso.
		r.Patch("/inscripciones/{id}/estado", m.cambiarEstado)
		r.Get("/inscripciones/{id}", m.verInscripcion)
		// Hito 3 · pago con tarjeta: lo pide el jugador dueño (202, queda
		// pendiente en la cola); el estado lo ven él y el organizador.
		r.With(sesion.SoloRol(sesion.RolJugador)).Post("/inscripciones/{id}/pago", m.pagar)
		r.Get("/inscripciones/{id}/pago", m.verPago)
		// Cambio del cliente · pago en efectivo: lo crea el jugador dueño y
		// lo confirma el organizador del evento (el jugador recibe 403).
		r.With(sesion.SoloRol(sesion.RolJugador)).Post("/inscripciones/{id}/pago-local", m.pagarLocal)
		r.Get("/inscripciones/{id}/pago-local", m.verPagoLocal)
		r.With(sesion.SoloRol(sesion.RolOrganizador)).Post("/inscripciones/{id}/pago-local/confirmacion", m.confirmarPagoLocal)
		// Hito 3 · IA: cualquier rol con sesión; el límite cuenta por usuario.
		if m.Asistente != nil {
			r.With(limitePorUsuario(m.LimiteIA)).Post("/eventos/interpretar", m.interpretar)
		}
		// Hito 3 · reportes por GraphQL: solo organizador (sin token 401,
		// jugador 403); el resto de la API sigue siendo REST.
		if m.Reportes != nil {
			r.With(sesion.SoloRol(sesion.RolOrganizador)).Post("/graphql", m.Reportes.ServeHTTP)
		}
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { responderError(w, 404, "ruta no encontrada") })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) { responderError(w, 405, "metodo no permitido") })
}
