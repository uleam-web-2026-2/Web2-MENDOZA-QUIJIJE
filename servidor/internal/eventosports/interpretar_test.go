package eventosports

// Hito 3 · IA (guía 2, paso 2.2, adaptado): POST /eventos/interpretar con un
// modelo de mentira, sin red. Lo que se prueba es la puerta HTTP: el token,
// el límite por usuario, el 503 a tiempo y los códigos de cada error.

import (
	"context"
	"encoding/json"
	"errors"
	"eventosports/internal/asistente"
	"eventosports/internal/datos"
	"eventosports/internal/negocio"
	"eventosports/internal/sesion"
	"net/http"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type modeloDePrueba struct {
	respuesta string
	tarda     time.Duration
	err       error
}

func (m modeloDePrueba) Completar(ctx context.Context, _, _ string) (string, error) {
	select {
	case <-time.After(m.tarda):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return m.respuesta, m.err
}

func servidorConIA(db *gorm.DB, m asistente.Modelo, espera time.Duration, limite int) http.Handler {
	r := chi.NewRouter()
	(&Manejador{
		Servicio:  &negocio.Servicio{Almacen: &datos.AlmacenGORM{DB: db}},
		Sesion:    &sesion.Manejador{DB: db, Tokens: tokensDePrueba},
		Asistente: asistente.Nuevo(m, espera),
		LimiteIA:  limite,
	}).Rutas(r, tokensDePrueba)
	return r
}

const fraseBuena = `{"texto":"fútbol casual en Manta"}`

func TestInterpretarDevuelveElFiltro(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorConIA(db, modeloDePrueba{respuesta: `{"entendido":true,"deporte":"futbol","nivel":"casual","ciudad":"Manta","fecha":""}`}, time.Second, 20)
	esperar(t, llamar(h, "POST", "/eventos/interpretar", fraseBuena, ""), 401)
	ana := login(t, h, "ana", "ana-2026")
	r := llamar(h, "POST", "/eventos/interpretar", fraseBuena, ana)
	esperar(t, r, 200)
	var s asistente.Sugerencia
	json.Unmarshal(r.Body.Bytes(), &s)
	if s != (asistente.Sugerencia{Deporte: "futbol", Nivel: "casual", Ciudad: "Manta"}) {
		t.Fatalf("filtro: %s", r.Body.String())
	}
	// El organizador también puede usarlo: es una ayuda para buscar.
	esperar(t, llamar(h, "POST", "/eventos/interpretar", fraseBuena, login(t, h, "luis", "luis-2026")), 200)
	esperar(t, llamar(h, "POST", "/eventos/interpretar", `{}`, ana), 422)
	esperar(t, llamar(h, "POST", "/eventos/interpretar", `no es json`, ana), 400)
}

func TestLoQueElModeloNoEntiendeEs422(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorConIA(db, modeloDePrueba{respuesta: `{"entendido":true,"deporte":"voley"}`}, time.Second, 20)
	esperar(t, llamar(h, "POST", "/eventos/interpretar", fraseBuena, login(t, h, "ana", "ana-2026")), 422)
}

// Con 3 por hora, la cuarta de ana es 429; luis tiene su propia cuenta.
func TestPasadoElLimiteDeLaIA429PorUsuario(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorConIA(db, modeloDePrueba{respuesta: `{"entendido":true,"deporte":"futbol"}`}, time.Second, 3)
	ana, luis := login(t, h, "ana", "ana-2026"), login(t, h, "luis", "luis-2026")
	for i := 0; i < 3; i++ {
		esperar(t, llamar(h, "POST", "/eventos/interpretar", fraseBuena, ana), 200)
	}
	esperar(t, llamar(h, "POST", "/eventos/interpretar", fraseBuena, ana), 429)
	esperar(t, llamar(h, "POST", "/eventos/interpretar", fraseBuena, luis), 200)
}

// Si el modelo tarda más que la espera (o falla), la API contesta a tiempo
// un 503 con su mensaje, antes del WriteTimeout.
func TestConElModeloLentoOCaidoResponde503ATiempo(t *testing.T) {
	db := baseDePrueba(t)
	lento := servidorConIA(db, modeloDePrueba{tarda: 30 * time.Second}, 200*time.Millisecond, 20)
	ana := login(t, lento, "ana", "ana-2026")
	inicio := time.Now()
	esperar(t, llamar(lento, "POST", "/eventos/interpretar", fraseBuena, ana), 503)
	if time.Since(inicio) > 2*time.Second {
		t.Fatalf("tardó %v: el tiempo límite no cortó", time.Since(inicio))
	}
	caido := servidorConIA(db, modeloDePrueba{err: errors.New("401 clave no válida")}, time.Second, 20)
	esperar(t, llamar(caido, "POST", "/eventos/interpretar", fraseBuena, ana), 503)
}
