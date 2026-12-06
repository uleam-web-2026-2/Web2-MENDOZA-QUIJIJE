# Registro de despliegue - EventoSports

Ninguna clave está en este archivo ni en el repositorio: las cadenas de
conexión y el secreto de los tokens viven solo en las variables de Render y
en el `.env` de cada máquina (que Git ignora).

## Base de datos (Neon - PostgreSQL 16)
- **Proyecto:** `eventosports`, base `neondb`.
- **Región:** AWS US East 1 (N. Virginia), la misma región que el servicio de Render.
- **Roles:**
  - `neondb_owner`: dueño de las tablas. Solo se usa para migrar, desde una PC; nunca va en Render.
  - `eventosports_api`: el usuario de la API, creado por SQL con privilegios mínimos sobre el esquema `public`, tablas y secuencias (la lista está en `servidor/internal/datos/permisos.go`).
- **Verificación de seguridad:** `select pg_has_role('eventosports_api', 'neon_superuser', 'member');` devolvió `f`.
- **Migración inicial:** ejecutada al arrancar la API (`go run .`), creando las 6 tablas del esquema `public` sin errores. Desde el taller 13 la API ya no migra al arrancar: migra el dueño con `go run . -migrar` (abajo).

## Migración y siembra (6-dic-2026)
Desde la raíz del repositorio, en la PC de Sebastián:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\servidor\scripts\migrar-neon.ps1
```

El script pide la cadena de `neondb_owner` sin mostrarla, le pone una clave
nueva al azar a `eventosports_api`, corre `go run . -migrar` con
`DEMO_SEED=true` (tablas, ana, eva y luis, la sede 3 y los eventos 25 y 26) y
deja en el portapapeles la `DATABASE_URL` de `eventosports_api` para pegarla
en Render. Se puede repetir: no borra nada, la siembra usa ids fijos con
`FirstOrCreate`, y cada vez hay que actualizar la clave en Render.

**Problema encontrado:** la primera vez falló con `permission denied to alter
role`. En PostgreSQL 16, quien no es superusuario (como `neondb_owner`) no puede
ni nombrar `SUPERUSER`, `CREATEDB`, `REPLICATION` o `BYPASSRLS` en `ALTER ROLE`,
aunque sea para quitarlos. Como `eventosports_api` ya existía, la migración
usaba `ALTER ROLE` y fallaba. Se corrigió en el commit `36ca341`: ahora solo
cambia la clave, `LOGIN`, `CREATEROLE` e `INHERIT`, y revisa los otros cuatro
atributos en `pg_roles`. La prueba `TestPrepararUsuarioAPIDosVeces` lo cubre.

## API (Render - Web Service)
- **URL:** https://eventosports.onrender.com
- **Rama:** `despliegue` · **Root Directory:** `servidor` · **Language:** Go
- **Build Command:** `go build -tags netgo -ldflags '-s -w' -o app .`
- **Start Command:** `./app`
- **Región:** Virginia (US East) · **Plan:** Free
- **Health Check Path:** `/salud`
- **Variables de entorno** (solo los nombres):

| Variable | Valor |
| --- | --- |
| `DATABASE_URL` | cadena de `eventosports_api` con `sslmode=require` (la deja el script) |
| `JWT_SECRET` | generada con el botón Generate de Render |
| `ORIGENES_PERMITIDOS` | `http://localhost:5173` (después, el dominio del cliente) |
| `CABECERA_IP` | `CF-Connecting-IP` (la reescribe Cloudflare; el cliente no puede falsificarla) |

No se ponen `PORT` ni `PUERTO` (Render pone `PORT` y la API la lee), ni
`MIGRACION_DATABASE_URL` ni `DEMO_SEED`: la API publicada nunca usa al dueño.

En el plan Free el servicio se duerme tras 15 minutos sin peticiones; la
primera petición después tarda cerca de un minuto en despertarlo.

