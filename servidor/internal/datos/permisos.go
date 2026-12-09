package datos

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// Semana 12 · reto. Lo único que puede hacer el usuario de la API, tabla por
// tabla. Ninguna tiene DELETE (la API no borra registros) ni TRUNCATE.
var permisosAPI = []struct{ tabla, permisos string }{
	{"cuentas", "SELECT, INSERT"},  // POST /login la lee; POST /registro crea la cuenta
	{"usuarios", "SELECT, INSERT"}, // perfiles; POST /registro crea el del nuevo usuario
	{"sedes", "SELECT"},            // filtro ?ciudad=, vista del evento y GET /sedes
	// El evento se crea, pero nunca se cambia. UPDATE (cupos) está solo
	// porque PostgreSQL pide UPDATE en alguna columna para SELECT ... FOR
	// UPDATE, el bloqueo que evita vender dos veces el último cupo.
	{"eventos", "SELECT, INSERT, UPDATE (cupos)"},
	{"inscripciones", "SELECT, INSERT, UPDATE (estado)"}, // solo cambia el estado
	{"pagos", "SELECT, INSERT, UPDATE (verificado)"},     // solo se marca verificado
	// Hito 3 · embudo: la fila nace en el registro; después solo se anota
	// cuándo completó la operación con el cupón.
	{"embudo", "SELECT, INSERT, UPDATE (completo_con_cupon)"},
	// Hito 3 · pagos: la solicitud solo cambia al llegar cobro_resuelto.
	{"solicitudes_pago", "SELECT, INSERT, UPDATE (estado, monto_cobrado, motivo, resuelto)"},
	// Cambio del cliente: el pago local solo cambia de estado al confirmarse,
	// vencerse o anularse.
	{"pagos_locales", "SELECT, INSERT, UPDATE (estado, comprobante, resuelto)"},
	// La cola: la API publica cobro_pedido y marca procesado cobro_resuelto.
	{"cola_mensajes", "SELECT, INSERT, UPDATE (procesado_en)"},
}

// Las tablas en las que la API inserta toman el id de una secuencia, que es
// otro objeto de la base y tiene su propio permiso.
var secuenciasAPI = []string{"cuentas_id_seq", "eventos_id_seq", "inscripciones_id_seq", "pagos_id_seq", "solicitudes_pago_id_seq", "pagos_locales_id_seq", "cola_mensajes_id_seq"}

// Hito 3 · pagos entra a la base de la API solo para la cola, con su propio
// usuario: lee y publica mensajes, y nada más (ni cuentas, ni inscripciones).
var permisosCola = []struct{ tabla, permisos string }{
	{"cola_mensajes", "SELECT, INSERT, UPDATE (procesado_en)"},
}
var secuenciasCola = []string{"cola_mensajes_id_seq"}

// PrepararUsuarioAPI crea (o actualiza) el usuario de la API sin
// superusuario y le deja exactamente los permisos de permisosAPI. La corre
// el dueño de las tablas en go run . -migrar, después de Migrar.
func PrepararUsuarioAPI(db *gorm.DB, usuario, clave string) error {
	return prepararUsuario(db, usuario, clave, permisosAPI, secuenciasAPI)
}

// PrepararUsuarioCola hace lo mismo con el usuario con el que pagos entra a
// la cola (pagos_cola): solo cola_mensajes y su secuencia.
func PrepararUsuarioCola(db *gorm.DB, usuario, clave string) error {
	return prepararUsuario(db, usuario, clave, permisosCola, secuenciasCola)
}

