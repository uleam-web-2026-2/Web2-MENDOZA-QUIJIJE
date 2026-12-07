-- EventoSports · Hito 3 · esquema de las dos bases
--
-- Hay dos bases en el mismo servidor de PostgreSQL 16 (Neon en producción):
--   1. La base de la API (eventosports en local, la de Neon en producción).
--   2. La base de pagos (pagos), solo del microservicio de pagos.
-- La API nunca lee una tabla de pagos y pagos nunca lee una tabla de la API.
-- Lo único que comparten es la cola (cola_mensajes, en la base de la API), y
-- pagos entra a ella con su propio usuario (pagos_cola), que no ve nada más.
--
-- Este archivo es la foto de lo que crea el código. Se sacó con
-- pg_dump --schema-only de la base local el 6-dic-2026 y se ordenó a mano:
--   - API:   go run . -migrar  (GORM en servidor/internal/datos y los permisos de permisos.go)
--   - pagos: go run . -migrar  (pagos/internal/almacen/esquema.sql y migrar.go)
--
-- Las tablas las crea el dueño de cada base (neondb_owner en Neon). Los
-- servicios entran con usuarios propios, sin SUPERUSER ni CREATEROLE y con
-- GRANT solo sobre sus tablas. Las claves no van aquí: se pasan al correr
-- psql (-v clave_api=... -v clave_cola=... -v clave_pagos=...) y en Render
-- viven solo en las variables de cada servicio.

-- =====================================================================
-- 1. BASE DE LA API
-- =====================================================================

CREATE TABLE sedes (
    id         bigserial PRIMARY KEY,
    nombre     text NOT NULL,
    ciudad     text NOT NULL,
    referencia text NOT NULL,
    latitud    numeric,
    longitud   numeric
);

-- Credenciales: el usuario con el que se entra y su clave con bcrypt.
CREATE TABLE cuentas (
    id         bigserial PRIMARY KEY,
    nombre     text,
    rol        text,
    clave_hash text
);
CREATE UNIQUE INDEX idx_cuentas_nombre ON cuentas (nombre);

-- Perfil de la persona (jugador u organizador). El origen es el código de la
-- red social por la que llegó (?ref=).
CREATE TABLE usuarios (
    id              bigserial PRIMARY KEY,
    nombre          text NOT NULL,
    correo          text NOT NULL,
    rol             text NOT NULL,
    ruc             text,
    whats_app       text,
    origen          text,
    acepta_contacto boolean NOT NULL DEFAULT false
);
CREATE UNIQUE INDEX idx_usuarios_correo ON usuarios (correo);

-- Los eventos deportivos que publica un organizador.
CREATE TABLE eventos (
    id             bigserial PRIMARY KEY,
    titulo         text NOT NULL,
    deporte        text NOT NULL,
    nivel          text NOT NULL,
    genero         text NOT NULL DEFAULT 'mixto', -- masculino | femenino | mixto
    inicio         timestamptz NOT NULL,
    cupos          bigint NOT NULL,
    precio         numeric(8,2) NOT NULL DEFAULT 0, -- dólares
    organizador_id bigint NOT NULL,
    sede_id        bigint NOT NULL,
    CONSTRAINT fk_eventos_organizador FOREIGN KEY (organizador_id) REFERENCES usuarios (id),
    CONSTRAINT fk_eventos_sede FOREIGN KEY (sede_id) REFERENCES sedes (id)
);

-- El registro con estado: reservada → pago_por_verificar → confirmada, o cancelada.
CREATE TABLE inscripciones (
    id         bigserial PRIMARY KEY,
    evento_id  bigint NOT NULL,
    jugador_id bigint NOT NULL,
    estado     text NOT NULL DEFAULT 'reservada',
    creado     timestamptz,
    CONSTRAINT fk_inscripciones_evento FOREIGN KEY (evento_id) REFERENCES eventos (id),
    CONSTRAINT fk_inscripciones_jugador FOREIGN KEY (jugador_id) REFERENCES usuarios (id)
);
CREATE INDEX idx_inscripciones_evento_id ON inscripciones (evento_id);
CREATE INDEX idx_inscripciones_jugador_id ON inscripciones (jugador_id);
-- Una sola inscripción activa por jugador y evento.
CREATE UNIQUE INDEX inscripcion_activa_unica ON inscripciones (evento_id, jugador_id) WHERE estado <> 'cancelada';

