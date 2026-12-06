package negocio

import (
	"context"
	"eventosports/internal/modelo"
	"testing"
	"time"
)

// Al crear una inscripción, el servicio le avisa al organizador dueño del
// evento, y a nadie más. (En el reto del taller 13 el aviso iba a todos los
// organizadores; en el hito 3 se corrigió.)

func (o *operacionFalsa) Activas(uint, uint) (int64, error) { return 0, nil }
func (o *operacionFalsa) CrearInscripcion(i *modelo.Inscripcion) error {
	i.ID = 9
	o.ins = *i
	return nil
}

func TestCrearInscripcionAvisaSoloAlOrganizadorDelEvento(t *testing.T) {
	s, op, av := servicioConAvisos("reservada")
	ana := Actor{ID: 1, Rol: "jugador"}
	nueva, err := s.CrearInscripcion(context.Background(), 25, ana)
	if err != nil {
		t.Fatal(err)
	}
	if len(av.quien) != 1 || av.quien[0] != op.ev.OrganizadorID {
		t.Fatalf("se esperaba un aviso solo para luis (id %d), el dueño del evento, y se avisó a %v", op.ev.OrganizadorID, av.quien)
	}
	if av.avisos[0] != (Aviso{Tipo: "inscripcion_nueva", ID: nueva.ID, Estado: "reservada", EventoID: 25}) {
		t.Fatalf("el aviso tiene que traer tipo, id, estado y evento: %+v", av.avisos[0])
	}
}

func TestInscripcionRechazadaNoAvisa(t *testing.T) {
	s, op, av := servicioConAvisos("reservada")
	op.ev.Inicio = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC) // el evento ya empezó
	if _, err := s.CrearInscripcion(context.Background(), 25, Actor{ID: 1, Rol: "jugador"}); err == nil {
		t.Fatal("inscribirse a un evento que ya empezó tenía que fallar")
	}
	if len(av.quien) != 0 {
		t.Fatalf("no se creó nada y se avisó a %v", av.quien)
	}
}
