// Package cola es la misma tabla de pendientes de la API (cola_mensajes, en
// la base de la API), vista desde pagos con su usuario pagos_cola. Es una
// copia de servidor/internal/cola adaptada a pgx: los dos programas no
// comparten código, solo la tabla y el contrato de los mensajes.
package cola

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Atender recibe el cuerpo (JSON) de un mensaje. Si devuelve error, el
// mensaje vuelve a la cola; uno que nunca se podrá atender se descarta
// devolviendo nil.
type Atender func(ctx context.Context, cuerpo []byte) error

// Escuchar revisa el tema cada `cada` hasta que ctx se cancela.
func Escuchar(ctx context.Context, db *pgxpool.Pool, tema string, cada time.Duration, atender Atender) {
	t := time.NewTicker(cada)
	defer t.Stop()
	for {
		for {
			hubo, err := AtenderUno(ctx, db, tema, atender)
			if err != nil {
				slog.Error("cola", "tema", tema, "error", err.Error())
				break
			}
			if !hubo {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// AtenderUno toma el mensaje pendiente más viejo del tema con FOR UPDATE
// SKIP LOCKED (dos copias de pagos no toman el mismo), lo atiende y lo marca
// procesado en la misma transacción, solo si salió bien.
func AtenderUno(ctx context.Context, db *pgxpool.Pool, tema string, atender Atender) (bool, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var id int64
	var cuerpo []byte
	err = tx.QueryRow(ctx, `SELECT id, cuerpo FROM cola_mensajes
		WHERE tema = $1 AND procesado_en IS NULL
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`, tema).Scan(&id, &cuerpo)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := atender(ctx, cuerpo); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, "UPDATE cola_mensajes SET procesado_en = now() WHERE id = $1", id); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	slog.Info("cola", "tema", tema, "mensaje", id, "resultado", "atendido")
	return true, nil
}
