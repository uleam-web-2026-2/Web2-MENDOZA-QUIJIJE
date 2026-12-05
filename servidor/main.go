package main

import (
	"eventosports/internal/configuracion"
	"eventosports/internal/datos"
	"eventosports/internal/eventosports"
	"eventosports/internal/negocio"
	"eventosports/internal/sesion"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"net/http"
	"time"
)

func main() {
	c, err := configuracion.Leer()
	if err != nil {
		log.Fatal(err)
	}
	db, err := gorm.Open(postgres.Open(c.Base), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatal("no se pudo conectar a PostgreSQL; revise DATABASE_URL y el servicio")
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	if err := datos.Migrar(db); err != nil {
		log.Fatal("no se pudieron crear las tablas: ", err)
	}
	if c.Demo {
		if err := datos.SembrarDemo(db); err != nil {
			log.Fatal("no se pudieron preparar los ejemplos: ", err)
		}
	}
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   c.Origenes,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(ipDelCliente(c.CabeceraIP))

	tokens := sesion.NuevosTokens(c.Secreto)
	servicio := &negocio.Servicio{Almacen: &datos.AlmacenGORM{DB: db}}
	(&eventosports.Manejador{Servicio: servicio, Sesion: &sesion.Manejador{DB: db, Tokens: tokens}}).Rutas(r, tokens)
	servidor := &http.Server{Addr: ":" + c.Puerto, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second}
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
