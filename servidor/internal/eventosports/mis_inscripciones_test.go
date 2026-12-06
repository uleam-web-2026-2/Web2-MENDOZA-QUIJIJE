package eventosports

import (
	"encoding/json"
	"eventosports/internal/negocio"
	"testing"
)

// GET /inscripciones con la base de verdad: cada jugador ve solo las suyas,
// con su evento; el organizador no tiene inscripciones propias (403).
func TestIntegracionMisInscripciones(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorDB(db)
	tokenAna := login(t, h, "ana", "ana-2026")
	tokenEva := login(t, h, "eva", "eva-2026")
	tokenLuis := login(t, h, "luis", "luis-2026")
	i := crearReserva(t, h, 25, tokenAna)

	r := llamar(h, "GET", "/inscripciones", "", tokenAna)
	esperar(t, r, 200)
	var mias []negocio.MiInscripcionVista
	if err := json.Unmarshal(r.Body.Bytes(), &mias); err != nil {
		t.Fatal(err)
	}
	if len(mias) != 1 || mias[0].ID != i.ID || mias[0].Estado != "reservada" || mias[0].Evento.ID != 25 || mias[0].Evento.Titulo != "Futbol de demostracion" {
		t.Fatalf("ana tenía que ver su inscripción %d al evento 25 y vio %+v", i.ID, mias)
	}

	// eva no ve la de ana: su lista está vacía (y es [], no null).
	r = llamar(h, "GET", "/inscripciones", "", tokenEva)
	esperar(t, r, 200)
	if r.Body.String() != "[]\n" {
		t.Fatalf("eva no tiene inscripciones y recibió %s", r.Body.String())
	}

	esperar(t, llamar(h, "GET", "/inscripciones", "", tokenLuis), 403)
}
