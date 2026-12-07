package eventosports

// Cambio del cliente · DeUna (criterios 2, 4 y 5, con prueba), contra
// PostgreSQL y por HTTP. También se comprueba lo que la demostración muestra
// en vivo: la referencia (1), la inscripción confirmada con su aviso (3), el
// pago vencido que deja pagar otra vez (6) y el reporte por medio (7).

import (
	"context"
	"encoding/json"
	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Criterio 2: solo el organizador del evento confirma, y con el número de
// comprobante. El jugador recibe 403, y otro organizador también.
func TestCriterio2_SoloElOrganizadorConfirmaConComprobante(t *testing.T) {
	db := baseDePrueba(t)
	h, _, av := servidorConPagos(db)
	nora := jugadorNuevo(t, h, "nora")
	luis := login(t, h, "luis", "luis-2026")
	r := llamar(h, "POST", "/registro", `{"usuario":"pedro","clave":"cancha-2026","correo":"pedro@example.com","rol":"organizador"}`, "")
	esperar(t, r, 201)
	var pedro registrado
	json.Unmarshal(r.Body.Bytes(), &pedro)

	i := crearReserva(t, h, 25, nora.Token)
	ruta := fmt.Sprintf("/inscripciones/%d/pago-local", i.ID)
	r = llamar(h, "POST", ruta, `{"medio":"deuna"}`, nora.Token)
	esperar(t, r, 201)
	p := leerPagoLocal(t, r.Body.Bytes())
	// Criterio 1: referencia única, por confirmar, 24 horas; la inscripción no cambia.
	if p.Estado != "por_confirmar" || p.Medio != "deuna" || !strings.HasPrefix(p.Referencia, "ES-") || !p.Vence.Equal(p.Creado.Add(24*time.Hour)) {
		t.Fatalf("el pago DeUna tenía que quedar por confirmar, con referencia y 24 horas: %s", r.Body.String())
	}
	if e := estadoGuardado(t, h, i.ID, nora.Token); e != "reservada" {
		t.Fatalf("la inscripción no cambia hasta que se confirma; quedó %s", e)
	}

	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"DU-889012"}`, nora.Token), 403)  // el otro rol
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"DU-889012"}`, pedro.Token), 403) // organizador ajeno
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{}`, luis), 422)                                // sin comprobante
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"   "}`, luis), 422)
	if e := estadoGuardado(t, h, i.ID, nora.Token); e != "reservada" {
		t.Fatalf("sin confirmación válida la inscripción no cambia; quedó %s", e)
	}

	av.lista = nil
	r = llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"DU-889012"}`, luis)
	esperar(t, r, 200)
	if p := leerPagoLocal(t, r.Body.Bytes()); p.Estado != "confirmado" || p.Comprobante != "DU-889012" {
		t.Fatalf("el pago tenía que quedar confirmado con su comprobante: %s", r.Body.String())
	}
	// Criterio 3: pagada como con tarjeta, y llega el aviso.
	if e := estadoGuardado(t, h, i.ID, nora.Token); e != "confirmada" {
		t.Fatalf("confirmado el pago, la inscripción tenía que quedar confirmada; quedó %s", e)
	}
	esperados := fmt.Sprintf("%d:pago_aprobado:%d:confirmada 3:pago_aprobado:%d:confirmada", nora.ID, i.ID, i.ID)
	if strings.Join(av.lista, " ") != esperados {
		t.Fatalf("avisos %v; esperaba %s", av.lista, esperados)
	}
}

// Criterio 4: una inscripción ya pagada, por cualquier medio, no se vuelve a pagar.
func TestCriterio4_PagadaPorCualquierMedioNoSeVuelveAPagar(t *testing.T) {
	db := baseDePrueba(t)
	h, s, _ := servidorConPagos(db)
	luis := login(t, h, "luis", "luis-2026")
	tarjeta := `{"tarjeta":"4242 4242 4242 4242"}`

	// Pagada con tarjeta (pagos aprueba por la cola).
	ines := jugadorNuevo(t, h, "ines")
	i := crearReserva(t, h, 25, ines.Token)
	esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", i.ID), tarjeta, ines.Token), 202)
	var sol modelo.SolicitudPago
	db.Where("inscripcion_id = ?", i.ID).First(&sol)
	if err := s.ResolverPago(context.Background(), negocio.CobroResuelto{Clave: sol.Clave, InscripcionID: i.ID, Estado: "aprobado", Monto: 250, MontoCobrado: 250}); err != nil {
		t.Fatal(err)
	}
	for _, medio := range []string{"deuna", "efectivo"} {
		esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago-local", i.ID), `{"medio":"`+medio+`"}`, ines.Token), 409)
	}

	// Pagada con DeUna.
	olga := jugadorNuevo(t, h, "olga")
	j := crearReserva(t, h, 25, olga.Token)
	ruta := fmt.Sprintf("/inscripciones/%d/pago-local", j.ID)
	esperar(t, llamar(h, "POST", ruta, `{"medio":"deuna"}`, olga.Token), 201)
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"DU-100200"}`, luis), 200)
	esperar(t, llamar(h, "POST", ruta, `{"medio":"deuna"}`, olga.Token), 409)
	esperar(t, llamar(h, "POST", ruta, `{"medio":"efectivo"}`, olga.Token), 409)
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"DU-100201"}`, luis), 409)
	if r := llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", j.ID), tarjeta, olga.Token); r.Code < 400 {
		t.Fatalf("una inscripción pagada con DeUna no se paga con tarjeta: %d %s", r.Code, r.Body.String())
	}
	var solicitudes int64
	db.Model(&modelo.SolicitudPago{}).Where("inscripcion_id = ?", j.ID).Count(&solicitudes)
	if solicitudes != 0 {
		t.Fatal("no tenía que quedar ninguna solicitud con tarjeta de la inscripción pagada con DeUna")
	}
}

// Criterio 5: si pasan 24 horas sin confirmar, el pago DeUna se vence; la
// prueba mueve el reloj del servicio en vez de esperar. Criterio 6: el
// vencido deja la inscripción libre para pagarse otra vez, con DeUna o con
// tarjeta. Criterio 7: el reporte de GraphQL separa los medios.
func TestCriterio5_DeUnaSeVenceALas24Horas(t *testing.T) {
	db := baseDePrueba(t)
	h, s, _ := servidorConPagos(db)
	reloj := time.Now()
	s.Ahora = func() time.Time { return reloj }
	luis := login(t, h, "luis", "luis-2026")
	raul := jugadorNuevo(t, h, "raul")
	i := crearReserva(t, h, 25, raul.Token)
	ruta := fmt.Sprintf("/inscripciones/%d/pago-local", i.ID)
	esperar(t, llamar(h, "POST", ruta, `{"medio":"deuna"}`, raul.Token), 201)

	// A las 23 horas todavía vale; a las 24, se vence.
	reloj = reloj.Add(23 * time.Hour)
	r := llamar(h, "GET", ruta, "", raul.Token)
	esperar(t, r, 200)
	if p := leerPagoLocal(t, r.Body.Bytes()); p.Estado != "por_confirmar" {
		t.Fatalf("a las 23 horas el pago todavía tenía que estar por confirmar: %s", r.Body.String())
	}
	esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", i.ID), `{"tarjeta":"4242 4242 4242 4242"}`, raul.Token), 409)
	reloj = reloj.Add(time.Hour)
	r = llamar(h, "GET", ruta, "", raul.Token)
	esperar(t, r, 200)
	if p := leerPagoLocal(t, r.Body.Bytes()); p.Estado != "vencido" {
		t.Fatalf("a las 24 horas el pago tenía que estar vencido: %s", r.Body.String())
	}
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"DU-555"}`, luis), 409)
	if e := estadoGuardado(t, h, i.ID, raul.Token); e != "reservada" {
		t.Fatalf("el pago vencido no confirma la inscripción; quedó %s", e)
	}

	// Criterio 6: libre otra vez, con DeUna...
	r = llamar(h, "POST", ruta, `{"medio":"deuna"}`, raul.Token)
	esperar(t, r, 201)
	esperar(t, llamar(h, "POST", ruta+"/confirmacion", `{"comprobante":"DU-556"}`, luis), 200)

	// ...o con tarjeta, en otra inscripción con su DeUna vencido.
	sara := jugadorNuevo(t, h, "sara")
	j := crearReserva(t, h, 25, sara.Token)
	esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago-local", j.ID), `{"medio":"deuna"}`, sara.Token), 201)
	reloj = reloj.Add(24 * time.Hour)
	esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", j.ID), `{"tarjeta":"4242 4242 4242 4242"}`, sara.Token), 202)

	// Criterio 7: el reporte del organizador (el que responde pagosPorMedio
	// en GraphQL) distingue el medio: la de raul, pagada con DeUna; la de
	// sara, con tarjeta pendiente; ninguno en efectivo ni por transferencia.
	v, err := s.ReportePagosPorMedio(context.Background(), negocio.Actor{ID: 3, Rol: "organizador"})
	if err != nil {
		t.Fatal(err)
	}
	var filas []string
	for _, m := range v {
		filas = append(filas, fmt.Sprintf("%s:%d:%d:%d", m.Medio, m.Pagados, m.Monto, m.PorConfirmar))
	}
	esperado := "tarjeta:0:0:1 transferencia:0:0:0 deuna:1:250:0 efectivo:0:0:0"
	if got := strings.Join(filas, " "); !strings.HasPrefix(got, "tarjeta:") || !strings.Contains(got, "deuna:1:250:0") || !strings.Contains(got, "efectivo:0:0:0") || !strings.Contains(got, "tarjeta:0:0:1") {
		t.Fatalf("reporte por medio %s; esperaba algo como %s", got, esperado)
	}
	if _, err := s.ReportePagosPorMedio(context.Background(), negocio.Actor{ID: raul.ID, Rol: "jugador"}); err == nil {
		t.Fatal("el reporte es solo para organizadores")
	}
	// Y por GraphQL, como en la demostración (ese servidor usa la hora real).
	r = llamar(servidorConReportes(db), "POST", "/graphql", consulta("{ pagosPorMedio { medio pagados monto } }"), luis)
	esperar(t, r, 200)
	if !strings.Contains(r.Body.String(), `{"medio":"deuna","pagados":1,"monto":250}`) || !strings.Contains(r.Body.String(), `{"medio":"efectivo","pagados":0,"monto":0}`) {
		t.Fatalf("GraphQL tenía que separar el medio de pago: %s", r.Body.String())
	}
}
