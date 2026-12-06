package sesion

// Hito 3 · registro y embudo. POST /registro crea, en una sola transacción,
// la cuenta (cuentas: usuario y resumen de la clave), el perfil del negocio
// (usuarios, con el mismo ID, el origen y si acepta que lo contacten) y su
// fila del embudo (origen, cuándo llegó y cuándo se registró).

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"eventosports/internal/modelo"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// PedidoRegistro es el cuerpo de POST /registro. Origen y Llego los manda el
// cliente: los guardó al abrir el enlace de la publicación (?ref=tiktok).
type PedidoRegistro struct {
	Usuario        string     `json:"usuario"`
	Clave          string     `json:"clave"`
	Correo         string     `json:"correo"`
	Nombre         string     `json:"nombre"`
	Rol            string     `json:"rol"`
	AceptaContacto bool       `json:"acepta_contacto"`
	Origen         string     `json:"origen"`
	Llego          *time.Time `json:"llego"`
}

// RespuestaRegistro deja a la persona con la sesión iniciada.
type RespuestaRegistro struct {
	ID      uint   `json:"id"`
	Usuario string `json:"usuario"`
	Rol     string `json:"rol"`
	Origen  string `json:"origen"`
	Token   string `json:"token"`
}

// SinOrigen es el origen de quien entró sin ?ref= (escribió la dirección o
// llegó por otro lado). OtroOrigen, el de un ?ref= que no es un código.
const (
	SinOrigen  = "directo"
	OtroOrigen = "otro"
)

var (
	patronUsuario = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,29}$`)
	patronOrigen  = regexp.MustCompile(`^[a-z0-9_-]{1,30}$`)
)

// errRegistro es un rechazo con su código HTTP y un mensaje para la persona.
type errRegistro struct {
	codigo  int
	mensaje string
}

func (e *errRegistro) Error() string { return e.mensaje }

func rechazo(codigo int, mensaje string) error { return &errRegistro{codigo, mensaje} }

// validar normaliza el pedido y dice qué falta o qué está mal. No toca la
// base: un cuerpo {} se rechaza con 400 antes de consultar nada.
func (p *PedidoRegistro) validar(ahora time.Time) error {
	p.Usuario = strings.ToLower(strings.TrimSpace(p.Usuario))
	p.Correo = strings.ToLower(strings.TrimSpace(p.Correo))
	p.Nombre = strings.TrimSpace(p.Nombre)
	p.Rol = strings.TrimSpace(p.Rol)
	var faltan []string
	if p.Usuario == "" {
		faltan = append(faltan, "usuario")
	}
	if p.Clave == "" {
		faltan = append(faltan, "clave")
	}
	if p.Correo == "" {
		faltan = append(faltan, "correo")
	}
	if len(faltan) > 0 {
		return rechazo(http.StatusBadRequest, "faltan datos: "+strings.Join(faltan, ", "))
	}
	if !patronUsuario.MatchString(p.Usuario) {
		return rechazo(http.StatusBadRequest, "el usuario lleva de 3 a 30 letras minúsculas, números, punto, guion o guion bajo, y empieza con letra o número")
	}
	// bcrypt solo mira los primeros 72 bytes: más largo no protege más.
	if utf8.RuneCountInString(p.Clave) < 8 || len(p.Clave) > 72 {
		return rechazo(http.StatusBadRequest, "la contraseña lleva de 8 a 72 caracteres")
	}
	if strings.EqualFold(p.Clave, p.Usuario) {
		return rechazo(http.StatusBadRequest, "la contraseña no puede ser igual al usuario")
	}
	if a, err := mail.ParseAddress(p.Correo); err != nil || a.Address != p.Correo || len(p.Correo) > 120 {
		return rechazo(http.StatusBadRequest, "el correo no es válido")
	}
	if p.Nombre == "" {
		p.Nombre = p.Usuario
	}
	if utf8.RuneCountInString(p.Nombre) > 60 {
		return rechazo(http.StatusBadRequest, "el nombre lleva hasta 60 caracteres")
	}
	switch p.Rol {
	case "":
		p.Rol = RolJugador
	case RolJugador, RolOrganizador:
	default:
		return rechazo(http.StatusUnprocessableEntity, "el rol debe ser "+RolJugador+" u "+RolOrganizador)
	}
	// Un ?ref= raro no impide registrarse: se anota como "otro".
	p.Origen = strings.ToLower(strings.TrimSpace(p.Origen))
	switch {
	case p.Origen == "":
		p.Origen = SinOrigen
	case !patronOrigen.MatchString(p.Origen):
		p.Origen = OtroOrigen
	}
	// La llegada no puede ser futura ni de hace más de 90 días; si no vino o
	// no tiene sentido, cuenta desde ahora (llegó y se registró a la vez).
	if p.Llego == nil || p.Llego.After(ahora) || p.Llego.Before(ahora.AddDate(0, 0, -90)) {
		p.Llego = &ahora
	}
	return nil
}

// Registrar: POST /registro. 400 si el JSON está roto o falta un dato ·
// 422 con un rol que no existe · 409 si el usuario o el correo ya tienen
// cuenta · 201 con el token, como si hubiera iniciado sesión.
func (m *Manejador) Registrar(w http.ResponseWriter, r *http.Request) {
	var p PedidoRegistro
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		responder(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}
	ahora := time.Now()
	if err := p.validar(ahora); err != nil {
		var e *errRegistro
		errors.As(err, &e)
		responder(w, e.codigo, e.mensaje)
		return
	}
	resumen, err := bcrypt.GenerateFromPassword([]byte(p.Clave), bcrypt.DefaultCost)
	if err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo registrar")
		return
	}
	cuenta := Usuario{Nombre: p.Usuario, Rol: p.Rol, ClaveHash: string(resumen)}
	err = m.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&cuenta).Error; err != nil {
			if duplicado(err) {
				return rechazo(http.StatusConflict, "ese usuario ya existe: elige otro")
			}
			return err
		}
		// El perfil del negocio comparte el ID de la cuenta: el sub del JWT
		// identifica a los dos (como en la semilla).
		origen := p.Origen
		perfil := modelo.Usuario{ID: cuenta.ID, Nombre: p.Nombre, Correo: p.Correo, Rol: p.Rol, Origen: &origen, AceptaContacto: p.AceptaContacto}
		if err := tx.Create(&perfil).Error; err != nil {
			if duplicadoEn(err, "idx_usuarios_correo") {
				return rechazo(http.StatusConflict, "ese correo ya tiene una cuenta: inicia sesión")
			}
			return err
		}
		return tx.Create(&modelo.Embudo{UsuarioID: cuenta.ID, Origen: p.Origen, Llego: *p.Llego, Registrado: ahora}).Error
	})
	if err != nil {
		var e *errRegistro
		if errors.As(err, &e) {
			responder(w, e.codigo, e.mensaje)
			return
		}
		responder(w, http.StatusInternalServerError, "no se pudo registrar")
		return
	}
	token, err := m.Tokens.Emitir(cuenta)
	if err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo emitir el token")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(RespuestaRegistro{ID: cuenta.ID, Usuario: cuenta.Nombre, Rol: cuenta.Rol, Origen: p.Origen, Token: token})
}

// duplicado dice si PostgreSQL rechazó la fila por un índice único (23505).
func duplicado(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// duplicadoEn es duplicado, pero en un índice con nombre.
func duplicadoEn(err error, indice string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == indice
}
