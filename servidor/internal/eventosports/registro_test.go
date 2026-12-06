package eventosports

import (
	"encoding/json"
	"eventosports/internal/modelo"
	"eventosports/internal/sesion"
	"strings"
	"testing"
	"time"
)

// Hito 3 · criterio 1.1: cada ruta que recibe datos responde 400 o 422 con
// un cuerpo {}. El registro y el login lo rechazan antes de tocar la base
// (estas pruebas no tienen base: si la tocaran, caerían).
func TestRegistroYLoginValidanAntesDeLaBase(t *testing.T) {
	for _, caso := range []struct {
		nombre, ruta, cuerpo string
		codigo               int
	}{
		{"registro vacío", "/registro", `{}`, 400},
		{"registro JSON roto", "/registro", `{"usuario":`, 400},
		{"registro sin correo", "/registro", `{"usuario":"carla","clave":"cancha-2026"}`, 400},
		{"usuario con espacios", "/registro", `{"usuario":"carla m","clave":"cancha-2026","correo":"carla@example.com"}`, 400},
		{"clave corta", "/registro", `{"usuario":"carla","clave":"corta","correo":"carla@example.com"}`, 400},
		{"clave igual al usuario", "/registro", `{"usuario":"carlamero","clave":"CarlaMero","correo":"carla@example.com"}`, 400},
		{"correo inválido", "/registro", `{"usuario":"carla","clave":"cancha-2026","correo":"carla.example.com"}`, 400},
		{"rol que no existe", "/registro", `{"usuario":"carla","clave":"cancha-2026","correo":"carla@example.com","rol":"admin"}`, 422},
		{"login vacío", "/login", `{}`, 400},
		{"login sin clave", "/login", `{"usuario":"ana"}`, 400},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			esperar(t, llamar(enrutadorCon(""), "POST", caso.ruta, caso.cuerpo, ""), caso.codigo)
		})
	}
}

type registrado struct {
	ID      uint   `json:"id"`
	Usuario string `json:"usuario"`
	Rol     string `json:"rol"`
	Origen  string `json:"origen"`
	Token   string `json:"token"`
}

// Con la base de verdad: quien llega por ?ref=tiktok y se registra queda con
// su origen en el perfil y con su fila del embudo; entra con el token que le
// dio el registro y puede inscribirse.
func TestIntegracionRegistroGuardaElOrigen(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorDB(db)
	llego := time.Now().Add(-2 * time.Hour).UTC().Truncate(time.Second)
	cuerpo := `{"usuario":"Carla.Mero","clave":"cancha-2026","correo":"Carla@Example.com","nombre":"Carla Mero","acepta_contacto":true,"origen":"TikTok","llego":"` + llego.Format(time.RFC3339) + `"}`
	r := llamar(h, "POST", "/registro", cuerpo, "")
	esperar(t, r, 201)
	var c registrado
	if err := json.Unmarshal(r.Body.Bytes(), &c); err != nil || c.Token == "" {
		t.Fatalf("el registro tenía que devolver el token: %s", r.Body.String())
	}
	if c.Usuario != "carla.mero" || c.Rol != sesion.RolJugador || c.Origen != "tiktok" {
		t.Fatalf("usuario, rol u origen mal normalizados: %+v", c)
	}

	var perfil modelo.Usuario
	if err := db.First(&perfil, c.ID).Error; err != nil {
		t.Fatalf("no se creó el perfil con el ID de la cuenta: %v", err)
	}
	if perfil.Origen == nil || *perfil.Origen != "tiktok" || !perfil.AceptaContacto || perfil.Correo != "carla@example.com" || perfil.Nombre != "Carla Mero" {
		t.Fatalf("perfil mal guardado: %+v", perfil)
	}
	var cuenta sesion.Usuario
	if err := db.First(&cuenta, c.ID).Error; err != nil || !strings.HasPrefix(cuenta.ClaveHash, "$2") {
		t.Fatal("la cuenta tenía que guardar el resumen bcrypt, no la clave")
	}
	var e modelo.Embudo
	if err := db.First(&e, "usuario_id = ?", c.ID).Error; err != nil {
		t.Fatalf("falta la fila del embudo: %v", err)
	}
	if e.Origen != "tiktok" || !e.Llego.Equal(llego) || e.Registrado.Before(e.Llego) || e.CompletoConCupon != nil {
		t.Fatalf("fila del embudo mal guardada: %+v", e)
	}

	// El token del registro sirve, y la contraseña también.
	esperar(t, llamar(h, "GET", "/inscripciones", "", c.Token), 200)
	login(t, h, "carla.mero", "cancha-2026")
	crearReserva(t, h, 25, c.Token)

	// Ni el usuario ni el correo se repiten, y el intento no deja nada a medias.
	esperar(t, llamar(h, "POST", "/registro", `{"usuario":"carla.mero","clave":"otra-clave-1","correo":"otra@example.com"}`, ""), 409)
	esperar(t, llamar(h, "POST", "/registro", `{"usuario":"carla2","clave":"otra-clave-1","correo":"carla@example.com"}`, ""), 409)
	var cuentas int64
	db.Model(&sesion.Usuario{}).Where("nombre = ?", "carla2").Count(&cuentas)
	if cuentas != 0 {
		t.Fatal("el registro rechazado por el correo dejó la cuenta creada")
	}
}

// Sin ?ref= el origen es "directo"; con un ?ref= que no es un código, "otro".
// Una llegada futura no se cree: cuenta desde el registro.
func TestIntegracionRegistroSinOrigenOConOrigenRaro(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorDB(db)
	for _, caso := range []struct{ cuerpo, origen, rol string }{
		{`{"usuario":"pedro","clave":"cancha-2026","correo":"pedro@example.com"}`, sesion.SinOrigen, sesion.RolJugador},
		{`{"usuario":"rosa","clave":"cancha-2026","correo":"rosa@example.com","origen":"<script>","llego":"2999-01-01T00:00:00Z","rol":"organizador"}`, sesion.OtroOrigen, sesion.RolOrganizador},
	} {
		r := llamar(h, "POST", "/registro", caso.cuerpo, "")
		esperar(t, r, 201)
		var c registrado
		json.Unmarshal(r.Body.Bytes(), &c)
		var e modelo.Embudo
		if err := db.First(&e, "usuario_id = ?", c.ID).Error; err != nil {
			t.Fatal(err)
		}
		if c.Origen != caso.origen || e.Origen != caso.origen || c.Rol != caso.rol {
			t.Fatalf("esperaba origen %q y rol %q, quedó %+v / %+v", caso.origen, caso.rol, c, e)
		}
		if e.Llego.After(e.Registrado) {
			t.Fatalf("la llegada no puede ser después del registro: %+v", e)
		}
	}
}

// GET /sedes: el selector de sedes de «Crear evento», solo del organizador.
func TestIntegracionSedes(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorDB(db)
	esperar(t, llamar(h, "GET", "/sedes", "", ""), 401)
	esperar(t, llamar(h, "GET", "/sedes", "", login(t, h, "ana", "ana-2026")), 403)
	r := llamar(h, "GET", "/sedes", "", login(t, h, "luis", "luis-2026"))
	esperar(t, r, 200)
	var sedes []modelo.Sede
	if err := json.Unmarshal(r.Body.Bytes(), &sedes); err != nil {
		t.Fatal(err)
	}
	if len(sedes) != 1 || sedes[0].Nombre != "Cancha El Palmar" || sedes[0].Ciudad != "Manta" {
		t.Fatalf("esperaba la sede de la semilla, llegó %+v", sedes)
	}
}
