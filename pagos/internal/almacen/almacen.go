// Package almacen guarda los cobros de pagos en PostgreSQL (su propia base)
// y publica cobro_resuelto en la cola (la base de la API).
package almacen

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"

	"pagos/internal/cobros"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Esquema va dentro del binario: la imagen no lleva archivos sueltos.
//
//go:embed esquema.sql
var Esquema string

// Cobros cumple cobros.Almacen sobre la base de pagos.
type Cobros struct{ DB *pgxpool.Pool }

var _ cobros.Almacen = (*Cobros)(nil)

// Registrar: la PRIMARY KEY decide, en un solo paso. Si la clave ya estaba,
// ON CONFLICT no inserta nada y RETURNING no devuelve filas: el mensaje es
// repetido, y se lee el cobro que había. No es «busco y, si no está,
// inserto»: entre el busco y el inserto otra copia de pagos podría hacer lo
// mismo, y cobrarían las dos.
func (a *Cobros) Registrar(ctx context.Context, c cobros.Cobro) (cobros.Cobro, bool, error) {
	var clave string
	err := a.DB.QueryRow(ctx, `INSERT INTO cobros (clave, inscripcion_id, jugador_id, monto, cupon, monto_cobrado, tarjeta_final, estado)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (clave) DO NOTHING RETURNING clave`,
		c.Clave, c.InscripcionID, c.JugadorID, c.Monto, c.Cupon, c.MontoCobrado, c.TarjetaFinal, c.Estado).Scan(&clave)
	if err == nil {
		return c, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return c, false, err
	}
	var hay cobros.Cobro
	err = a.DB.QueryRow(ctx, `SELECT clave, inscripcion_id, jugador_id, monto, cupon, monto_cobrado, tarjeta_final, estado, motivo,
			estado = 'procesando' AND creado_en > now() - interval '1 minute' AS reciente
		FROM cobros WHERE clave = $1`, c.Clave).Scan(&hay.Clave, &hay.InscripcionID, &hay.JugadorID, &hay.Monto, &hay.Cupon,
		&hay.MontoCobrado, &hay.TarjetaFinal, &hay.Estado, &hay.Motivo, &hay.Reciente)
	return hay, false, err
}

func (a *Cobros) Terminar(ctx context.Context, clave, estado, motivo string) error {
	_, err := a.DB.Exec(ctx, "UPDATE cobros SET estado = $2, motivo = $3, terminado_en = now() WHERE clave = $1", clave, estado, motivo)
	return err
}

func (a *Cobros) Cupon(ctx context.Context, codigo string) (int, error) {
	var descuento int
	err := a.DB.QueryRow(ctx, "SELECT descuento FROM cupones WHERE codigo = $1 AND activo", codigo).Scan(&descuento)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return descuento, err
}

func (a *Cobros) CuponUsado(ctx context.Context, codigo string, jugador uint, clave string) (bool, error) {
	var usado bool
	err := a.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cobros
		WHERE cupon = $1 AND jugador_id = $2 AND estado = 'aprobado' AND clave <> $3)`, codigo, jugador, clave).Scan(&usado)
	return usado, err
}

// Salida publica cobro_resuelto en la cola de la API, con el usuario
// pagos_cola (que solo ve cola_mensajes).
type Salida struct{ Cola *pgxpool.Pool }

var _ cobros.Publicador = (*Salida)(nil)

// TemaCobroResuelto es el mismo texto que usa la API.
const TemaCobroResuelto = "cobro_resuelto"

func (s *Salida) Publicar(ctx context.Context, r cobros.Resultado) error {
	cuerpo, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = s.Cola.Exec(ctx, "INSERT INTO cola_mensajes (tema, cuerpo) VALUES ($1, $2::jsonb)", TemaCobroResuelto, string(cuerpo))
	return err
}
