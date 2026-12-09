package modelo

import "time"

// Structs del hito 1. Las relaciones crean claves foraneas al migrar PostgreSQL.

type Usuario struct {
	ID       uint    `gorm:"primaryKey" json:"id"`
	Nombre   string  `gorm:"not null" json:"nombre"`
	Correo   string  `gorm:"not null;uniqueIndex" json:"correo"`
	Rol      string  `gorm:"not null" json:"rol"` // jugador | organizador
	RUC      *string `json:"ruc,omitempty"`
	WhatsApp *string `json:"whatsapp,omitempty"`
	// Hito 3 · embudo: de dónde llegó la persona (el ?ref= del enlace) y si
	// aceptó que la contacten (casilla opcional del registro).
	Origen         *string `json:"origen,omitempty"`
	AceptaContacto bool    `gorm:"not null;default:false" json:"acepta_contacto"`
}

// Embudo es una fila por usuario registrado: el origen y las tres fechas del
// camino (llegó por el enlace, se registró, completó la operación con el
// cupón). La API la escribe; la hoja la cuenta con docs/hito3/embudo.sql.
type Embudo struct {
	UsuarioID        uint       `gorm:"primaryKey;autoIncrement:false" json:"usuario_id"`
	Origen           string     `gorm:"not null;index" json:"origen"`
	Llego            time.Time  `gorm:"not null" json:"llego"`
	Registrado       time.Time  `gorm:"not null" json:"registrado"`
	CompletoConCupon *time.Time `json:"completo_con_cupon,omitempty"`
	Usuario          Usuario    `gorm:"foreignKey:UsuarioID" json:"-"`
}

type Sede struct {
	ID         uint     `gorm:"primaryKey" json:"id"`
	Nombre     string   `gorm:"not null" json:"nombre"`
	Ciudad     string   `gorm:"not null" json:"ciudad"`
	Referencia string   `gorm:"not null" json:"referencia"`
	Latitud    *float64 `json:"latitud,omitempty"`
	Longitud   *float64 `json:"longitud,omitempty"`
}

type Evento struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Titulo        string    `gorm:"not null" json:"titulo"`
	Deporte       string    `gorm:"not null" json:"deporte"`              // futbol | padel | tenis | basquet | natacion
	Nivel         string    `gorm:"not null" json:"nivel"`                // casual | amateur | competitivo
	Genero        string    `gorm:"not null;default:mixto" json:"genero"` // masculino | femenino | mixto
	Inicio        time.Time `gorm:"not null" json:"inicio"`
	Cupos         int       `gorm:"not null" json:"cupos"`
	Precio        float64   `gorm:"type:numeric(8,2);not null;default:0" json:"precio"`
	OrganizadorID uint      `gorm:"not null" json:"organizador_id"`
	SedeID        uint      `gorm:"not null" json:"sede_id"`
	Organizador   Usuario   `gorm:"foreignKey:OrganizadorID" json:"-"`
	Sede          Sede      `gorm:"foreignKey:SedeID" json:"-"`
}

type Inscripcion struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	EventoID  uint      `gorm:"not null;index" json:"evento_id"`
	JugadorID uint      `gorm:"not null;index" json:"jugador_id"`
	Estado    string    `gorm:"not null;default:reservada" json:"estado"` // reservada | pago_por_verificar | confirmada | cancelada
	Creado    time.Time `gorm:"autoCreateTime" json:"creado"`
	Evento    Evento    `gorm:"foreignKey:EventoID" json:"-"`
	Jugador   Usuario   `gorm:"foreignKey:JugadorID" json:"-"`
}

type Pago struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	InscripcionID uint        `gorm:"not null" json:"inscripcion_id"`
	Monto         float64     `gorm:"type:numeric(8,2);not null" json:"monto"`
	Banco         string      `gorm:"not null" json:"banco"`
	Referencia    string      `gorm:"not null" json:"referencia"`
	Verificado    bool        `gorm:"not null;default:false" json:"verificado"`
	Creado        time.Time   `gorm:"autoCreateTime" json:"creado"`
	Inscripcion   Inscripcion `gorm:"foreignKey:InscripcionID" json:"-"`
}

// SolicitudPago es lo que la API recuerda de cada cobro con tarjeta que le
// pidió a pagos (hito 3). Pagos nunca lee esta tabla: recibe el pedido por
// la cola y contesta por la cola. Clave es la clave de idempotencia que viaja
// en los dos mensajes. Los montos van en centavos (250 = 2,50 USD).
type SolicitudPago struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	InscripcionID uint        `gorm:"not null;index" json:"inscripcion_id"`
	Clave         string      `gorm:"not null;uniqueIndex" json:"-"`
	Monto         int         `gorm:"not null" json:"monto"`
	Cupon         string      `gorm:"not null;default:''" json:"cupon"`
	MontoCobrado  int         `gorm:"not null;default:0" json:"monto_cobrado"`
	TarjetaFinal  string      `gorm:"not null" json:"tarjeta_final"`            // solo los 4 últimos dígitos
	Estado        string      `gorm:"not null;default:pendiente" json:"estado"` // pendiente | aprobado | rechazado
	Motivo        string      `gorm:"not null;default:''" json:"motivo"`
	Creado        time.Time   `gorm:"autoCreateTime" json:"creado"`
	Resuelto      *time.Time  `json:"resuelto,omitempty"`
	Inscripcion   Inscripcion `gorm:"foreignKey:InscripcionID" json:"-"`
}

func (SolicitudPago) TableName() string { return "solicitudes_pago" }

// PagoLocal es un pago que confirma el organizador a mano (cambio del
// cliente): con DeUna, con el número de comprobante, o en efectivo en el
// local, sin comprobante. Vive en la API
// principal, no en pagos. Mientras está por_confirmar la inscripción sigue
// reservada; si nadie lo confirma antes de Vence, el pago se vence. Si la
// inscripción se cancela antes, el pago se anula. Monto en centavos.
type PagoLocal struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	InscripcionID uint        `gorm:"not null;index" json:"inscripcion_id"`
	Medio         string      `gorm:"not null" json:"medio"`                // deuna | efectivo
	Referencia    string      `gorm:"not null;uniqueIndex" json:"referencia"` // única, la ve el jugador
	Monto         int         `gorm:"not null" json:"monto"`
	Comprobante   string      `gorm:"not null;default:''" json:"comprobante"`
	Estado        string      `gorm:"not null;default:por_confirmar" json:"estado"` // por_confirmar | confirmado | vencido | anulado
	Creado        time.Time   `gorm:"not null" json:"creado"`
	Vence         time.Time   `gorm:"not null" json:"vence"`
	Resuelto      *time.Time  `json:"resuelto,omitempty"`
	Inscripcion   Inscripcion `gorm:"foreignKey:InscripcionID" json:"-"`
}

func (PagoLocal) TableName() string { return "pagos_locales" }

func (Usuario) TableName() string     { return "usuarios" }
func (Sede) TableName() string        { return "sedes" }
func (Evento) TableName() string      { return "eventos" }
func (Inscripcion) TableName() string { return "inscripciones" }
func (Pago) TableName() string        { return "pagos" }
func (Embudo) TableName() string      { return "embudo" }
