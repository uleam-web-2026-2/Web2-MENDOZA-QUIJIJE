package eventosports

import (
	"context"
	"errors"
	"eventosports/internal/negocio"
	"eventosports/internal/sesion"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
)

// enrutadorConSalud arma el mismo enrutador de main.go con una base falsa
// que responde (o no) al ping.
func enrutadorConSalud(vivo func(context.Context) error) http.Handler {
	r := chi.NewRouter()
	(&Manejador{Servicio: &negocio.Servicio{}, Sesion: &sesion.Manejador{Tokens: tokensDePrueba}, Vivo: vivo}).Rutas(r, tokensDePrueba)
	return r
}

func TestSaludRespondeSinToken(t *testing.T) {
	r := llamar(enrutadorConSalud(func(context.Context) error { return nil }), "GET", "/salud", "", "")
	esperar(t, r, http.StatusOK)
	if r.Body.String() != "{\"estado\":\"ok\"}\n" {
		t.Fatalf("cuerpo inesperado: %s", r.Body.String())
	}
}

func TestSaludSinBaseResponde503(t *testing.T) {
	caida := func(context.Context) error { return errors.New("connection refused") }
	r := llamar(enrutadorConSalud(caida), "GET", "/salud", "", "")
	esperar(t, r, http.StatusServiceUnavailable)
}

func TestSaludSoloAceptaGET(t *testing.T) {
	esperar(t, llamar(enrutadorConSalud(nil), "POST", "/salud", "", ""), http.StatusMethodNotAllowed)
}
