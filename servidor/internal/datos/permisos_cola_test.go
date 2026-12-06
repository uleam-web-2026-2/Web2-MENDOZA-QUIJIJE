package datos

import (
	"context"
	"encoding/json"
	"errors"
	"eventosports/internal/cola"
	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Hito 3 · pagos con los usuarios de verdad, no con el dueño: la API pide el
// cobro y atiende la respuesta con sus permisos; pagos_cola publica en la
// cola y no puede leer ninguna tabla de la API. Si a permisosAPI o a
// permisosCola les faltara algo, en Render el pago fallaría; aquí falla esto.
func TestPagoConLosUsuariosDeLaAPIYDeLaCola(t *testing.T) {
	sufijo := time.Now().UnixNano()
	usuarioAPI, usuarioCola := fmt.Sprintf("prueba_api_%d", sufijo), fmt.Sprintf("prueba_cola_%d", sufijo)
	dueno := conEsquemaYRoles(t, usuarioAPI, usuarioCola)
	if err := SembrarDemo(dueno); err != nil {
		t.Fatal(err)
	}
	if err := PrepararUsuarioAPI(dueno, usuarioAPI, "clave-api"); err != nil {
		t.Fatal(err)
	}
	if err := PrepararUsuarioCola(dueno, usuarioCola, "clave-cola"); err != nil {
		t.Fatal(err)
	}
	var esquema string
	dueno.Raw("SELECT current_schema()").Scan(&esquema)
	for _, u := range []string{usuarioAPI, usuarioCola} {
		if err := ordenConFormato(dueno, "SELECT format('GRANT USAGE ON SCHEMA %I TO %I', ?::text, ?::text)", esquema, u); err != nil {
			t.Fatal(err)
		}
	}
	api := conectarComo(t, dueno, usuarioAPI, "clave-api")
	pagos := conectarComo(t, dueno, usuarioCola, "clave-cola")

	ctx := context.Background()
	s := &negocio.Servicio{Almacen: &AlmacenGORM{DB: api}}
	s.CobrarCon(&AlmacenGORM{DB: api})
	ana := negocio.Actor{ID: 1, Rol: "jugador"}
	i, err := s.CrearInscripcion(ctx, 25, ana)
	if err != nil {
		t.Fatal(err)
	}
	sol, err := s.Pagar(ctx, i.ID, negocio.PedidoPago{Tarjeta: "4242424242424242", Cupon: "BIENVENIDA10"}, ana)
	if err != nil {
		t.Fatalf("el usuario de la API no pudo pedir el cobro: %v", err)
	}

	// pagos, con su usuario: lee el pedido y publica la respuesta.
	var pedidos []string
	if err := pagos.Raw("SELECT cuerpo::text FROM cola_mensajes WHERE tema = ?", negocio.TemaCobroPedido).Scan(&pedidos).Error; err != nil || len(pedidos) != 1 {
		t.Fatalf("pagos_cola no pudo leer el pedido: %v %v", pedidos, err)
	}
	cuerpo, _ := json.Marshal(negocio.CobroResuelto{Clave: sol.Clave, InscripcionID: i.ID, Estado: "aprobado", Monto: sol.Monto, Cupon: "BIENVENIDA10", MontoCobrado: 225})
	if err := pagos.Exec("INSERT INTO cola_mensajes (tema, cuerpo) VALUES (?, ?::jsonb)", negocio.TemaCobroResuelto, string(cuerpo)).Error; err != nil {
		t.Fatalf("pagos_cola no pudo publicar: %v", err)
	}
	if err := pagos.Exec("UPDATE cola_mensajes SET procesado_en = now() WHERE tema = ?", negocio.TemaCobroPedido).Error; err != nil {
		t.Fatalf("pagos_cola no pudo marcar el pedido: %v", err)
	}

	// La API atiende la respuesta con su usuario.
	sqlAPI, _ := api.DB()
	atender := func(ctx context.Context, b []byte) error {
		var m negocio.CobroResuelto
		json.Unmarshal(b, &m)
		return s.ResolverPago(ctx, m)
	}
	if hubo, err := cola.AtenderUno(ctx, sqlAPI, negocio.TemaCobroResuelto, atender); err != nil || !hubo {
		t.Fatalf("el usuario de la API no pudo atender cobro_resuelto: %v", err)
	}
	var guardada modelo.Inscripcion
	dueno.First(&guardada, i.ID)
	if guardada.Estado != "confirmada" {
		t.Fatalf("tenía que quedar confirmada, quedó %s", guardada.Estado)
	}

	// pagos_cola no ve nada de la API, y nadie borra mensajes.
	for _, orden := range []string{"SELECT count(*) FROM cuentas", "SELECT count(*) FROM inscripciones", "SELECT count(*) FROM solicitudes_pago", "DELETE FROM cola_mensajes", "UPDATE cola_mensajes SET tema = 'x'"} {
		var pg *pgconn.PgError
		if err := pagos.Exec(orden).Error; !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("pagos_cola: %s no debía poder (dio %v)", orden, err)
		}
	}
	var pg *pgconn.PgError
	if err := api.Exec("DELETE FROM cola_mensajes").Error; !errors.As(err, &pg) || pg.Code != "42501" {
		t.Errorf("la API no debía poder borrar mensajes (dio %v)", err)
	}
}
