package cobros

import (
	"context"
	"strings"
	"time"
)

// Las dos tarjetas de prueba, iguales para todas las parejas del curso.
const (
	TarjetaAprobada  = "4242424242424242"
	TarjetaRechazada = "4000000000000002"
)

// PasarelaDePrueba no se conecta a ningún banco ni cobra dinero real. Tarda
// un poco, como una real, y decide con las dos tarjetas fijas.
type PasarelaDePrueba struct {
	Demora time.Duration
}

func (p PasarelaDePrueba) Cobrar(ctx context.Context, _ string, tarjeta string, _ int) (bool, string, error) {
	select {
	case <-time.After(p.Demora):
	case <-ctx.Done():
		return false, "", ctx.Err()
	}
	switch strings.NewReplacer(" ", "", "-", "").Replace(tarjeta) {
	case TarjetaAprobada:
		return true, "", nil
	case TarjetaRechazada:
		return false, "la tarjeta fue rechazada", nil
	default:
		return false, "esa no es una tarjeta de prueba", nil
	}
}