## Comprobaciones en la URL de Render (6-dic-2026)
| Petición | Resultado |
| --- | --- |
| `GET /salud` | 200 `{"estado":"ok"}` (la API está arriba y la base responde al ping) |
| `GET /eventos` | 200, con los 2 eventos de ejemplo (fútbol y pádel en Cancha El Palmar, Manta) |
| `POST /login` `{"usuario":"luis",...}` | 200 con token (organizador) |
| `POST /login` `{"usuario":"ana",...}` | 200 con token (jugador) |
| `POST /login` `{}` | 401 `usuario o contraseña incorrectos` (desde el registro del hito 3: 400 `faltan el usuario o la contraseña`) |

Para comprobar con qué usuario entra Render, en el SQL Editor de Neon:

```sql
SELECT usename, count(*) FROM pg_stat_activity WHERE datname = current_database() GROUP BY usename;
```

La conexión de Render debe aparecer como `eventosports_api`.

## Volver a migrar cuando el código trae tablas nuevas
La API no migra al arrancar. Si un commit agrega tablas o columnas (por
ejemplo, el registro con el embudo del hito 3: `usuarios.origen`,
`usuarios.acepta_contacto` y la tabla `embudo`), hay que correr de nuevo el
script con el dueño. Para no tocar Render, cuando el script pregunta por la
`DATABASE_URL` de la API se pega la que hoy tiene Render (Environment): la
migración le deja a `eventosports_api` la misma clave, con sus permisos nuevos.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\servidor\scripts\migrar-neon.ps1
```

Mientras no se migre, las rutas que ya existían siguen funcionando; solo las
nuevas (`POST /registro`) responden 500.

## Pagos: la segunda base y el segundo servicio (hito 3)
1. **Neon:** en el mismo proyecto y en la rama `production`, la base `pagos` (Databases › New
   database, dueño `neondb_owner`), con ese nombre exacto: PostgreSQL distingue mayúsculas. La
   primera vez se creó como `Pagos_BD` y la migración falló con `database "pagos" does not exist`
   (6-dic-2026); se creó `pagos` y se volvió a correr el script. Los usuarios `pagos_cola` y `pagos_app` **no** se crean en la pantalla
   Roles: Neon hace miembros de `neon_superuser` a los roles de la consola, y con eso podrían
   leer las tablas de la API. Los crea el script con SQL, con los permisos justos.
2. **El script** (`servidor/scripts/migrar-neon.ps1`) pide la cadena de `neondb_owner` y, para
   `eventosports_api`, `pagos_cola` y `pagos_app`, la URL que ya tiene Render (para conservar su
   clave) o Enter (clave nueva). Migra las dos bases y copia al portapapeles, una por una, las
   URL nuevas que hay que pegar en Render. Si lo pegado no es la cadena que pide, avisa y vuelve
   a preguntar: antes terminaba, y era fácil pegar la cadena en la consola, donde se ve y queda
   en el historial de PowerShell.
3. **Render:** New › Web Service, el mismo repositorio, rama `despliegue`.

| Campo | Valor |
| --- | --- |
| Name | `eventosports-pagos` |
| Root Directory | `pagos` |
| Runtime / Region / Plan | Go · Virginia (US East, como Neon) · Free |
| Build Command | `go build -tags netgo -ldflags '-s -w' -o app .` |
| Start Command | `./app` |
| Health Check Path | `/salud` |
| `DATABASE_URL` | la base `pagos` con `pagos_app` (la da el script) |
| `COLA_URL` | la base `neondb` con `pagos_cola` (la da el script) |

No se pone `PORT`: lo pone Render. Pagos no tiene `JWT_SECRET` ni la `DATABASE_URL` de la API, y
la API no tiene ninguna URL de pagos: cada servicio guarda solo sus propias claves.

- **URL:** https://eventosports-pagos.onrender.com
- **Comprobación (6-dic-2026):** `GET /salud` respondió 200 `{"estado":"ok"}`, o sea que pagos
  entró a su base con `pagos_app` y a la cola con `pagos_cola`.

Render duerme el servicio gratuito tras 15 minutos sin peticiones HTTP, y un pagos dormido no
revisa la cola: lo pendiente se cobra cuando despierta (eso es la resiliencia, no un error).
Antes de una demostración se abre `https://eventosports-pagos.onrender.com/salud` y se espera el
`{"estado":"ok"}`. No se usa un servicio que lo despierte cada pocos minutos: las 750 horas del
mes son de toda la cuenta.
