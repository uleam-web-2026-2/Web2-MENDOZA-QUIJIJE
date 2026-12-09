package main

import (
	"context"
	"eventosports/internal/asistente"
	"eventosports/internal/cola"
	"eventosports/internal/configuracion"
	"eventosports/internal/datos"
	"eventosports/internal/eventosports"
	"eventosports/internal/herramientas"
	"eventosports/internal/modelos"
	"eventosports/internal/negocio"
	"eventosports/internal/reportes"
	"eventosports/internal/sesion"
	"flag"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	// Registros en JSON, una línea por evento (los lee el panel de Render).
	// log.Printf y log.Fatal también salen por aquí.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	migrar := flag.Bool("migrar", false, "con el dueño de las tablas: migra, siembra y da permisos al usuario de la API; después termina")
	catalogo := flag.Bool("catalogo", false, "con el dueño de las tablas: agrega las canchas y los eventos del catálogo; después termina")
	pagosDemo := flag.Bool("pagos-demo", false, "solo en local: el catálogo y además pagos de ejemplo con DeUna y efectivo; después termina")
	flag.Parse()
	if *catalogo || *pagosDemo {
		if err := catalogoConDueno(&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}, *pagosDemo); err != nil {
			log.Fatal("catálogo: ", err)
		}
		if *pagosDemo {
			log.Println("catálogo y pagos de ejemplo listos: DeUna y efectivo por confirmar, confirmados y vencidos")
		} else {
			log.Println("catálogo listo: canchas y eventos agregados")
		}
		return
	}
	c, err := configuracion.Leer()
	if err != nil {
		log.Fatal(err)
	}
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	if *migrar {
		if err := migrarConDueno(c, cfg); err != nil {
			log.Fatal("migración: ", err)
		}
		log.Println("migración lista: tablas, ejemplos y permisos del usuario de la API")
		return
	}
	// La API se conecta con su propio usuario (DATABASE_URL), que no es
	// superusuario ni dueño de las tablas. Por eso ya no corre AutoMigrate:
	// las tablas las crea y las cambia el dueño con go run . -migrar.
	db, err := gorm.Open(postgres.Open(c.Base), cfg)
	if err != nil {
		log.Fatal("no se pudo conectar a PostgreSQL; revise DATABASE_URL y el servicio")
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	r := chi.NewRouter()
	// CORS arriba de todo: responde las peticiones previas (OPTIONS), que
	// no tienen manejador ni token. Mínimo privilegio: se nombran los front
	// (ORIGENES_PERMITIDOS), no "*", y solo los métodos que usa la API (no hay PUT ni DELETE).
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: c.Origenes,
		AllowedMethods: []string{"GET", "POST", "PATCH"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300, // segundos que el navegador recuerda la respuesta
	}))
	// Detrás del proxy de Render, la IP del cliente llega en la cabecera
	// CABECERA_IP; sin la variable se usa la de la conexión.
	r.Use(ipDelCliente(c.CabeceraIP))
	r.Use(middleware.ClientIPFromRemoteAddr) // anota la IP del cliente
	// Registro de cada petición (debajo de CORS: las previas no se anotan).
	// Solo la ruta: el ?token= de GET /ws no llega a los registros.
	r.Use(registrarPeticiones(slog.Default()))
	tokens := sesion.NuevosTokens(c.Secreto)
	servicio := &negocio.Servicio{Almacen: &datos.AlmacenGORM{DB: db}}
	// Los avisos: el servicio avisa al jugador cuando cambia su inscripción
	// y al organizador del evento cuando alguien se inscribe en él.
	// GET /ws queda en Rutas, fuera del guardia (el token va en la dirección).
	avisos := eventosports.NuevosAvisos(tokens, c.Origenes)
	servicio.AvisarCon(avisos)
	// Hito 3 · pagos: el servicio deja cobro_pedido en la cola (en la misma
	// transacción que la solicitud) y aquí se escucha cobro_resuelto cada
	// 2 s. Ninguna llamada HTTP a pagos: si pagos está caído, el pago queda
	// pendiente y la API sigue respondiendo.
	servicio.CobrarCon(&datos.AlmacenGORM{DB: db})
	go cola.Escuchar(context.Background(), sqlDB, negocio.TemaCobroResuelto, 2*time.Second, eventosports.AtenderCobros(servicio))
	// Login: 5 intentos por minuto por IP; el sexto recibe 429 con Retry-After.
	limiteLogin := httprate.LimitBy(5, time.Minute, porIP)
	// Registro: 20 cuentas por hora por IP. Alcanza para varias personas
	// detrás de la misma IP (la red de la universidad, los datos móviles) y
	// frena a quien crea cuentas en serie.
	limiteRegistro := httprate.LimitBy(20, time.Hour, porIP)
	// Vivo: GET /salud responde 200 solo si la base contesta al ping.
	// Hito 3 · IA: el proveedor sale de PROVEEDOR_IA; el negocio no lo sabe.
	modelo, err := modelos.Elegir(os.Getenv)
	if err != nil {
		log.Fatal("configuración: ", err)
	}
	ayudante := asistente.Nuevo(modelo, c.TiempoIA)
	(&eventosports.Manejador{Servicio: servicio, Sesion: &sesion.Manejador{DB: db, Tokens: tokens}, LimiteLogin: limiteLogin, LimiteRegistro: limiteRegistro, Avisos: avisos, Vivo: sqlDB.PingContext, Asistente: ayudante, LimiteIA: c.LimiteIA, Reportes: reportes.Manejador(servicio)}).Rutas(r, tokens)
	// Hito 3 · MCP: otra puerta al mismo servicio, con el mismo token. Va en
	// el mismo programa que la API, así lo que hace la IA dispara el mismo
	// aviso por WebSocket; y fuera del grupo de Autenticar, porque su guardia
	// es el del SDK (acepta también ?token=).
	r.Handle("/mcp", herramientas.Manejador(herramientas.Nuevo(servicio), tokens))
	servidor := &http.Server{Addr: ":" + c.Puerto, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: configuracion.TiempoEscritura}
	log.Printf("EventoSports listo en http://localhost:%s", c.Puerto)
	log.Fatal(servidor.ListenAndServe())
}

func ipDelCliente(cabecera string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cabecera != "" {
				if ip := r.Header.Get(cabecera); ip != "" {
					r.RemoteAddr = ip
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// porIP dice a quién se le cuenta cada petición: a la IP que anotó
// ClientIPFromRemoteAddr. Si no se pudo leer una IP válida, se cuenta por
// RemoteAddr, para que no todos los clientes compartan el mismo límite.
func porIP(r *http.Request) (string, error) {
	if ip := middleware.GetClientIP(r.Context()); ip != "" {
		return httprate.CanonicalizeIP(ip), nil
	}
	return r.RemoteAddr, nil
}
