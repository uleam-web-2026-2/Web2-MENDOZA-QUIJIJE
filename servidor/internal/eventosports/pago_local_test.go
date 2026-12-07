package eventosports

// Cambio del cliente · criterios 8 y 9, contra PostgreSQL y por HTTP, con
// las mismas rutas que main.go. El reloj del servicio (Servicio.Ahora) se
// mueve a mano: así se comprueba el vencimiento sin esperar 2 horas.

import (
	"context"
	"encoding/json"
	"errors"
	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// jugadorNuevo registra un jugador y devuelve su id y su token.
func jugadorNuevo(t *testing.T, h http.Handler, usuario string) registrado {
	t.Helper()
	r := llamar(h, "POST", "/registro", fmt.Sprintf(`{"usuario":%q,"clave":"cancha-2026","correo":"%s@example.com"}`, usuario, usuario), "")
	esperar(t, r, 201)
	var u registrado
	json.Unmarshal(r.Body.Bytes(), &u)
	return u
}

func leerPagoLocal(t *testing.T, cuerpo []byte) modelo.PagoLocal {
	t.Helper()
	var p modelo.PagoLocal
	if err := json.Unmarshal(cuerpo, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func estadoGuardado(t *testing.T, h http.Handler, id uint, token string) string {
	t.Helper()
	r := llamar(h, "GET", fmt.Sprintf("/inscripciones/%d", id), "", token)
	esperar(t, r, 200)
	var i modelo.Inscripcion
	json.Unmarshal(r.Body.Bytes(), &i)
	return i.Estado
}

// Criterio 8: en efectivo, en el local. El organizador del evento lo
// confirma sin número de comprobante; si nadie lo confirma en 2 horas, se
// vence y la inscripción queda libre para pagarse otra vez. Una inscripción
// pagada en efectivo no se vuelve a pagar (criterio 4).
func TestCriterio8_EfectivoSinComprobanteSeVenceALasDosHoras(t *testing.T) {
	db := baseDePrueba(t)
	h, s, av := servidorConPagos(db)
	reloj := time.Now()
	s.Ahora = func() time.Time { return reloj }
	rosa := jugadorNuevo(t, h, "rosa")
	luis := login(t, h, "luis", "luis-2026") // organizador del evento 25 (2,50 USD)
	i := crearReserva(t, h, 25, rosa.Token)
	ruta := fmt.Sprintf("/inscripciones/%d/pago-local", i.ID)

	esperar(t, llamar(h, "POST", ruta, `{"medio":"cheque"}`, rosa.Token), 400)
	esperar(t, llamar(h, "POST", ruta, `{"medio":"efectivo"}`, luis), 403) // el organizador no paga
	r := llamar(h, "POST", ruta, `{"medio":"efectivo"}`, rosa.Token)
	esperar(t, r, 201)
	p := leerPagoLocal(t, r.Body.Bytes())
	if p.Estado != "por_confirmar" || p.Medio != "efectivo" || p.Monto != 250 || !strings.HasPrefix(p.Referencia, "ES-") || !p.Vence.Equal(p.Creado.Add(2*time.Hour)) {
		t.Fatalf("el pago en efectivo tenía que quedar por confirmar, por 250 centavos y con 2 horas: %s", r.Body.String())
	}
	if e := estadoGuardado(t, h, i.ID, rosa.Token); e != "reservada" {
		t.Fatalf("la inscripción no cambia hasta que se confirma; quedó %s", e)
	}
	// Con uno por confirmar no se abre otro, ni con tarjeta.
	esperar(t, llamar(h, "POST", ruta, `{"medio":"efectivo"}`, rosa.Token), 409)
	esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", i.ID), `{"tarjeta":"4242 4242 4242 4242"}`, rosa.Token), 409)
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{}`, rosa.Token), 403) // el jugador no confirma

	// Pasan 2 horas sin confirmar: el pago se vence, sin esperar de verdad.
	reloj = reloj.Add(2*time.Hour + time.Second)
	r = llamar(h, "GET", ruta, "", rosa.Token)
	esperar(t, r, 200)
	if p := leerPagoLocal(t, r.Body.Bytes()); p.Estado != "vencido" {
		t.Fatalf("a las 2 horas el pago tenía que estar vencido: %s", r.Body.String())
	}
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{}`, luis), 409)
	if e := estadoGuardado(t, h, i.ID, rosa.Token); e != "reservada" {
		t.Fatalf("el pago vencido no confirma la inscripción; quedó %s", e)
	}

	// El vencido deja la inscripción libre: se paga otra vez en efectivo y
	// el organizador lo confirma sin comprobante.
	r = llamar(h, "POST", ruta, `{"medio":"efectivo"}`, rosa.Token)
	esperar(t, r, 201)
	if nuevo := leerPagoLocal(t, r.Body.Bytes()); nuevo.Referencia == p.Referencia {
		t.Fatal("cada pago lleva su propia referencia")
	}
	av.lista = nil
	r = llamar(h, "POST", ruta+"/confirmacion", `{}`, luis)
	esperar(t, r, 200)
	if p := leerPagoLocal(t, r.Body.Bytes()); p.Estado != "confirmado" || p.Comprobante != "" || p.Resuelto == nil {
		t.Fatalf("el pago en efectivo tenía que quedar confirmado sin comprobante: %s", r.Body.String())
	}
	if e := estadoGuardado(t, h, i.ID, rosa.Token); e != "confirmada" {
		t.Fatalf("confirmado el pago, la inscripción tenía que quedar confirmada; quedó %s", e)
	}
	esperados := fmt.Sprintf("%d:pago_aprobado:%d:confirmada 3:pago_aprobado:%d:confirmada", rosa.ID, i.ID, i.ID)
	if strings.Join(av.lista, " ") != esperados {
		t.Fatalf("avisos %v; esperaba %s", av.lista, esperados)
	}

	// Pagada en efectivo, no se vuelve a pagar por ningún medio.
	esperar(t, llamar(h, "POST", ruta, `{"medio":"efectivo"}`, rosa.Token), 409)
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{}`, luis), 409)
	if r := llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", i.ID), `{"tarjeta":"4242 4242 4242 4242"}`, rosa.Token); r.Code < 400 {
		t.Fatalf("una inscripción pagada en efectivo no se paga con tarjeta: %d %s", r.Code, r.Body.String())
	}
}

// Criterio 9: si la inscripción se cancela con el pago por confirmar, por
// cualquier medio, ese pago se anula. Si después llega la confirmación, la
// API responde 409 y la inscripción sigue cancelada.
func TestCriterio9_CancelarAnulaElPagoPorConfirmar(t *testing.T) {
	db := baseDePrueba(t)
	h, s, _ := servidorConPagos(db)
	tomas := jugadorNuevo(t, h, "tomas")
	luis := login(t, h, "luis", "luis-2026")

	// En efectivo.
	i := crearReserva(t, h, 25, tomas.Token)
	ruta := fmt.Sprintf("/inscripciones/%d/pago-local", i.ID)
	esperar(t, llamar(h, "POST", ruta, `{"medio":"efectivo"}`, tomas.Token), 201)
	esperar(t, llamar(h, "PATCH", fmt.Sprintf("/inscripciones/%d/estado", i.ID), `{"estado":"cancelada"}`, tomas.Token), 200)
	r := llamar(h, "GET", ruta, "", luis)
	esperar(t, r, 200)
	if p := leerPagoLocal(t, r.Body.Bytes()); p.Estado != "anulado" {
		t.Fatalf("al cancelar, el pago por confirmar tenía que quedar anulado: %s", r.Body.String())
	}
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{}`, luis), 409)
	if e := estadoGuardado(t, h, i.ID, tomas.Token); e != "cancelada" {
		t.Fatalf("la inscripción tenía que seguir cancelada; quedó %s", e)
	}

	// Con tarjeta: el cobro pendiente también se anula, y el aprobado que
	// llega después por la cola responde conflicto y no confirma nada.
	j := crearReserva(t, h, 25, tomas.Token)
	esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", j.ID), `{"tarjeta":"4242 4242 4242 4242"}`, tomas.Token), 202)
	esperar(t, llamar(h, "PATCH", fmt.Sprintf("/inscripciones/%d/estado", j.ID), `{"estado":"cancelada"}`, luis), 200)
	var sol modelo.SolicitudPago
	db.Where("inscripcion_id = ?", j.ID).First(&sol)
	if sol.Estado != "anulado" {
		t.Fatalf("la solicitud con tarjeta pendiente tenía que quedar anulada, quedó %s", sol.Estado)
	}
	err := s.ResolverPago(context.Background(), negocio.CobroResuelto{Clave: sol.Clave, InscripcionID: j.ID, Estado: "aprobado", Monto: 250, MontoCobrado: 250})
	var e *negocio.Error
	if !errors.As(err, &e) || e.Tipo != negocio.Conflicto {
		t.Fatalf("la confirmación de un pago anulado tenía que ser un conflicto (409): %v", err)
	}
	if est := estadoGuardado(t, h, j.ID, tomas.Token); est != "cancelada" {
		t.Fatalf("la inscripción tenía que seguir cancelada; quedó %s", est)
	}
}
