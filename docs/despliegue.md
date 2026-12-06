# Registro de despliegue - EventoSports

## Base de datos (Neon - PostgreSQL 16)
- **Proyecto:** `eventosports`
- **Región:** AWS US East 1 (N. Virginia)
- **Rol de aplicación:** `eventosports_api` creado por SQL con privilegios mínimos sobre el esquema `public`, tablas y secuencias.
- **Verificación de seguridad:** `select pg_has_role('eventosports_api', 'neon_superuser', 'member');` devolvió `f`.
- **Migración inicial:** Ejecutada al arrancar la API (`go run .`), creando las 6 tablas del esquema `public` sin errores.