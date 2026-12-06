package almacen

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Lo único que puede hacer el usuario con el que corre pagos (pagos_app) en
// su base: cobrar y leer cupones. Sin DELETE y sin cambiar cupones.
var permisosApp = []struct{ tabla, permisos string }{
	{"cobros", "SELECT, INSERT, UPDATE (estado, motivo, terminado_en)"},
	{"cupones", "SELECT"},
}

// Migrar la corre el dueño de la base de pagos (go run . -migrar): crea las
// tablas y el cupón, y deja al usuario de pagos con los permisos justos.
func Migrar(ctx context.Context, dueno *pgxpool.Pool, usuario, clave string) error {
	if usuario == "" || clave == "" {
		return errors.New("falta el usuario o la clave de pagos")
	}
	if _, err := dueno.Exec(ctx, Esquema); err != nil {
		return err
	}
	var existe bool
	if err := dueno.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)", usuario).Scan(&existe); err != nil {
		return err
	}
	// Las mismas órdenes que la API (servidor/internal/datos/permisos.go):
	// en PostgreSQL 16, quien no es superusuario no puede nombrar SUPERUSER,
	// CREATEDB, REPLICATION ni BYPASSRLS en ALTER ROLE.
	crear := "SELECT format('CREATE ROLE %I WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD %L', $1::text, $2::text)"
	if existe {
		crear = "SELECT format('ALTER ROLE %I WITH LOGIN NOCREATEROLE NOINHERIT PASSWORD %L', $1::text, $2::text)"
	}
	if err := ordenConFormato(ctx, dueno, crear, usuario, clave); err != nil {
		return err
	}
	var sobra bool
	if err := dueno.QueryRow(ctx, `SELECT r.rolsuper OR r.rolcreatedb OR r.rolreplication OR r.rolbypassrls
			OR EXISTS (SELECT 1 FROM pg_auth_members m WHERE m.member = r.oid)
		FROM pg_roles r WHERE r.rolname = $1`, usuario).Scan(&sobra); err != nil {
		return err
	}
	if sobra {
		return fmt.Errorf("el usuario %s tiene permisos de más o es miembro de otro rol: bórrelo y vuelva a migrar", usuario)
	}
	for _, plantilla := range []string{
		"SELECT format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), $1::text)",
		"SELECT format('GRANT USAGE ON SCHEMA public TO %I', $1::text)",
		"SELECT format('REVOKE ALL ON ALL TABLES IN SCHEMA public FROM %I', $1::text)",
	} {
		if err := ordenConFormato(ctx, dueno, plantilla, usuario); err != nil {
			return err
		}
	}
	for _, p := range permisosApp {
		if err := ordenConFormato(ctx, dueno, "SELECT format('GRANT %s ON TABLE %I TO %I', $1::text, $2::text, $3::text)", p.permisos, p.tabla, usuario); err != nil {
			return err
		}
	}
	return nil
}

// ordenConFormato: PostgreSQL arma la orden con format() (%I cita un nombre,
// %L un valor) porque CREATE ROLE y GRANT no aceptan parámetros. La
// plantilla siempre es un texto fijo del código.
func ordenConFormato(ctx context.Context, db *pgxpool.Pool, plantilla string, valores ...any) error {
	var orden string
	if err := db.QueryRow(ctx, plantilla, valores...).Scan(&orden); err != nil {
		return err
	}
	_, err := db.Exec(ctx, orden)
	return err
}