-- Pagos por transferencia (los verifica el organizador). No es una tabla del
-- microservicio: es de la API desde el hito 2.
CREATE TABLE pagos (
    id             bigserial PRIMARY KEY,
    inscripcion_id bigint NOT NULL,
    monto          numeric(8,2) NOT NULL, -- dólares
    banco          text NOT NULL,
    referencia     text NOT NULL,
    verificado     boolean NOT NULL DEFAULT false,
    creado         timestamptz,
    CONSTRAINT fk_pagos_inscripcion FOREIGN KEY (inscripcion_id) REFERENCES inscripciones (id)
);

-- La tabla de eventos del embudo (apartado 3.4): una fila por persona que se
-- registró, con el origen y las tres fechas.
CREATE TABLE embudo (
    usuario_id         bigint PRIMARY KEY,
    origen             text NOT NULL,        -- código de ?ref= (instagram, tiktok…)
    llego              timestamptz NOT NULL, -- cuándo entró por el enlace
    registrado         timestamptz NOT NULL, -- cuándo creó su cuenta
    completo_con_cupon timestamptz,          -- cuándo pagó con el cupón (null si todavía no)
    CONSTRAINT fk_embudo_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id)
);
CREATE INDEX idx_embudo_origen ON embudo (origen);

-- Pago con tarjeta pedido por el jugador. La API la crea en «pendiente» y
-- solo la cambia cuando llega cobro_resuelto por la cola.
CREATE TABLE solicitudes_pago (
    id             bigserial PRIMARY KEY,
    inscripcion_id bigint NOT NULL,
    clave          text NOT NULL,             -- la clave de idempotencia (va en el mensaje)
    monto          bigint NOT NULL,           -- centavos
    cupon          text NOT NULL DEFAULT '',
    monto_cobrado  bigint NOT NULL DEFAULT 0, -- centavos, con el cupón
    tarjeta_final  text NOT NULL,             -- solo los 4 últimos dígitos
    estado         text NOT NULL DEFAULT 'pendiente',
    motivo         text NOT NULL DEFAULT '',
    creado         timestamptz,
    resuelto       timestamptz,
    CONSTRAINT fk_solicitudes_pago_inscripcion FOREIGN KEY (inscripcion_id) REFERENCES inscripciones (id)
);
CREATE UNIQUE INDEX idx_solicitudes_pago_clave ON solicitudes_pago (clave);
CREATE INDEX idx_solicitudes_pago_inscripcion_id ON solicitudes_pago (inscripcion_id);

-- La cola (tabla de pendientes). Temas: cobro_pedido (la API → pagos) y
-- cobro_resuelto (pagos → la API). Cada lado marca procesado_en al leer.
CREATE TABLE cola_mensajes (
    id           bigserial PRIMARY KEY,
    tema         text NOT NULL,
    cuerpo       jsonb NOT NULL,
    creado_en    timestamptz NOT NULL DEFAULT now(),
    procesado_en timestamptz
);
CREATE INDEX cola_mensajes_pendientes ON cola_mensajes (tema, id) WHERE procesado_en IS NULL;

-- ---------------------------------------------------------------------
-- Usuario de la API: eventosports_api (no es el dueño de las tablas).
-- Sin DELETE ni TRUNCATE en ninguna tabla: la API no borra registros.
-- ---------------------------------------------------------------------
CREATE ROLE eventosports_api WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD :'clave_api';
GRANT CONNECT ON DATABASE :"DBNAME" TO eventosports_api;
GRANT USAGE ON SCHEMA public TO eventosports_api;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM eventosports_api;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM eventosports_api;

