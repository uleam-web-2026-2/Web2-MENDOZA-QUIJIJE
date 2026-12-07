// Package cobros es el negocio de pagos: no sabe de la cola, de PostgreSQL
// ni de HTTP. Los recibe como interfaces (Almacen, Pasarela, Publicador),
// el mismo reparto de la API.
package cobros

import (
	"context"
	"errors"
	"strings"
)

// Pedido es el mensaje cobro_pedido (API → pagos), con los campos de la
// parte 4 de la hoja. El monto va en centavos.
type Pedido struct {
	Clave         string `json:"clave"`
	InscripcionID uint   `json:"inscripcion_id"`
	JugadorID     uint   `json:"jugador_id"`
	Monto         int    `json:"monto"`
	Cupon         string `json:"cupon"`
	Tarjeta       string `json:"tarjeta"`
}

// Resultado es el mensaje cobro_resuelto (pagos → API).
type Resultado struct {
	Clave         string `json:"clave"`
	InscripcionID uint   `json:"inscripcion_id"`
	Estado        string `json:"estado"` // aprobado | rechazado
	Monto         int    `json:"monto"`
	Cupon         string `json:"cupon"`
	MontoCobrado  int    `json:"monto_cobrado"`
	Motivo        string `json:"motivo"`
}

// Estados de un cobro: los mismos de una pasarela real.
const (
	Procesando = "procesando"
	Aprobado   = "aprobado"
	Rechazado  = "rechazado"
)

// Cobro es una fila de la tabla cobros. Clave es su PRIMARY KEY: la clave de
// idempotencia. Reciente dice si lleva menos de un minuto en procesando.
type Cobro struct {
	Clave         string
	InscripcionID uint
	JugadorID     uint
	Monto         int
	Cupon         string
	MontoCobrado  int
	TarjetaFinal  string
	Estado        string
	Motivo        string
	Reciente      bool
}

// Almacen guarda los cobros y lee los cupones.
type Almacen interface {
	// Registrar inserta el cobro si su clave no existe. Si ya existía, no
	// inserta nada y devuelve el que había, con nuevo en false. Lo decide la
	// PRIMARY KEY en un solo paso, no un «busco y, si no está, inserto».
	Registrar(ctx context.Context, c Cobro) (Cobro, bool, error)
	Terminar(ctx context.Context, clave, estado, motivo string) error
	// Cupon devuelve el descuento (porcentaje) de un cupón activo; 0 si no
	// existe o no está activo.
	Cupon(ctx context.Context, codigo string) (int, error)
	// CuponUsado dice si el jugador ya pagó con ese cupón con otra clave.
	CuponUsado(ctx context.Context, codigo string, jugador uint, clave string) (bool, error)
}

// Pasarela cobra. La de prueba decide con las dos tarjetas fijas del curso;
// recibe la clave, como una pasarela real, que tampoco cobra dos veces la
// misma clave.
type Pasarela interface {
	Cobrar(ctx context.Context, clave, tarjeta string, monto int) (aprobado bool, motivo string, err error)
}

// Publicador deja cobro_resuelto en la cola.
type Publicador interface {
	Publicar(ctx context.Context, r Resultado) error
}

// ErrEnCurso: otra copia de pagos está cobrando esta clave ahora mismo. El
// mensaje vuelve a la cola y se atiende después, ya con su resultado.
var ErrEnCurso = errors.New("ese cobro se está procesando")

// ErrPedidoInvalido: el mensaje no se puede atender nunca (le falta la clave
// o el monto). Se descarta.
var ErrPedidoInvalido = errors.New("cobro_pedido sin clave, sin inscripción o sin monto")

type Servicio struct {
	almacen  Almacen
	pasarela Pasarela
	salida   Publicador
}

func Nuevo(a Almacen, p Pasarela, s Publicador) *Servicio {
	return &Servicio{almacen: a, pasarela: p, salida: s}
}

