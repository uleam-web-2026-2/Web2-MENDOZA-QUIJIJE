package datos

import (
	"errors"
	"eventosports/internal/modelo"
	"eventosports/internal/sesion"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Cambio del cliente · una comunidad de ejemplo para la demostración local
// (go run . -pagos-demo): jugadores INVENTADOS que se registraron como lo
// haría cualquiera (cuenta, perfil y fila del embudo con su origen) y se
// inscribieron a eventos del catálogo con todos los medios y estados de
// pago. Correos @eventosports.example, que no existen. Todos entran con la
// contraseña demo-2026. Repetirlo no duplica nada. Nunca se corre en Neon.

const claveComunidad = "demo-2026"

type jugadorDemo struct {
	Usuario  string
	Nombre   string
	Origen   string // whatsapp | instagram | directo
	HaceDias int    // cuándo se registró
}

var comunidadDemo = []jugadorDemo{
	{"carla", "Carla Zambrano", "whatsapp", 18},
	{"diego", "Diego Mero", "instagram", 17},
	{"maria", "María Delgado", "whatsapp", 15},
	{"jose", "José Cedeño", "directo", 14},
	{"andrea", "Andrea Macías", "instagram", 12},
	{"kevin", "Kevin Pincay", "whatsapp", 11},
	{"valeria", "Valeria Vera", "instagram", 10},
	{"bryan", "Bryan Loor", "whatsapp", 9},
	{"lucia", "Lucía Intriago", "directo", 8},
	{"mateo", "Mateo Moreira", "instagram", 7},
	{"gabriela", "Gabriela Chávez", "whatsapp", 6},
	{"jonathan", "Jonathan Alcívar", "instagram", 5},
	{"paola", "Paola Mendoza", "whatsapp", 4},
	{"steven", "Steven Quiroz", "directo", 3},
	{"nicole", "Nicole Bravo", "instagram", 2},
}

// Cada inscripción: quién, a qué evento y cómo quedó su pago.
type inscripcionDemo struct {
	Usuario  string
	EventoID uint
	Tipo     string
}

var inscripcionesComunidad = []inscripcionDemo{
	{"carla", 101, "tarjeta_aprobada"}, {"carla", 110, "deuna_confirmado"},
	{"diego", 106, "tarjeta_cupon"}, {"diego", 113, "efectivo_por_confirmar"},
	{"maria", 103, "transferencia_verificada"}, {"maria", 117, "deuna_por_confirmar"},
	{"jose", 114, "efectivo_confirmado"}, {"jose", 102, "tarjeta_rechazada"},
	{"andrea", 105, "deuna_confirmado"}, {"andrea", 111, "gratis"},
	{"kevin", 106, "transferencia_por_verificar"}, {"kevin", 116, "reservada"},
	{"valeria", 115, "tarjeta_aprobada"}, {"valeria", 118, "deuna_vencido"},
	{"bryan", 113, "efectivo_confirmado"}, {"bryan", 107, "gratis"},
	{"lucia", 109, "deuna_por_confirmar"}, {"lucia", 104, "cancelada"},
	{"mateo", 108, "tarjeta_aprobada"}, {"mateo", 114, "transferencia_verificada"},
	{"gabriela", 118, "efectivo_por_confirmar"}, {"gabriela", 112, "gratis"},
	{"jonathan", 116, "tarjeta_rechazada"}, {"jonathan", 101, "efectivo_vencido"},
	{"paola", 110, "transferencia_por_verificar"}, {"paola", 103, "tarjeta_aprobada"},
	{"steven", 102, "deuna_confirmado"}, {"steven", 117, "reservada"},
	{"nicole", 111, "gratis"}, {"nicole", 105, "efectivo_confirmado"},
}

var bancosDemo = []string{"Banco Pichincha", "Banco del Pacífico", "Banco Guayaquil", "Produbanco"}

// SembrarComunidadDemo necesita los eventos del catálogo.
func SembrarComunidadDemo(db *gorm.DB) error {
	ahora := time.Now()
	resumen, err := bcrypt.GenerateFromPassword([]byte(claveComunidad), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		ids := map[string]uint{}
		registro := map[string]time.Time{}
		for _, j := range comunidadDemo {
			registrado := ahora.AddDate(0, 0, -j.HaceDias)
			registro[j.Usuario] = registrado
			var cuenta sesion.Usuario
			if err := tx.Where("nombre = ?", j.Usuario).Limit(1).Find(&cuenta).Error; err != nil {
				return err
			}
			if cuenta.ID != 0 {
				ids[j.Usuario] = cuenta.ID
				continue
			}
			cuenta = sesion.Usuario{Nombre: j.Usuario, Rol: sesion.RolJugador, ClaveHash: string(resumen)}
			if err := tx.Create(&cuenta).Error; err != nil {
				return err
			}
			ids[j.Usuario] = cuenta.ID
			origen := j.Origen
			perfil := modelo.Usuario{ID: cuenta.ID, Nombre: j.Nombre, Correo: j.Usuario + "@eventosports.example", Rol: sesion.RolJugador, Origen: &origen, AceptaContacto: j.HaceDias%2 == 0}
			if err := tx.Create(&perfil).Error; err != nil {
				return err
			}
			if err := tx.Create(&modelo.Embudo{UsuarioID: cuenta.ID, Origen: j.Origen, Llego: registrado.Add(-4 * time.Minute), Registrado: registrado}).Error; err != nil {
				return err
			}
		}

		for n, d := range inscripcionesComunidad {
			jugador := ids[d.Usuario]
			var evento modelo.Evento
			if err := tx.First(&evento, d.EventoID).Error; err != nil {
				return errors.New("faltan los eventos del catálogo")
			}
			// Una por jugador y evento, en cualquier estado: repetirlo no duplica.
			var ya int64
			if err := tx.Model(&modelo.Inscripcion{}).Where("evento_id = ? AND jugador_id = ?", d.EventoID, jugador).Count(&ya).Error; err != nil {
				return err
			}
			if ya > 0 {
				continue
			}
			inscrito := registro[d.Usuario].Add(time.Duration(n%5+1) * time.Hour)
			if err := crearInscripcionDemo(tx, d, jugador, evento, inscrito, ahora, n); err != nil {
				return err
			}
		}
		return nil
	})
}

