// Package cola es la tabla de pendientes del hito 3 (cola_mensajes, en la
// base de la API): Escuchar la revisa cada pocos segundos y atiende los
// mensajes de un tema, uno por uno. Pagos tiene una copia de este archivo
// (pagos/internal/cola): los dos programas no comparten código, solo la
// tabla y el contrato de los mensajes.
package cola

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"
)

// Atender recibe el cuerpo (JSON) de un mensaje. Si devuelve error, el
// mensaje vuelve a la cola y se reintenta en la siguiente vuelta; un mensaje
// que nunca se va a poder atender (roto) se descarta devolviendo nil.
type Atender func(ctx context.Context, cuerpo []byte) error

// Escuchar atiende el tema hasta que ctx se cancela.
func Escuchar(ctx context.Context, db *sql.DB, tema string, cada time.Duration, atender Atender) {
	t := time.NewTicker(cada)
	defer t.Stop()
	for {
		for { // vacía lo pendiente antes de esperar la siguiente vuelta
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

// AtenderUno toma el mensaje pendiente más viejo del tema y lo atiende.
//   - FOR UPDATE bloquea la fila mientras se atiende.
//   - SKIP LOCKED hace que otra copia del programa salte esa fila: dos
//     copias no toman el mismo mensaje a la vez.
//   - procesado_en se marca en la misma transacción, solo si atender salió
//     bien. Si falla o el programa se cae a la mitad, la transacción se
//     deshace y el mensaje vuelve a estar pendiente: la entrega es «al menos
//     una vez», y por eso quien atiende tiene que ser idempotente.
func AtenderUno(ctx context.Context, db *sql.DB, tema string, atender Atender) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var id int64
	var cuerpo []byte
	err = tx.QueryRowContext(ctx, `SELECT id, cuerpo FROM cola_mensajes
		WHERE tema = $1 AND procesado_en IS NULL
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`, tema).Scan(&id, &cuerpo)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := atender(ctx, cuerpo); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE cola_mensajes SET procesado_en = now() WHERE id = $1", id); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	slog.Info("cola", "tema", tema, "mensaje", id, "resultado", "atendido")
	return true, nil
}