// conDescuento aplica el porcentaje, redondeando al centavo.
func conDescuento(monto, porcentaje int) int {
	return (monto*(100-porcentaje) + 50) / 100
}

// Procesar atiende un cobro_pedido. Es la respuesta a «si el mismo mensaje
// llega dos veces, ¿qué pasa?»:
//  1. Registra el cobro en procesando ANTES de cobrar. Si la clave ya
//     estaba, Registrar no inserta nada y devuelve el que había.
//  2. Si ya terminó (aprobado o rechazado), no cobra otra vez: vuelve a
//     publicar la misma respuesta, por si la primera se perdió.
//  3. Si está en procesando desde hace menos de un minuto, otra copia lo
//     está cobrando: el mensaje vuelve a la cola. Si lleva más, el programa
//     se cayó a medias: lo termina, con la misma clave.
func (s *Servicio) Procesar(ctx context.Context, p Pedido) error {
	if p.Clave == "" || p.InscripcionID == 0 || p.Monto <= 0 {
		return ErrPedidoInvalido
	}
	cupon := strings.ToUpper(strings.TrimSpace(p.Cupon))
	c := Cobro{Clave: p.Clave, InscripcionID: p.InscripcionID, JugadorID: p.JugadorID, Monto: p.Monto, Cupon: cupon,
		MontoCobrado: p.Monto, TarjetaFinal: ultimos4(p.Tarjeta), Estado: Procesando}
	motivoCupon := ""
	if cupon != "" {
		descuento, err := s.almacen.Cupon(ctx, cupon)
		if err != nil {
			return err
		}
		usado, err := s.almacen.CuponUsado(ctx, cupon, p.JugadorID, p.Clave)
		if err != nil {
			return err
		}
		switch {
		case descuento == 0:
			motivoCupon = "el cupón " + cupon + " no existe o ya no está activo"
		case usado:
			motivoCupon = "ya usaste el cupón " + cupon + " en otro pago"
		default:
			c.MontoCobrado = conDescuento(p.Monto, descuento)
		}
	}
	c, nuevo, err := s.almacen.Registrar(ctx, c)
	if err != nil {
		return err
	}
	if !nuevo && c.Estado != Procesando {
		// Ya se cobró (o se rechazó) con esta clave: no se cobra otra vez.
		return s.salida.Publicar(ctx, resultadoDe(c))
	}
	if !nuevo && c.Reciente {
		return ErrEnCurso
	}
	estado, motivo := Rechazado, motivoCupon
	if motivoCupon == "" { // un cupón malo se rechaza sin pasar por la pasarela
		aprobado, m, err := s.pasarela.Cobrar(ctx, c.Clave, p.Tarjeta, c.MontoCobrado)
		if err != nil {
			return err // la pasarela no contestó: el mensaje se reintenta
		}
		if aprobado {
			estado = Aprobado
		}
		motivo = m
	}
	if err := s.almacen.Terminar(ctx, c.Clave, estado, motivo); err != nil {
		return err
	}
	c.Estado, c.Motivo = estado, motivo
	return s.salida.Publicar(ctx, resultadoDe(c))
}

func resultadoDe(c Cobro) Resultado {
	r := Resultado{Clave: c.Clave, InscripcionID: c.InscripcionID, Estado: c.Estado, Monto: c.Monto, Cupon: c.Cupon, Motivo: c.Motivo}
	if c.Estado == Aprobado {
		r.MontoCobrado = c.MontoCobrado
	}
	return r
}

// ultimos4: pagos guarda solo los cuatro últimos dígitos de la tarjeta.
func ultimos4(tarjeta string) string {
	var digitos []rune
	for _, r := range tarjeta {
		if r >= '0' && r <= '9' {
			digitos = append(digitos, r)
		}
	}
	if len(digitos) < 4 {
		return string(digitos)
	}
	return string(digitos[len(digitos)-4:])
}
