package main

import (
	"errors"
	"eventosports/internal/configuracion"
	"eventosports/internal/datos"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// migrarConDueno corre con go run . -migrar. Se conecta con el dueño de las
// tablas (MIGRACION_DATABASE_URL), crea o cambia las tablas, siembra los
// ejemplos si DEMO_SEED=true y deja al usuario de DATABASE_URL con los
// permisos justos. La API, al arrancar normal, ya no migra.
func migrarConDueno(c configuracion.Config, cfg *gorm.Config) error {
	if c.Migracion == "" {
		return errors.New("falta MIGRACION_DATABASE_URL (el usuario dueño de las tablas)")
	}
	api, err := url.Parse(c.Base)
	if err != nil || api.User == nil || api.User.Username() == "" {
		return errors.New("DATABASE_URL debe traer el usuario de la API")
	}
	dueno, err := url.Parse(c.Migracion)
	if err != nil || dueno.User == nil {
		return errors.New("MIGRACION_DATABASE_URL debe traer el usuario dueño de las tablas")
	}
	if api.User.Username() == dueno.User.Username() {
		return errors.New("la API no puede conectarse con el dueño de las tablas: use otro usuario en DATABASE_URL")
	}
	clave, _ := api.User.Password()

	db, err := gorm.Open(postgres.Open(c.Migracion), cfg)
	if err != nil {
		return errors.New("no se pudo conectar con MIGRACION_DATABASE_URL")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	if err := datos.Migrar(db); err != nil {
		return err
	}
	if c.Demo {
		if err := datos.SembrarDemo(db); err != nil {
			return err
		}
	}
	if err := datos.PrepararUsuarioAPI(db, api.User.Username(), clave); err != nil {
		return err
	}
	// Hito 3 · el usuario con el que pagos entra a la cola. Opcional: sin
	// MIGRACION_COLA_URL, la migración no lo toca.
	if c.MigracionCola == "" {
		return nil
	}
	cola, err := url.Parse(c.MigracionCola)
	if err != nil || cola.User == nil || cola.User.Username() == "" {
		return errors.New("MIGRACION_COLA_URL debe traer el usuario de pagos para la cola")
	}
	if u := cola.User.Username(); u == api.User.Username() || u == dueno.User.Username() {
		return errors.New("pagos entra a la cola con su propio usuario, no con el de la API ni el dueño")
	}
	claveCola, _ := cola.User.Password()
	return datos.PrepararUsuarioCola(db, cola.User.Username(), claveCola)
}

// catalogoConDueno corre con go run . -catalogo: solo necesita
// MIGRACION_DATABASE_URL (el dueño de las tablas) y agrega las canchas y los
// eventos del catálogo. Agrega a las tablas lo que les falte, sin tocar
// usuarios ni permisos.
func catalogoConDueno(cfg *gorm.Config, conPagosDemo bool) error {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return err
	}
	cadena := os.Getenv("MIGRACION_DATABASE_URL")
	if cadena == "" {
		return errors.New("falta MIGRACION_DATABASE_URL (el usuario dueño de las tablas)")
	}
	// Los pagos de ejemplo son solo para la demostración local: nunca en Neon.
	if conPagosDemo {
		if u, err := url.Parse(cadena); err != nil || strings.Contains(u.Hostname(), "neon.tech") {
			return errors.New("-pagos-demo es solo para la base local (Docker), no para Neon")
		}
	}
	db, err := gorm.Open(postgres.Open(cadena), cfg)
	if err != nil {
		return errors.New("no se pudo conectar con MIGRACION_DATABASE_URL")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	// Primero las tablas al día (por ejemplo, la columna genero de eventos);
	// AutoMigrate solo agrega lo que falta y no borra nada.
	if err := datos.Migrar(db); err != nil {
		return err
	}
	if err := datos.SembrarCatalogo(db); err != nil {
		return err
	}
	if conPagosDemo {
		return datos.SembrarDemostracion(db)
	}
	return nil
}
