package almacen

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"pagos/internal/cobros"
	"pagos/internal/cola"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// baseDePrueba abre PostgreSQL de verdad en un esquema nuevo, que se borra al
// terminar. Usa PRUEBA_PAGOS_URL o TEST_DATABASE_URL (la integración
// continua) o, en la PC, MIGRACION_DATABASE_URL de servidor/.env. Sin
// ninguna, la prueba se salta.
func baseDePrueba(t *testing.T) (*pgxpool.Pool, string, string) {
	t.Helper()
	dsn := os.Getenv("PRUEBA_PAGOS_URL")
	if dsn == "" {
		dsn = os.Getenv("TEST_DATABASE_URL")
	}
	if dsn == "" {
		valores, _ := godotenv.Read("../../../servidor/.env")
		dsn = valores["MIGRACION_DATABASE_URL"]
	}
	if dsn == "" {
		t.Skip("integración PostgreSQL: configure PRUEBA_PAGOS_URL o TEST_DATABASE_URL")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	esquema := fmt.Sprintf("pagos_test_%d", time.Now().UnixNano())
	if err := ordenConFormato(ctx, admin, "SELECT format('CREATE SCHEMA %I', $1::text)", esquema); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(dsn)
	q := u.Query()
	q.Set("search_path", esquema)
	u.RawQuery = q.Encode()
	db, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		if err := ordenConFormato(ctx, admin, "SELECT format('DROP SCHEMA %I CASCADE', $1::text)", esquema); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	if _, err := db.Exec(ctx, Esquema); err != nil {
		t.Fatal(err)
	}
	return db, u.String(), esquema
}

// Seis copias de pagos reciben a la vez el mismo cobro_pedido: la PRIMARY
// KEY deja entrar a una sola, y las demás leen el cobro que ya estaba.
func TestLaClaveDejaRegistrarUnaSolaVez(t *testing.T) {
	db, _, _ := baseDePrueba(t)
	alm := &Cobros{DB: db}
	ctx := context.Background()
	c := cobros.Cobro{Clave: "clave-ok", InscripcionID: 9, JugadorID: 1, Monto: 250, MontoCobrado: 225, Cupon: "BIENVENIDA10", TarjetaFinal: "4242", Estado: cobros.Procesando}
	var nuevos int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, nuevo, err := alm.Registrar(ctx, c)
			if err != nil {
				t.Error(err)
			}
			if nuevo {
				mu.Lock()
				nuevos++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if nuevos != 1 {
		t.Fatalf("entraron %d copias; tenía que entrar una", nuevos)
	}
	hay, nuevo, err := alm.Registrar(ctx, c)
	if err != nil || nuevo || !hay.Reciente || hay.Estado != cobros.Procesando || hay.MontoCobrado != 225 {
		t.Fatalf("la repetida tenía que leer el cobro en procesando y reciente: %+v %v %v", hay, nuevo, err)
	}
	if err := alm.Terminar(ctx, c.Clave, cobros.Aprobado, ""); err != nil {
		t.Fatal(err)
	}
	if hay, _, _ = alm.Registrar(ctx, c); hay.Estado != cobros.Aprobado || hay.Reciente {
		t.Fatalf("después de terminar tenía que leerse aprobado: %+v", hay)
	}
	// El cupón del embudo existe; con un pago aprobado, el mismo jugador ya
	// lo usó (con otra clave), y otro jugador no.
	if d, err := alm.Cupon(ctx, "BIENVENIDA10"); err != nil || d != 10 {
		t.Fatalf("BIENVENIDA10 tenía que dar 10 %%: %d %v", d, err)
	}
	if d, _ := alm.Cupon(ctx, "GRATIS"); d != 0 {
		t.Fatal("un cupón que no existe da 0")
	}
	if usado, _ := alm.CuponUsado(ctx, "BIENVENIDA10", 1, "otra-clave"); !usado {
		t.Fatal("el jugador 1 ya usó el cupón")
	}
	if usado, _ := alm.CuponUsado(ctx, "BIENVENIDA10", 1, "clave-ok"); usado {
		t.Fatal("el mismo pago repetido no cuenta como otro uso")
	}
	if usado, _ := alm.CuponUsado(ctx, "BIENVENIDA10", 2, "otra-clave"); usado {
		t.Fatal("el jugador 2 no lo ha usado")
	}
}

// La salida publica cobro_resuelto en la cola y AtenderUno lo toma una vez.
func TestPublicarYAtenderDeLaCola(t *testing.T) {
	db, _, _ := baseDePrueba(t)
	ctx := context.Background()
	// En la base de la API la crea su migración; aquí, la misma tabla.
	if _, err := db.Exec(ctx, `CREATE TABLE cola_mensajes (id bigserial PRIMARY KEY, tema text NOT NULL,
		cuerpo jsonb NOT NULL, creado_en timestamptz NOT NULL DEFAULT now(), procesado_en timestamptz)`); err != nil {
		t.Fatal(err)
	}
	if err := (&Salida{Cola: db}).Publicar(ctx, cobros.Resultado{Clave: "k", InscripcionID: 9, Estado: cobros.Aprobado, Monto: 250, MontoCobrado: 225}); err != nil {
		t.Fatal(err)
	}
	var vistos []string
	atender := func(_ context.Context, cuerpo []byte) error { vistos = append(vistos, string(cuerpo)); return nil }
	for range 2 {
		if _, err := cola.AtenderUno(ctx, db, TemaCobroResuelto, atender); err != nil {
			t.Fatal(err)
		}
	}
	if len(vistos) != 1 {
		t.Fatalf("el mensaje tenía que atenderse una vez: %v", vistos)
	}
	// Si atender falla, el mensaje no se marca y vuelve a estar pendiente.
	if err := (&Salida{Cola: db}).Publicar(ctx, cobros.Resultado{Clave: "k2", InscripcionID: 9, Estado: cobros.Rechazado}); err != nil {
		t.Fatal(err)
	}
	falla := func(context.Context, []byte) error { return errors.New("la base se cayó") }
	if _, err := cola.AtenderUno(ctx, db, TemaCobroResuelto, falla); err == nil {
		t.Fatal("el error tenía que subir")
	}
	if hubo, _ := cola.AtenderUno(ctx, db, TemaCobroResuelto, atender); !hubo || len(vistos) != 2 {
		t.Fatal("el mensaje que falló tenía que volver a atenderse")
	}
}

// Migrar deja a pagos_app cobrar y leer cupones, y nada más.
func TestUsuarioDePagosSoloCobra(t *testing.T) {
	db, dsn, esquema := baseDePrueba(t)
	ctx := context.Background()
	usuario := fmt.Sprintf("prueba_pagos_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		ordenConFormato(ctx, db, "SELECT format('REVOKE ALL ON DATABASE %I FROM %I', current_database(), $1::text)", usuario)
		ordenConFormato(ctx, db, "SELECT format('REVOKE ALL ON SCHEMA public FROM %I', $1::text)", usuario)
		ordenConFormato(ctx, db, "SELECT format('REVOKE ALL ON ALL TABLES IN SCHEMA %I FROM %I', $1::text, $2::text)", esquema, usuario)
		ordenConFormato(ctx, db, "SELECT format('REVOKE ALL ON SCHEMA %I FROM %I', $1::text, $2::text)", esquema, usuario)
		ordenConFormato(ctx, db, "SELECT format('DROP ROLE IF EXISTS %I', $1::text)", usuario)
	})
	for range 2 { // la segunda vez, con el rol ya creado (ALTER ROLE)
		if err := Migrar(ctx, db, usuario, "clave-de-pagos"); err != nil {
			t.Fatal(err)
		}
	}
	if err := ordenConFormato(ctx, db, "SELECT format('GRANT USAGE ON SCHEMA %I TO %I', $1::text, $2::text)", esquema, usuario); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(dsn)
	u.User = url.UserPassword(usuario, "clave-de-pagos")
	app, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	alm := &Cobros{DB: app}
	if _, nuevo, err := alm.Registrar(ctx, cobros.Cobro{Clave: "x", InscripcionID: 1, JugadorID: 1, Monto: 100, MontoCobrado: 100, TarjetaFinal: "4242", Estado: cobros.Procesando}); err != nil || !nuevo {
		t.Fatalf("pagos_app tenía que poder registrar: %v", err)
	}
	if err := alm.Terminar(ctx, "x", cobros.Aprobado, ""); err != nil {
		t.Fatalf("pagos_app tenía que poder terminar: %v", err)
	}
	for _, orden := range []string{"DELETE FROM cobros", "UPDATE cobros SET monto = 1", "UPDATE cupones SET descuento = 100", "INSERT INTO cupones (codigo, descuento) VALUES ('GRATIS', 100)"} {
		_, err := app.Exec(ctx, orden)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s: pagos_app no debía poder (dio %v)", orden, err)
		}
	}
}
