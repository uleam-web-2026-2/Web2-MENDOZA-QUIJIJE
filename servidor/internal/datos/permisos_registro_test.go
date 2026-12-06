package datos

import (
	"errors"
	"eventosports/internal/modelo"
	"eventosports/internal/sesion"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Hito 3 · el registro corre con el usuario de la API, no con el dueño. Si a
// permisosAPI le faltara un permiso (INSERT en cuentas, usuarios o embudo,
// o la secuencia de cuentas), en Render el registro daría 500; aquí falla
// la prueba. Y con esos permisos sigue sin poder borrar.
func TestUsuarioAPIPuedeRegistrarYNoBorrar(t *testing.T) {
	usuario := fmt.Sprintf("prueba_api_%d", time.Now().UnixNano())
	dueno := conEsquemaYRoles(t, usuario)
	if err := SembrarDemo(dueno); err != nil {
		t.Fatal(err)
	}
	const clave = "clave-del-usuario-api"
	if err := PrepararUsuarioAPI(dueno, usuario, clave); err != nil {
		t.Fatal(err)
	}
	// En Neon las tablas están en public; aquí, en el esquema de la prueba,
	// que también necesita USAGE para el usuario de la API.
	var esquema string
	dueno.Raw("SELECT current_schema()").Scan(&esquema)
	if err := ordenConFormato(dueno, "SELECT format('GRANT USAGE ON SCHEMA %I TO %I', ?::text, ?::text)", esquema, usuario); err != nil {
		t.Fatal(err)
	}
	api := conectarComo(t, dueno, usuario, clave)

	m := &sesion.Manejador{DB: api, Tokens: sesion.NuevosTokens("secreto-solo-de-las-pruebas")}
	req := httptest.NewRequest("POST", "/registro", strings.NewReader(`{"usuario":"julia","clave":"cancha-2026","correo":"julia@example.com","origen":"instagram"}`))
	rec := httptest.NewRecorder()
	m.Registrar(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("el usuario de la API no pudo registrar: %d %s", rec.Code, rec.Body.String())
	}
	var e modelo.Embudo
	if err := api.First(&e, "origen = ?", "instagram").Error; err != nil {
		t.Fatalf("el usuario de la API no lee el embudo: %v", err)
	}
	ahora := time.Now()
	if err := api.Model(&e).Update("completo_con_cupon", ahora).Error; err != nil {
		t.Fatalf("el usuario de la API tiene que poder anotar el cupón: %v", err)
	}
	for _, orden := range []string{"DELETE FROM cuentas", "DELETE FROM usuarios", "DELETE FROM embudo", "UPDATE embudo SET origen = 'tiktok'", "UPDATE usuarios SET origen = 'tiktok'"} {
		// 42501 es «permiso denegado» en cualquier idioma del servidor.
		var pg *pgconn.PgError
		if err := api.Exec(orden).Error; !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s: el usuario de la API no debía poder (dio %v)", orden, err)
		}
	}
}

// conectarComo abre otra conexión a la misma base y al mismo esquema, con
// otro usuario.
func conectarComo(t *testing.T, dueno *gorm.DB, usuario, clave string) *gorm.DB {
	t.Helper()
	var esquema string
	dueno.Raw("SELECT current_schema()").Scan(&esquema)
	dsn := dueno.Config.Dialector.(*postgres.Dialector).Config.DSN
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(usuario, clave)
	q := u.Query()
	q.Set("search_path", esquema)
	u.RawQuery = q.Encode()
	db, err := gorm.Open(postgres.Open(u.String()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("no se pudo entrar como %s: %v", usuario, err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { sqlDB.Close() })
	return db
}
