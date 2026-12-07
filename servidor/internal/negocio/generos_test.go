package negocio

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// Categoría por género: masculino, femenino o mixto. Lo que no está en la
// lista se rechaza antes de tocar la base (por eso el servicio va sin Almacen).
func TestGenerosSonLosTres(t *testing.T) {
	if got := Generos(); !slices.Equal(got, []string{"femenino", "masculino", "mixto"}) {
		t.Fatalf("Generos() = %v", got)
	}
	if !generos[GeneroPorDefecto] {
		t.Fatal("la categoría por defecto tiene que estar en la lista")
	}
}

func TestFiltroConGeneroFueraDeLista(t *testing.T) {
	s := &Servicio{}
	_, err := s.ListarEventos(context.Background(), Filtro{Genero: "juvenil"})
	var e *Error
	if !errors.As(err, &e) || e.Tipo != Regla {
		t.Fatalf("se esperaba un rechazo por regla, llegó %v", err)
	}
}

func TestCrearEventoConGeneroFueraDeLista(t *testing.T) {
	ahora := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	s := &Servicio{Ahora: func() time.Time { return ahora }}
	c := CrearEvento{Titulo: "Fútbol de los martes", Deporte: "futbol", Nivel: "casual", Genero: "juvenil",
		Inicio: ahora.Add(48 * time.Hour), Cupos: 10, SedeID: 3}
	_, err := s.CrearEvento(context.Background(), c, Actor{ID: 1, Rol: "organizador"})
	var e *Error
	if !errors.As(err, &e) || e.Tipo != Regla {
		t.Fatalf("se esperaba un rechazo por regla, llegó %v", err)
	}
}
