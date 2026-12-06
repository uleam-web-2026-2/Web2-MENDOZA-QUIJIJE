package asistente

// Paso 1.2 de la guía 2, adaptado a EventoSports: la frase se convierte en
// un filtro de búsqueda (deporte, nivel, ciudad, fecha), no en una reserva.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"eventosports/internal/negocio"
)

// modeloFalso responde lo que se le diga, o tarda, o falla. No usa la red.
type modeloFalso struct {
	respuesta string
	tarda     time.Duration
	err       error
	recibido  string
}

func (m *modeloFalso) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	m.recibido = instrucciones + "\n" + texto
	select {
	case <-time.After(m.tarda):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return m.respuesta, m.err
}

// Domingo 6 de diciembre de 2026, 10:00 en Ecuador: «el sábado» es el 12.
var domingo = time.Date(2026, 12, 6, 10, 0, 0, 0, hora)

func TestInterpretarUnaFraseBuena(t *testing.T) {
	m := &modeloFalso{respuesta: "```json\n" +
		`{"entendido": true, "deporte": "futbol", "nivel": "casual", "ciudad": "Manta", "fecha": "2026-12-12"}` + "\n```"}
	s, err := Nuevo(m, time.Second).Interpretar(context.Background(), "fútbol casual el sábado en Manta", domingo)
	if err != nil {
		t.Fatal(err)
	}
	if s != (Sugerencia{Deporte: "futbol", Nivel: "casual", Ciudad: "Manta", Fecha: "2026-12-12"}) {
		t.Fatalf("sugerencia: %+v", s)
	}
}

// Lo que la frase no dice queda vacío: ese campo no filtra.
func TestLoQueLaFraseNoDiceQuedaVacio(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": true, "deporte": "tenis", "nivel": "", "ciudad": "", "fecha": ""}`}
	s, err := Nuevo(m, time.Second).Interpretar(context.Background(), "quiero jugar tenis", domingo)
	if err != nil || s != (Sugerencia{Deporte: "tenis"}) {
		t.Fatalf("sugerencia %+v, err %v", s, err)
	}
}

// Lo que dice el modelo no se cree sin revisar: un deporte o un nivel que
// no están en estados.go, una fecha pasada o mal escrita no pasan.
func TestLoQueInventaElModeloNoPasa(t *testing.T) {
	casos := map[string]string{
		"no es JSON":                "Claro, aquí tiene sus eventos",
		"no entendió":               `{"entendido": false}`,
		"deporte fuera de la lista": `{"entendido": true, "deporte": "voley", "nivel": "", "ciudad": "", "fecha": ""}`,
		"nivel fuera de la lista":   `{"entendido": true, "deporte": "futbol", "nivel": "profesional", "ciudad": "", "fecha": ""}`,
		"fecha pasada":              `{"entendido": true, "deporte": "futbol", "nivel": "", "ciudad": "", "fecha": "2026-12-01"}`,
		"fecha sin formato":         `{"entendido": true, "deporte": "futbol", "nivel": "", "ciudad": "", "fecha": "sábado"}`,
		"ningún filtro":             `{"entendido": true, "deporte": "", "nivel": "", "ciudad": "", "fecha": ""}`,
	}
	for nombre, respuesta := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := Nuevo(&modeloFalso{respuesta: respuesta}, time.Second).Interpretar(context.Background(), "fútbol el sábado", domingo)
			if !errors.Is(err, ErrNoEntendio) {
				t.Fatalf("se esperaba ErrNoEntendio y llegó %v", err)
			}
		})
	}
}

// La ciudad no está en ninguna lista: tiene que estar en la frase. Si el
// modelo pone una que la persona no escribió, se deja vacía.
func TestLaCiudadQueNoEstaEnLaFraseNoSeInventa(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": true, "deporte": "futbol", "nivel": "", "ciudad": "Quito", "fecha": ""}`}
	s, err := Nuevo(m, time.Second).Interpretar(context.Background(), "fútbol el sábado", domingo)
	if err != nil || s != (Sugerencia{Deporte: "futbol"}) {
		t.Fatalf("sugerencia %+v, err %v", s, err)
	}
}

// A las 21:00 del domingo en Ecuador ya es lunes en UTC. «Hoy» se cuenta
// con la hora de Ecuador: el domingo 6 todavía no es una fecha pasada.
func TestHoySeCuentaConLaHoraDeEcuador(t *testing.T) {
	nocheEnUTC := time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC)
	m := &modeloFalso{respuesta: `{"entendido": true, "deporte": "padel", "nivel": "", "ciudad": "", "fecha": "2026-12-06"}`}
	s, err := Nuevo(m, time.Second).Interpretar(context.Background(), "pádel hoy", nocheEnUTC)
	if err != nil || s.Fecha != "2026-12-06" {
		t.Fatalf("sugerencia %+v, err %v", s, err)
	}
	if !strings.Contains(m.recibido, "domingo 2026-12-06 21:00") {
		t.Errorf("al modelo no le llegó la hora de Ecuador:\n%s", m.recibido)
	}
}

// Si el modelo tarda más que la espera, se corta: la respuesta llega a
// tiempo, con ErrNoDisponible.
func TestSiElModeloTardaSeCortaATiempo(t *testing.T) {
	m := &modeloFalso{tarda: 30 * time.Second}
	inicio := time.Now()
	_, err := Nuevo(m, 200*time.Millisecond).Interpretar(context.Background(), "fútbol el sábado", domingo)
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible y llegó %v", err)
	}
	if time.Since(inicio) > time.Second {
		t.Fatalf("tardó %v: el tiempo límite no cortó", time.Since(inicio))
	}
}

func TestSiElModeloFallaNoEstaDisponible(t *testing.T) {
	m := &modeloFalso{err: errors.New("401 clave no válida")}
	if _, err := Nuevo(m, time.Second).Interpretar(context.Background(), "fútbol el sábado", domingo); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("se esperaba ErrNoDisponible y llegó %v", err)
	}
}

// Una frase vacía o de más de 300 letras no llega al modelo.
func TestFraseVaciaOMuyLargaNoLlegaAlModelo(t *testing.T) {
	for _, frase := range []string{"   ", strings.Repeat("a", 301)} {
		m := &modeloFalso{respuesta: `{"entendido": true, "deporte": "futbol"}`}
		if _, err := Nuevo(m, time.Second).Interpretar(context.Background(), frase, domingo); !errors.Is(err, ErrFraseInvalida) {
			t.Errorf("frase de %d letras: se esperaba ErrFraseInvalida y llegó %v", len(frase), err)
		}
		if m.recibido != "" {
			t.Errorf("frase de %d letras: llegó al modelo", len(frase))
		}
	}
}

// Al modelo le llegan la fecha de hoy, las listas de estados.go y la
// frase. Nada más: ni el nombre ni el correo de la persona.
func TestAlModeloVanLaFechaDeHoyYLasListas(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": false}`}
	Nuevo(m, time.Second).Interpretar(context.Background(), "fútbol el sábado", domingo)
	debe := append([]string{"domingo 2026-12-06 10:00", "fútbol el sábado"}, append(negocio.Deportes(), negocio.Niveles()...)...)
	for _, d := range debe {
		if !strings.Contains(m.recibido, d) {
			t.Errorf("al modelo no le llegó %q", d)
		}
	}
}
