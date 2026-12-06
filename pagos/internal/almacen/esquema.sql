-- Las tablas de pagos, en su propia base (pagos): la API nunca las lee.
-- Se llaman cobros y cupones para no repetir ningún nombre de la API (la API
-- tiene pagos, de las transferencias, y solicitudes_pago).

CREATE TABLE IF NOT EXISTS cobros (
    clave          text PRIMARY KEY, -- la clave de idempotencia
    inscripcion_id bigint NOT NULL,
    jugador_id     bigint NOT NULL,
    monto          int NOT NULL CHECK (monto > 0),          -- centavos
    cupon          text NOT NULL DEFAULT '',
    monto_cobrado  int NOT NULL CHECK (monto_cobrado >= 0), -- centavos, con el cupón
    tarjeta_final  text NOT NULL,                           -- solo los 4 últimos dígitos
    estado         text NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo         text NOT NULL DEFAULT '',
    creado_en      timestamptz NOT NULL DEFAULT now(),
    terminado_en   timestamptz
);

CREATE INDEX IF NOT EXISTS cobros_cupon_jugador ON cobros (cupon, jugador_id) WHERE estado = 'aprobado';

CREATE TABLE IF NOT EXISTS cupones (
    codigo    text PRIMARY KEY,
    descuento int NOT NULL CHECK (descuento BETWEEN 1 AND 100), -- porcentaje
    activo    boolean NOT NULL DEFAULT true
);

-- El cupón del embudo de la red social (apartado 3.4 del enunciado).
INSERT INTO cupones (codigo, descuento) VALUES ('BIENVENIDA10', 10)
ON CONFLICT (codigo) DO NOTHING;
