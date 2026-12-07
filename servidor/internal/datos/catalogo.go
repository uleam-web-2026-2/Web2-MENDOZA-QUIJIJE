package datos

import (
	"errors"
	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"eventosports/internal/sesion"
	"time"

	"gorm.io/gorm"
)

// Hito 3 · catálogo de canchas y eventos para que la página publicada no se
// vea vacía. Cada evento tiene su categoría: masculino, femenino o mixto. Corre con go run . -catalogo (ver scripts/catalogo-neon.ps1).
// Usa IDs fijos desde 101 (lejos de los que crea la API) y FirstOrCreate: repetirlo no duplica nada ni cambia lo que
// ya existe (reservas, pagos, cupos). Los eventos los organiza luis.

var sedesCatalogo = []modelo.Sede{
	{ID: 101, Nombre: "Complejo Los Esteros", Ciudad: "Manta", Referencia: "Av. 113, junto al mercado de Los Esteros"},
	{ID: 102, Nombre: "Canchas sintéticas Umiña", Ciudad: "Manta", Referencia: "Barrio Umiña, a dos cuadras de la avenida Flavio Reyes"},
	{ID: 103, Nombre: "Club de pádel Barbasquillo", Ciudad: "Manta", Referencia: "Vía Barbasquillo, frente a la gasolinera"},
	{ID: 104, Nombre: "Coliseo barrial de Tarqui", Ciudad: "Manta", Referencia: "Parroquia Tarqui, a una cuadra del malecón"},
	{ID: 105, Nombre: "Complejo deportivo Portoviejo norte", Ciudad: "Portoviejo", Referencia: "Av. Manabí, entrada norte"},
	{ID: 106, Nombre: "Piscina semiolímpica de Portoviejo", Ciudad: "Portoviejo", Referencia: "Junto a la ciudadela universitaria"},
	{ID: 107, Nombre: "Cancha de básquet del malecón", Ciudad: "Jaramijó", Referencia: "Malecón, junto al muelle de pescadores"},
	{ID: 108, Nombre: "Estadio barrial de Montecristi", Ciudad: "Montecristi", Referencia: "A tres cuadras de la terminal"},
}

// Cada evento: a cuántos días de hoy y a qué hora (hora de Ecuador).
type eventoCatalogo struct {
	ID      uint
	Titulo  string
	Deporte string
	Nivel   string
	Genero  string
	Dias    int
	Hora    int
	Minuto  int
	Cupos   int
	Precio  float64
	SedeID  uint
}

var eventosCatalogo = []eventoCatalogo{
	{101, "Fútbol 5 después del trabajo", "futbol", "casual", "masculino", 1, 19, 30, 10, 2.00, 101},
	{102, "Fútbol 7 nocturno", "futbol", "casual", "mixto", 2, 20, 0, 14, 3.00, 102},
	{103, "Natación libre al amanecer", "natacion", "casual", "mixto", 2, 6, 30, 20, 2.00, 106},
	{104, "Pádel por parejas para empezar", "padel", "casual", "mixto", 3, 17, 0, 8, 4.00, 103},
	{105, "Tenis: dobles de la mañana", "tenis", "amateur", "femenino", 4, 7, 0, 8, 3.50, 105},
	{106, "Liga relámpago de fútbol 5", "futbol", "competitivo", "masculino", 5, 18, 0, 10, 5.00, 101},
	{107, "Básquet 3x3 del malecón", "basquet", "casual", "mixto", 6, 17, 30, 12, 0, 107},
	{108, "Fútbol mixto del domingo", "futbol", "casual", "mixto", 7, 9, 0, 22, 1.50, 108},
	{109, "Natación por series", "natacion", "amateur", "mixto", 8, 18, 30, 15, 3.00, 106},
	{110, "Americano de pádel", "padel", "amateur", "mixto", 9, 16, 0, 16, 6.00, 103},
	{111, "Básquet femenino abierto", "basquet", "amateur", "femenino", 10, 17, 0, 14, 0, 104},
	{112, "Clínica de tenis para empezar", "tenis", "casual", "mixto", 11, 9, 0, 12, 0, 105},
	{113, "Torneo de básquet barrial", "basquet", "competitivo", "masculino", 13, 18, 0, 20, 4.00, 104},
	{114, "Fútbol 11 de veteranos", "futbol", "amateur", "masculino", 14, 8, 0, 22, 2.50, 108},
	{115, "Pádel nocturno", "padel", "competitivo", "femenino", 16, 20, 0, 8, 7.00, 103},
	{116, "Ranking de tenis del mes", "tenis", "competitivo", "masculino", 18, 8, 0, 16, 8.00, 105},
	{117, "Clase de natación para adultos", "natacion", "casual", "mixto", 20, 7, 0, 12, 5.00, 106},
	{118, "Fútbol 7 de fin de mes", "futbol", "amateur", "femenino", 24, 19, 0, 14, 3.00, 102},
}

// SembrarCatalogo agrega las canchas y los eventos de arriba. Necesita que
// exista luis (la siembra de ejemplo ya corrió en esa base).
func SembrarCatalogo(db *gorm.DB) error {
	ecuador := time.FixedZone("ECT", -5*60*60)
	hoy := time.Now().In(ecuador)
	return db.Transaction(func(tx *gorm.DB) error {
		var organizador sesion.Usuario
		if err := tx.Where("nombre = ?", "luis").First(&organizador).Error; err != nil {
			return errors.New("falta el organizador luis: corra antes la migración con DEMO_SEED=true")
		}
		for _, s := range sedesCatalogo {
			if err := tx.FirstOrCreate(&s, modelo.Sede{ID: s.ID}).Error; err != nil {
				return err
			}
		}
		for _, c := range eventosCatalogo {
			e := modelo.Evento{
				ID:            c.ID,
				Titulo:        c.Titulo,
				Deporte:       c.Deporte,
				Nivel:         c.Nivel,
				Genero:        c.Genero,
				Inicio:        time.Date(hoy.Year(), hoy.Month(), hoy.Day()+c.Dias, c.Hora, c.Minuto, 0, 0, ecuador),
				Cupos:         c.Cupos,
				Precio:        c.Precio,
				SedeID:        c.SedeID,
				OrganizadorID: organizador.ID,
			}
			if err := tx.FirstOrCreate(&e, modelo.Evento{ID: c.ID}).Error; err != nil {
				return err
			}
			// Si el evento ya estaba (de antes de la categoría), quedó mixto por
			// defecto: se le pone la suya. Uno que ya tiene otra no se toca.
			if c.Genero != negocio.GeneroPorDefecto {
				if err := tx.Model(&modelo.Evento{}).Where("id = ? AND genero = ?", c.ID, negocio.GeneroPorDefecto).Update("genero", c.Genero).Error; err != nil {
					return err
				}
			}
		}
		// Como en la siembra de ejemplo: el siguiente INSERT sigue después del máximo.
		for _, orden := range []string{
			"SELECT setval(pg_get_serial_sequence('sedes', 'id'), COALESCE((SELECT MAX(id) FROM sedes), 1))",
			"SELECT setval(pg_get_serial_sequence('eventos', 'id'), COALESCE((SELECT MAX(id) FROM eventos), 1))",
		} {
			if err := tx.Exec(orden).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
