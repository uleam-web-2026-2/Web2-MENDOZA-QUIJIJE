package datos

import (
	"errors"
	"eventosports/internal/modelo"
	"eventosports/internal/sesion"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Cambio del cliente · pagos de ejemplo para la demostración local (go run .
// -pagos-demo). Uno de cada estado por medio: por confirmar, confirmado y
// vencido (el organizador no lo confirmó a tiempo: es el «rechazado» de
// DeUna y efectivo). Usa IDs fijos desde 1001, lejos de los que crea la API.
// Repetirlo no duplica nada; solo renueva los que siguen por confirmar para
// que el de efectivo (2 h) no amanezca vencido. Nunca se corre en Neon.

type pagoDemo struct {
	ID          uint
	Jugador     string
	EventoID    uint
	Medio       string
	Estado      string // por_confirmar | confirmado | vencido
	Comprobante string
}

var pagosDemo = []pagoDemo{
	{1001, "ana", 101, "deuna", "por_confirmar", ""},
	{1002, "eva", 102, "deuna", "confirmado", "DU-450021"},
	{1003, "ana", 104, "deuna", "vencido", ""},
	{1004, "eva", 105, "efectivo", "por_confirmar", ""},
	{1005, "ana", 106, "efectivo", "confirmado", ""},
	{1006, "eva", 108, "efectivo", "vencido", ""},
}

var plazosDemo = map[string]time.Duration{"deuna": 24 * time.Hour, "efectivo": 2 * time.Hour}

// SembrarPagosDemo necesita a ana, eva y los eventos del catálogo.
func SembrarPagosDemo(db *gorm.DB) error {
	ahora := time.Now()
	return db.Transaction(func(tx *gorm.DB) error {
		for _, d := range pagosDemo {
			var jugador sesion.Usuario
			if err := tx.Where("nombre = ?", d.Jugador).First(&jugador).Error; err != nil {
				return errors.New("falta la jugadora " + d.Jugador + ": corra antes la migración con DEMO_SEED=true")
			}
			var evento modelo.Evento
			if err := tx.First(&evento, d.EventoID).Error; err != nil {
				return err
			}
			plazo := plazosDemo[d.Medio]

			var pago modelo.PagoLocal
			err := tx.First(&pago, d.ID).Error
			if err == nil {
				// Ya estaba: si sigue por confirmar, vuelve a empezar su plazo.
				if pago.Estado == "por_confirmar" {
					pago.Creado, pago.Vence = ahora, ahora.Add(plazo)
					if err := tx.Save(&pago).Error; err != nil {
						return err
					}
				}
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			// Si la jugadora ya se inscribió a ese evento desde la app, se respeta.
			var activas int64
			if err := tx.Model(&modelo.Inscripcion{}).Where("evento_id = ? AND jugador_id = ? AND estado <> 'cancelada'", d.EventoID, jugador.ID).Count(&activas).Error; err != nil {
				return err
			}
			if activas > 0 {
				continue
			}

			creado := ahora
			if d.Estado == "vencido" {
				creado = ahora.Add(-plazo - time.Hour)
			}
			estadoInscripcion := "reservada"
			var resuelto *time.Time
			switch d.Estado {
			case "confirmado":
				estadoInscripcion = "confirmada"
				resuelto = &ahora
			case "vencido":
				r := creado.Add(plazo)
				resuelto = &r
			}
			inscripcion := modelo.Inscripcion{ID: d.ID, EventoID: d.EventoID, JugadorID: jugador.ID, Estado: estadoInscripcion, Creado: creado}
			if err := tx.Create(&inscripcion).Error; err != nil {
				return err
			}
			pago = modelo.PagoLocal{
				ID:            d.ID,
				InscripcionID: d.ID,
				Medio:         d.Medio,
				Referencia:    fmt.Sprintf("ES-DEMO%04d", d.ID),
				Monto:         int(evento.Precio*100 + 0.5),
				Comprobante:   d.Comprobante,
				Estado:        d.Estado,
				Creado:        creado,
				Vence:         creado.Add(plazo),
				Resuelto:      resuelto,
			}
			if err := tx.Create(&pago).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