func prepararUsuario(db *gorm.DB, usuario, clave string, permisos []struct{ tabla, permisos string }, secuencias []string) error {
	if usuario == "" || clave == "" {
		return errors.New("falta el usuario o la clave")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var existe bool
		if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = ?)", usuario).Scan(&existe).Error; err != nil {
			return err
		}
		crear := "SELECT format('CREATE ROLE %I WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD %L', ?::text, ?::text)"
		if existe {
			// PostgreSQL 16: quien no es superusuario (neondb_owner en Neon)
			// no puede ni nombrar SUPERUSER, CREATEDB, REPLICATION o BYPASSRLS
			// en ALTER ROLE, aunque sea para quitarlos ("Only roles with the
			// REPLICATION attribute may change the REPLICATION attribute").
			// Con CREATEROLE y la opción ADMIN sobre el rol sí cambia la clave,
			// LOGIN, CREATEROLE e INHERIT; los otros cuatro se revisan abajo.
			crear = "SELECT format('ALTER ROLE %I WITH LOGIN NOCREATEROLE NOINHERIT PASSWORD %L', ?::text, ?::text)"
		}
		if err := ordenConFormato(tx, crear, usuario, clave); err != nil {
			return err
		}
		if err := revisarAtributos(tx, usuario); err != nil {
			return err
		}
		// Se quita todo y se vuelve a dar solo lo de la lista: si alguien
		// agregó un permiso a mano, la próxima migración lo borra.
		for _, consulta := range []string{
			"SELECT format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), ?::text)",
			"SELECT format('GRANT USAGE ON SCHEMA public TO %I', ?::text)",
			"SELECT format('REVOKE ALL ON ALL TABLES IN SCHEMA public FROM %I', ?::text)",
			"SELECT format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM %I', ?::text)",
		} {
			if err := ordenConFormato(tx, consulta, usuario); err != nil {
				return err
			}
		}
		for _, p := range permisos {
			if err := ordenConFormato(tx, "SELECT format('GRANT %s ON TABLE %I TO %I', ?::text, ?::text, ?::text)", p.permisos, p.tabla, usuario); err != nil {
				return err
			}
		}
		for _, s := range secuencias {
			if err := ordenConFormato(tx, "SELECT format('GRANT USAGE ON SEQUENCE %I TO %I', ?::text, ?::text)", s, usuario); err != nil {
				return err
			}
		}
		return nil
	})
}

// ordenConFormato arma la orden en PostgreSQL con format(): %I cita un
// nombre y %L un valor, y los valores viajan como parámetros. Hace falta
// porque CREATE ROLE, ALTER ROLE y GRANT no aceptan parámetros ($1). La
// plantilla siempre es un texto fijo del código.
func ordenConFormato(tx *gorm.DB, plantilla string, valores ...any) error {
	var orden string
	if err := tx.Raw(plantilla, valores...).Scan(&orden).Error; err != nil {
		return err
	}
	return conDetalle(tx.Exec(orden).Error)
}

// atributosRol es lo que ALTER ROLE no le puede quitar al usuario de la API
// sin un superusuario, más los roles de los que es miembro.
type atributosRol struct {
	Rolsuper, Rolcreatedb, Rolreplication, Rolbypassrls bool
	Grupos                                              int64
}

// revisarAtributos lee pg_roles en vez de imponer los atributos: si el
// usuario de la API tiene alguno de más (alguien se lo dio a mano), la
// migración se detiene y dice cuál, para quitárselo con un superusuario.
func revisarAtributos(tx *gorm.DB, usuario string) error {
	var a atributosRol
	if err := tx.Raw(`SELECT r.rolsuper, r.rolcreatedb, r.rolreplication, r.rolbypassrls,
			(SELECT count(*) FROM pg_auth_members m WHERE m.member = r.oid) AS grupos
		FROM pg_roles r WHERE r.rolname = ?`, usuario).Scan(&a).Error; err != nil {
		return err
	}
	var sobran []string
	for _, s := range []struct {
		tiene  bool
		nombre string
	}{
		{a.Rolsuper, "SUPERUSER"},
		{a.Rolcreatedb, "CREATEDB"},
		{a.Rolreplication, "REPLICATION"},
		{a.Rolbypassrls, "BYPASSRLS"},
		{a.Grupos > 0, "es miembro de otros roles"},
	} {
		if s.tiene {
			sobran = append(sobran, s.nombre)
		}
	}
	if len(sobran) > 0 {
		return fmt.Errorf("el usuario %s tiene permisos de más (%s): quíteselos con un superusuario y vuelva a migrar", usuario, strings.Join(sobran, ", "))
	}
	return nil
}

// conDetalle agrega el DETAIL de PostgreSQL, que dice qué permiso faltó.
// Sin él, el registro solo decía "permission denied to alter role". El
// detalle no trae la orden, así que la clave no llega al registro.
func conDetalle(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Detail != "" {
		return fmt.Errorf("%w (%s)", err, pg.Detail)
	}
	return err
}
