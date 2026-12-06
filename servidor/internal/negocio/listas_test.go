package negocio

import (
	"slices"
	"testing"
)

// Hito 3 · IA: el asistente usa estas listas. Tienen que salir siempre en
// el mismo orden (las instrucciones del modelo no cambian de una llamada a
// otra) y ser las mismas que acepta el filtro de GET /eventos.
func TestLasListasSonLasDelFiltroYEnOrden(t *testing.T) {
	if d := Deportes(); !slices.Equal(d, []string{"basquet", "futbol", "natacion", "padel", "tenis"}) {
		t.Fatalf("deportes: %v", d)
	}
	if n := Niveles(); !slices.Equal(n, []string{"amateur", "casual", "competitivo"}) {
		t.Fatalf("niveles: %v", n)
	}
	for _, d := range Deportes() {
		if !deportes[d] {
			t.Errorf("%q no lo acepta el filtro", d)
		}
	}
	for _, n := range Niveles() {
		if !niveles[n] {
			t.Errorf("%q no lo acepta el filtro", n)
		}
	}
}