GRANT SELECT, INSERT ON TABLE cuentas TO eventosports_api;  -- POST /login la lee; POST /registro crea la cuenta
GRANT SELECT, INSERT ON TABLE usuarios TO eventosports_api; -- POST /registro crea el perfil
GRANT SELECT ON TABLE sedes TO eventosports_api;
-- UPDATE (cupos) solo porque SELECT ... FOR UPDATE lo pide: el bloqueo que
-- evita vender dos veces el último cupo. La API nunca cambia los cupos.
GRANT SELECT, INSERT, UPDATE (cupos) ON TABLE eventos TO eventosports_api;
GRANT SELECT, INSERT, UPDATE (estado) ON TABLE inscripciones TO eventosports_api;
GRANT SELECT, INSERT, UPDATE (verificado) ON TABLE pagos TO eventosports_api;
GRANT SELECT, INSERT, UPDATE (completo_con_cupon) ON TABLE embudo TO eventosports_api;
GRANT SELECT, INSERT, UPDATE (estado, monto_cobrado, motivo, resuelto) ON TABLE solicitudes_pago TO eventosports_api;
GRANT SELECT, INSERT, UPDATE (procesado_en) ON TABLE cola_mensajes TO eventosports_api;

GRANT USAGE ON SEQUENCE cuentas_id_seq, eventos_id_seq, inscripciones_id_seq, pagos_id_seq,
    solicitudes_pago_id_seq, cola_mensajes_id_seq TO eventosports_api;

-- ---------------------------------------------------------------------
-- Usuario de pagos en la base de la API: pagos_cola. Solo la cola.
-- ---------------------------------------------------------------------
CREATE ROLE pagos_cola WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD :'clave_cola';
GRANT CONNECT ON DATABASE :"DBNAME" TO pagos_cola;
GRANT USAGE ON SCHEMA public TO pagos_cola;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM pagos_cola;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM pagos_cola;
GRANT SELECT, INSERT, UPDATE (procesado_en) ON TABLE cola_mensajes TO pagos_cola;
GRANT USAGE ON SEQUENCE cola_mensajes_id_seq TO pagos_cola;

-- =====================================================================
-- 2. BASE DE PAGOS (solo el microservicio)
-- =====================================================================
CREATE DATABASE pagos;
\connect pagos

-- Un cobro por clave de idempotencia: si el mismo cobro_pedido llega dos
-- veces, el segundo choca con la clave primaria y no se cobra de nuevo.
-- Se llama cobros (y no pagos) para no repetir ningún nombre de la API.
CREATE TABLE cobros (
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
-- El cupón se usa una vez por persona: se busca un cobro aprobado con él.
CREATE INDEX cobros_cupon_jugador ON cobros (cupon, jugador_id) WHERE estado = 'aprobado';

CREATE TABLE cupones (
    codigo    text PRIMARY KEY,
    descuento int NOT NULL CHECK (descuento BETWEEN 1 AND 100), -- porcentaje
    activo    boolean NOT NULL DEFAULT true
);
-- El cupón del embudo de la red social.
INSERT INTO cupones (codigo, descuento) VALUES ('BIENVENIDA10', 10)
ON CONFLICT (codigo) DO NOTHING;

-- ---------------------------------------------------------------------
-- Usuario de pagos en su base: pagos_app. Cobra y lee cupones; nada más.
-- ---------------------------------------------------------------------
CREATE ROLE pagos_app WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD :'clave_pagos';
GRANT CONNECT ON DATABASE pagos TO pagos_app;
GRANT USAGE ON SCHEMA public TO pagos_app;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM pagos_app;
GRANT SELECT, INSERT, UPDATE (estado, motivo, terminado_en) ON TABLE cobros TO pagos_app;
GRANT SELECT ON TABLE cupones TO pagos_app;