func crearInscripcionDemo(tx *gorm.DB, d inscripcionDemo, jugador uint, evento modelo.Evento, inscrito, ahora time.Time, n int) error {
	estado := map[string]string{
		"tarjeta_aprobada": "confirmada", "tarjeta_cupon": "confirmada", "tarjeta_rechazada": "reservada",
		"transferencia_verificada": "confirmada", "transferencia_por_verificar": "pago_por_verificar",
		"deuna_confirmado": "confirmada", "deuna_por_confirmar": "reservada", "deuna_vencido": "reservada",
		"efectivo_confirmado": "confirmada", "efectivo_por_confirmar": "reservada", "efectivo_vencido": "reservada",
		"gratis": "confirmada", "reservada": "reservada", "cancelada": "cancelada",
	}[d.Tipo]
	if estado == "" {
		return errors.New("tipo de inscripción de ejemplo desconocido: " + d.Tipo)
	}
	i := modelo.Inscripcion{EventoID: d.EventoID, JugadorID: jugador, Estado: estado, Creado: inscrito}
	if err := tx.Create(&i).Error; err != nil {
		return err
	}
	centavos := int(evento.Precio*100 + 0.5)
	pagado := inscrito.Add(20 * time.Minute)

	switch d.Tipo {
	case "tarjeta_aprobada", "tarjeta_cupon", "tarjeta_rechazada":
		s := modelo.SolicitudPago{InscripcionID: i.ID, Clave: fmt.Sprintf("demo-%d", i.ID), Monto: centavos, TarjetaFinal: "4242", Estado: "aprobado", MontoCobrado: centavos, Creado: pagado, Resuelto: &pagado}
		if d.Tipo == "tarjeta_cupon" {
			s.Cupon, s.MontoCobrado = "BIENVENIDA10", centavos*9/10
		}
		if d.Tipo == "tarjeta_rechazada" {
			s.TarjetaFinal, s.Estado, s.MontoCobrado, s.Motivo = "0002", "rechazado", 0, "tarjeta rechazada por el banco"
		}
		return tx.Create(&s).Error
	case "transferencia_verificada", "transferencia_por_verificar":
		p := modelo.Pago{InscripcionID: i.ID, Monto: evento.Precio, Banco: bancosDemo[n%len(bancosDemo)], Referencia: fmt.Sprintf("%09d", 104520+n*731), Verificado: d.Tipo == "transferencia_verificada", Creado: pagado}
		return tx.Create(&p).Error
	case "deuna_confirmado", "deuna_por_confirmar", "deuna_vencido", "efectivo_confirmado", "efectivo_por_confirmar", "efectivo_vencido":
		medio, estadoPago := "deuna", "confirmado"
		if d.Tipo[:8] == "efectivo" {
			medio = "efectivo"
		}
		plazo := plazosDemo[medio]
		creado := pagado
		var resuelto *time.Time
		switch {
		case d.Tipo == medio+"_por_confirmar":
			estadoPago, creado = "por_confirmar", ahora
		case d.Tipo == medio+"_vencido":
			estadoPago = "vencido"
			r := creado.Add(plazo)
			resuelto = &r
		default:
			r := creado.Add(time.Hour)
			resuelto = &r
		}
		comprobante := ""
		if medio == "deuna" && estadoPago == "confirmado" {
			comprobante = fmt.Sprintf("DU-%06d", 450100+n*37)
		}
		l := modelo.PagoLocal{InscripcionID: i.ID, Medio: medio, Referencia: fmt.Sprintf("ES-DEMO%04d", i.ID), Monto: centavos, Comprobante: comprobante, Estado: estadoPago, Creado: creado, Vence: creado.Add(plazo), Resuelto: resuelto}
		return tx.Create(&l).Error
	}
	return nil
}

// SembrarDemostracion: los pagos de ana y eva, la comunidad de ejemplo y,
// al final, el plazo renovado de todo pago de ejemplo que siga por
// confirmar (el de efectivo vence en 2 h: así no amanece vencido).
func SembrarDemostracion(db *gorm.DB) error {
	if err := SembrarPagosDemo(db); err != nil {
		return err
	}
	if err := SembrarComunidadDemo(db); err != nil {
		return err
	}
	ahora := time.Now()
	for _, medio := range []string{"deuna", "efectivo"} {
		if err := db.Exec("UPDATE pagos_locales SET creado = ?, vence = ? WHERE estado = 'por_confirmar' AND medio = ? AND referencia LIKE 'ES-DEMO%'",
			ahora, ahora.Add(plazosDemo[medio]), medio).Error; err != nil {
			return err
		}
	}
	return nil
}
