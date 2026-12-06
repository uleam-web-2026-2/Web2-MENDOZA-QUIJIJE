package datos

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// conEsquemaYRoles abre la base de pruebas con el dueño de las tablas, en un
// esquema nuevo con las tablas migradas. Los roles son de todo el servidor,
// no del esquema: al terminar se les quitan los permisos y se borran.
func conEsquemaYRoles(t *testing.T, roles ...string) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		valores, _ := godotenv.Read("../../.env")
		dsn = valores["MIGRACION_DATABASE_URL"]
	}
	if dsn == "" {
		t.Skip("integracion PostgreSQL: configure TEST_DATABASE_URL o MIGRACION_DATABASE_URL en servidor/.env")
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "postgres" && u.Scheme != "postgresql" {
		t.Fatal("la URL de pruebas debe ser postgres:// o postgresql://")
	}
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	admin, err := gorm.Open(postgres.Open(dsn), cfg)
	if err != nil {
		t.Fatal("no se pudo conectar a la base de pruebas")
	}
	sqlAdmin, _ := admin.DB()
	esquema := fmt.Sprintf("permisos_test_%d", time.Now().UnixNano())
	if err := ordenConFormato(admin, "SELECT format('CREATE SCHEMA %I', ?::text)", esquema); err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", esquema)
	u.RawQuery = q.Encode()
	db, err := gorm.Open(postgres.Open(u.String()), cfg)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() {
		sqlDB.Close()
		// DROP ROLE se niega mientras el rol tenga algún permiso.
		for _, rol := range roles {
			for _, orden := range []string{
				"SELECT format('REVOKE ALL ON DATABASE %I FROM %I', current_database(), ?::text) WHERE EXISTS (SELECT 1 FROM pg_roles WHERE rolname = ?)",
				"SELECT format('REVOKE ALL ON SCHEMA public FROM %I', ?::text) WHERE EXISTS (SELECT 1 FROM pg_roles WHERE rolname = ?)",
			} {
				if err := ordenSiHay(admin, orden, rol, rol); err != nil {
					t.Error(err)
				}
			}
		}
		if err := ordenConFormato(admin, "SELECT format('DROP SCHEMA %I CASCADE', ?::text)", esquema); err != nil {
			t.Error(err)
		}
		for _, rol := range roles {
			if err := ordenConFormato(admin, "SELECT format('DROP ROLE IF EXISTS %I', ?::text)", rol); err != nil {
				t.Error(err)
			}
		}
		sqlAdmin.Close()
	})
	if err := Migrar(db); err != nil {
		t.Fatal(err)
	}
	return db
}

// ordenSiHay es ordenConFormato cuando la plantilla puede no devolver
// ninguna orden (el rol nunca llegó a crearse).
func ordenSiHay(db *gorm.DB, plantilla string, valores ...any) error {
	var ordenes []string
	if err := db.Raw(plantilla, valores...).Scan(&ordenes).Error; err != nil {
		return err
	}
	for _, orden := range ordenes {
		if err := db.Exec(orden).Error; err != nil {
			return err
		}
	}
	return nil
}

// La segunda migración encuentra al usuario de la API ya creado y le cambia
// la clave con ALTER ROLE. Con PostgreSQL 16 y un dueño que no es
// superusuario (neondb_owner en Neon), nombrar NOSUPERUSER o NOREPLICATION
// en ALTER ROLE daba "permission denied to alter role".
func TestPrepararUsuarioAPIDosVeces(t *testing.T) {
	usuario := fmt.Sprintf("prueba_api_%d", time.Now().UnixNano())
	db := conEsquemaYRoles(t, usuario)
	if err := PrepararUsuarioAPI(db, usuario, "primera-clave"); err != nil {
		t.Fatalf("primera vez (CREATE ROLE): %v", err)
	}
	if err := PrepararUsuarioAPI(db, usuario, "segunda-clave"); err != nil {
		t.Fatalf("segunda vez (ALTER ROLE): %v", err)
	}
	var a atributosRol
	db.Raw("SELECT rolsuper, rolcreatedb, rolreplication, rolbypassrls FROM pg_roles WHERE rolname = ?", usuario).Scan(&a)
	if a.Rolsuper || a.Rolcreatedb || a.Rolreplication || a.Rolbypassrls {
		t.Fatalf("el usuario de la API quedó con atributos de más: %+v", a)
	}
}

// Si a mano alguien hizo al usuario de la API miembro de otro rol, la
// migración no lo deja pasar: con ese rol podría heredar más permisos.
func TestPrepararUsuarioAPIRechazaMiembroDeOtroRol(t *testing.T) {
	usuario := fmt.Sprintf("prueba_api_%d", time.Now().UnixNano())
	grupo := usuario + "_grupo"
	db := conEsquemaYRoles(t, usuario, grupo)
	if err := PrepararUsuarioAPI(db, usuario, "una-clave"); err != nil {
		t.Fatal(err)
	}
	if err := ordenConFormato(db, "SELECT format('CREATE ROLE %I NOLOGIN', ?::text)", grupo); err != nil {
		t.Fatal(err)
	}
	if err := ordenConFormato(db, "SELECT format('GRANT %I TO %I', ?::text, ?::text)", grupo, usuario); err != nil {
		t.Fatal(err)
	}
	err := PrepararUsuarioAPI(db, usuario, "otra-clave")
	if err == nil || !strings.Contains(err.Error(), "otros roles") {
		t.Fatalf("esperaba que la migración se negara, dio: %v", err)
	}
}
