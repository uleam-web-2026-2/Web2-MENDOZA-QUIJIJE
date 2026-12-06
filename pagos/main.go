// Pagos es el microservicio de cobros de EventoSports (hito 3): otro
// programa, con su go.mod, su base y su dirección. La API no lo llama: deja
// cobro_pedido en la cola y pagos contesta con cobro_resuelto.
//
//	DATABASE_URL  su base (pagos), con su usuario pagos_app
//	COLA_URL      la base de la API, con el usuario pagos_cola (solo la cola)
//	PORT          lo pone Render; si no, 8091
//
// go run . -migrar, con MIGRACION_DATABASE_URL (el dueño de la base pagos),
// crea las tablas y el cupón y deja a pagos_app con sus permisos.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pagos/internal/almacen"
	"pagos/internal/cobros"
	"pagos/internal/cola"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// TemaCobroPedido es el mismo texto que usa la API.
const TemaCobroPedido = "cobro_pedido"

func main() {
	// Registros en JSON (criterio 3.4); log.Printf también sale por aquí.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	migrar := flag.Bool("migrar", false, "con el dueño de la base pagos: crea las tablas y da permisos a pagos_app; después termina")
	flag.Parse()
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal(err)
	}
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	if *migrar {
		if err := migrarConDueno(ctx); err != nil {
			log.Fatal("migración de pagos: ", err)
		}
		log.Println("migración de pagos lista: tablas, cupón y permisos de pagos_app")
		return
	}

	base, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil || os.Getenv("DATABASE_URL") == "" {
		log.Fatal("falta DATABASE_URL (la base de pagos) o no es válida")
	}
	defer base.Close()
	colaDB, err := pgxpool.New(ctx, os.Getenv("COLA_URL"))
	if err != nil || os.Getenv("COLA_URL") == "" {
		log.Fatal("falta COLA_URL (la base de la API, con pagos_cola) o no es válida")
	}
	defer colaDB.Close()

	srv := cobros.Nuevo(&almacen.Cobros{DB: base}, cobros.PasarelaDePrueba{Demora: time.Second}, &almacen.Salida{Cola: colaDB})
	go cola.Escuchar(ctx, colaDB, TemaCobroPedido, 2*time.Second, atenderPedidos(srv))

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8091"
	}
	mux := http.NewServeMux()
	// GET /salud: 200 solo si las dos bases contestan (criterio 1.2).
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		c, cancelar := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancelar()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if base.Ping(c) != nil || colaDB.Ping(c) != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"estado":"sin base"}`))
			return
		}
		w.Write([]byte(`{"estado":"ok"}`))
	})
	servidor := &http.Server{Addr: ":" + puerto, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		apagar, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		servidor.Shutdown(apagar)
	}()
	log.Printf("pagos listo en http://localhost:%s", puerto)
	if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// atenderPedidos es la puerta de la cola: convierte cobro_pedido y llama al
// negocio. Un mensaje roto o inválido se descarta con un aviso; un error de
// la base o de la pasarela se devuelve y el mensaje se reintenta.
func atenderPedidos(srv *cobros.Servicio) cola.Atender {
	return func(ctx context.Context, cuerpo []byte) error {
		var p cobros.Pedido
		if err := json.Unmarshal(cuerpo, &p); err != nil {
			slog.Warn("cobro_pedido descartado", "motivo", "JSON roto")
			return nil
		}
		err := srv.Procesar(ctx, p)
		switch {
		case err == nil:
			slog.Info("cobro_pedido", "inscripcion", p.InscripcionID, "monto", p.Monto, "cupon", p.Cupon, "resultado", "procesado")
			return nil
		case errors.Is(err, cobros.ErrPedidoInvalido):
			slog.Warn("cobro_pedido descartado", "inscripcion", p.InscripcionID, "motivo", err.Error())
			return nil
		default:
			return err
		}
	}
}

func migrarConDueno(ctx context.Context) error {
	dueno := os.Getenv("MIGRACION_DATABASE_URL")
	if dueno == "" {
		return errors.New("falta MIGRACION_DATABASE_URL (el dueño de la base pagos)")
	}
	app, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || app.User == nil || app.User.Username() == "" {
		return errors.New("DATABASE_URL debe traer el usuario de pagos (pagos_app) con su clave")
	}
	d, err := url.Parse(dueno)
	if err != nil || d.User == nil {
		return errors.New("MIGRACION_DATABASE_URL no es válida")
	}
	if d.User.Username() == app.User.Username() {
		return errors.New("pagos no puede correr con el dueño: use otro usuario en DATABASE_URL")
	}
	clave, _ := app.User.Password()
	db, err := pgxpool.New(ctx, dueno)
	if err != nil {
		return err
	}
	defer db.Close()
	return almacen.Migrar(ctx, db, app.User.Username(), clave)
}
