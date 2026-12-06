package configuracion

import (
	"strings"
	"testing"
)

func conLoMinimo(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://prueba")
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
}

// El modelo tiene que terminar antes que el servidor corte la conexión:
// si no, la persona no recibe el 503 con su mensaje.
func TestElModeloTerminaAntesQueElServidor(t *testing.T) {
	conLoMinimo(t)
	t.Setenv("LIMITE_IA_POR_HORA", "")
	c, err := Leer()
	if err != nil {
		t.Fatal(err)
	}
	if c.TiempoIA <= 0 || c.TiempoIA >= TiempoEscritura {
		t.Fatalf("TiempoIA %v tiene que ser menor que el WriteTimeout %v", c.TiempoIA, TiempoEscritura)
	}
	if c.LimiteIA != 20 {
		t.Fatalf("sin la variable, el límite tiene que ser 20 y es %d", c.LimiteIA)
	}
}

func TestLimiteIADe1A20(t *testing.T) {
	conLoMinimo(t)
	t.Setenv("LIMITE_IA_POR_HORA", "5")
	if c, err := Leer(); err != nil || c.LimiteIA != 5 {
		t.Fatalf("LIMITE_IA_POR_HORA=5: %d, %v", c.LimiteIA, err)
	}
	for _, malo := range []string{"0", "21", "veinte"} {
		t.Setenv("LIMITE_IA_POR_HORA", malo)
		if _, err := Leer(); err == nil {
			t.Errorf("LIMITE_IA_POR_HORA=%q tenía que dar error", malo)
		}
	}
}
