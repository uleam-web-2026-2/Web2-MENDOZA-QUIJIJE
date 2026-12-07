-- Lo corre el contenedor de PostgreSQL la primera vez (docker-entrypoint-initdb.d).
-- La base de la API (eventosports) la crea POSTGRES_DB; aquí va la de pagos.
-- Las tablas y los usuarios los crean las migraciones de compose.yaml.
CREATE DATABASE pagos;
