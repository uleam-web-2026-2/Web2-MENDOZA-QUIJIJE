package eventosports

import (
	"context"
	"encoding/json"
	"eventosports/internal/cola"
	"eventosports/internal/datos"
	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"eventosports/internal/sesion"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// avisosAnotados guarda los avisos en lugar de mandarlos por WebSocket.
type avisosAnotados struct{ lista []string }

func (a *avisosAnotados) Enviar(usuario uint, av negocio.Aviso) {
	a.lista = append(a.lista, fmt.Sprintf("%d:%s:%d:%s", usuario, av.Tipo, av.ID, av.Estado))
}

func servidorConPagos(db *gorm.DB) (http.Handler, *negocio.Servicio, *avisosAnotados) {
	s := &negocio.Servicio{Almacen: &datos.AlmacenGORM{DB: db}}
	s.CobrarCon(&datos.AlmacenGORM{DB: db})
	av := &avisosAnotados{}
	s.AvisarCon(av)
	r := chi.NewRouter()
	(&Manejador{Servicio: s, Sesion: &sesion.Manejador{DB: db, Tokens: tokensDePrueba}}).Rutas(r, tokensDePrueba)
	return r, s, av
}

// pagosDeMentira hace lo que haría el microservicio: deja cobro_resuelto en
// la cola. La API lo atiende con la misma puerta que usa main.go.
func pagosDeMentira(t *testing.T, db *gorm.DB, r negocio.CobroResuelto) {
	t.Helper()
	cuerpo, _ := json.Marshal(r)
	if err := db.Exec("INSERT INTO cola_mensajes (tema, cuerpo) VALUES (?, ?::jsonb)", negocio.TemaCobroResuelto, string(cuerpo)).Error; err != nil {
		t.Fatal(err)
	}
}

func atenderCola(t *testing.T, db *gorm.DB, s *negocio.Servicio) {
	t.Helper()
	sqlDB, _ := db.DB()
	hubo, err := cola.AtenderUno(context.Background(), sqlDB, negocio.TemaCobroResuelto, AtenderCobros(s))
	if err != nil || !hubo {
		t.Fatalf("la API tenía que atender cobro_resuelto: %v %v", hubo, err)
	}
}

// Hito 3 · Guía 1 de punta a punta, del lado de la API: quien llegó por
// ?ref=tiktok se registra, se inscribe y paga con BIENVENIDA10. La API deja
// cobro_pedido en la cola (202, pendiente) sin llamar a pagos; cuando llega
// cobro_resuelto aprobado, la inscripción queda confirmada (su estado de
// pagado), el embudo se completa y se avisa. El mensaje repetido no cambia nada.
func TestIntegracionPagoConTarjetaYCupon(t *testing.T) {
	db := baseDePrueba(t)
	h, s, av := servidorConPagos(db)
	r := llamar(h, "POST", "/registro", `{"usuario":"carla","clave":"cancha-2026","correo":"carla@example.com","origen":"tiktok"}`, "")
	esperar(t, r, 201)
	var carla registrado
	json.Unmarshal(r.Body.Bytes(), &carla)
	i := crearReserva(t, h, 25, carla.Token) // 2,50 USD
	av.lista = nil                           // el aviso inscripcion_nueva ya se probó en reto_test.go
	ruta := fmt.Sprintf("/inscripciones/%d/pago", i.ID)

	esperar(t, llamar(h, "POST", ruta, `{}`, carla.Token), 400)
	esperar(t, llamar(h, "POST", ruta, `{"tarjeta":"5555 5555 5555 4444"}`, carla.Token), 422)
	esperar(t, llamar(h, "POST", ruta, `{"tarjeta":"4242 4242 4242 4242"}`, login(t, h, "eva", "eva-2026")), 403)
	esperar(t, llamar(h, "POST", ruta, `{"tarjeta":"4242 4242 4242 4242"}`, login(t, h, "luis", "luis-2026")), 403)
	esperar(t, llamar(h, "GET", ruta, "", carla.Token), 404) // todavía no hay pago

	r = llamar(h, "POST", ruta, `{"tarjeta":"4242 4242 4242 4242","cupon":"bienvenida10"}`, carla.Token)
	esperar(t, r, 202)
	var sol modelo.SolicitudPago
	json.Unmarshal(r.Body.Bytes(), &sol)
	if sol.Estado != "pendiente" || sol.Monto != 250 || sol.Cupon != "BIENVENIDA10" || sol.TarjetaFinal != "4242" || sol.MontoCobrado != 0 {
		t.Fatalf("el pago tenía que quedar pendiente por 250 centavos con el cupón: %s", r.Body.String())
	}
	if strings.Contains(r.Body.String(), "4242424242424242") {
		t.Fatal("la respuesta no debe traer la tarjeta completa")
	}
	esperar(t, llamar(h, "POST", ruta, `{"tarjeta":"4242 4242 4242 4242"}`, carla.Token), 409)
	esperar(t, llamar(h, "PATCH", fmt.Sprintf("/inscripciones/%d/estado", i.ID), `{"estado":"pago_por_verificar","banco":"Pichincha","referencia":"T-1"}`, carla.Token), 409)

	// El mensaje quedó en la cola con los campos de la hoja, ni más ni menos.
	var cuerpos []string
	db.Raw("SELECT cuerpo::text FROM cola_mensajes WHERE tema = ?", negocio.TemaCobroPedido).Scan(&cuerpos)
	if len(cuerpos) != 1 {
		t.Fatalf("tenía que haber un cobro_pedido en la cola: %v", cuerpos)
	}
	var pedido map[string]any
	json.Unmarshal([]byte(cuerpos[0]), &pedido)
	var campos []string
	for k := range pedido {
		campos = append(campos, k)
	}
	sort.Strings(campos)
	if strings.Join(campos, ",") != "clave,cupon,inscripcion_id,jugador_id,monto,tarjeta" || pedido["monto"] != 250.0 || pedido["jugador_id"] != float64(carla.ID) {
		t.Fatalf("cobro_pedido con otros campos: %s", cuerpos[0])
	}
	clave := pedido["clave"].(string)

	// Pagos contesta: aprobado, con el descuento.
	resuelto := negocio.CobroResuelto{Clave: clave, InscripcionID: i.ID, Estado: "aprobado", Monto: 250, Cupon: "BIENVENIDA10", MontoCobrado: 225}
	pagosDeMentira(t, db, resuelto)
	atenderCola(t, db, s)
	var guardada modelo.Inscripcion
	db.First(&guardada, i.ID)
	if guardada.Estado != "confirmada" {
		t.Fatalf("el pago aprobado tenía que dejarla confirmada, quedó %s", guardada.Estado)
	}
	r = llamar(h, "GET", ruta, "", carla.Token)
	esperar(t, r, 200)
	json.Unmarshal(r.Body.Bytes(), &sol)
	if sol.Estado != "aprobado" || sol.MontoCobrado != 225 || sol.Resuelto == nil {
		t.Fatalf("el pago tenía que verse aprobado por 225: %s", r.Body.String())
	}
	esperar(t, llamar(h, "GET", ruta, "", login(t, h, "luis", "luis-2026")), 200) // el organizador del evento lo ve
	var e modelo.Embudo
	db.First(&e, "usuario_id = ?", carla.ID)
	if e.CompletoConCupon == nil {
		t.Fatal("el embudo tenía que anotar la operación con el cupón")
	}
	luis := uint(3)
	esperados := []string{fmt.Sprintf("%d:pago_aprobado:%d:confirmada", carla.ID, i.ID), fmt.Sprintf("%d:pago_aprobado:%d:confirmada", luis, i.ID)}
	if strings.Join(av.lista, " ") != strings.Join(esperados, " ") {
		t.Fatalf("avisos %v; esperaba %v", av.lista, esperados)
	}

	// El mismo cobro_resuelto otra vez (la cola entrega «al menos una vez»):
	// no cambia nada ni vuelve a avisar. Uno de una clave desconocida se descarta.
	pagosDeMentira(t, db, resuelto)
	atenderCola(t, db, s)
	pagosDeMentira(t, db, negocio.CobroResuelto{Clave: "no-existe", InscripcionID: i.ID, Estado: "aprobado"})
	atenderCola(t, db, s)
	if len(av.lista) != 2 {
		t.Fatalf("el repetido no debía avisar otra vez: %v", av.lista)
	}
	var pendientes int64
	db.Raw("SELECT count(*) FROM cola_mensajes WHERE procesado_en IS NULL AND tema = ?", negocio.TemaCobroResuelto).Scan(&pendientes)
	if pendientes != 0 {
		t.Fatal("los mensajes atendidos tenían que quedar procesados")
	}
}

// Con la tarjeta 4000…0002 el pago se rechaza: la inscripción sigue
// reservada y se puede volver a pagar. Un evento gratis no se paga.
func TestIntegracionPagoRechazadoSePuedeReintentar(t *testing.T) {
	db := baseDePrueba(t)
	h, s, av := servidorConPagos(db)
	ana := login(t, h, "ana", "ana-2026")
	i := crearReserva(t, h, 25, ana)
	av.lista = nil
	ruta := fmt.Sprintf("/inscripciones/%d/pago", i.ID)
	esperar(t, llamar(h, "POST", ruta, `{"tarjeta":"4000 0000 0000 0002"}`, ana), 202)
	var sol modelo.SolicitudPago
	db.Where("inscripcion_id = ?", i.ID).First(&sol)
	pagosDeMentira(t, db, negocio.CobroResuelto{Clave: sol.Clave, InscripcionID: i.ID, Estado: "rechazado", Monto: 250, Motivo: "la tarjeta fue rechazada"})
	atenderCola(t, db, s)
	var guardada modelo.Inscripcion
	db.First(&guardada, i.ID)
	if guardada.Estado != "reservada" || len(av.lista) != 1 || !strings.Contains(av.lista[0], "pago_rechazado") {
		t.Fatalf("el rechazo tenía que dejarla reservada y avisar solo a ana: %s %v", guardada.Estado, av.lista)
	}
	esperar(t, llamar(h, "POST", ruta, `{"tarjeta":"4242 4242 4242 4242"}`, ana), 202)

	gratis := crearReserva(t, h, 26, ana)
	esperar(t, llamar(h, "POST", fmt.Sprintf("/inscripciones/%d/pago", gratis.ID), `{"tarjeta":"4242 4242 4242 4242"}`, ana), 409)
}
