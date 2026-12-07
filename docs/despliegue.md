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

## Catálogo de canchas y eventos (6-dic-2026)
Para que la página publicada no se vea vacía, `servidor/internal/datos/catalogo.go`
trae 8 canchas (Manta, Portoviejo, Jaramijó y Montecristi) y 18 eventos de los
cinco deportes, organizados por luis, con fechas de 1 a 24 días desde el día en
que se cargan. Se cargan con el dueño de las tablas:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\servidor\scripts\catalogo-neon.ps1
```

El script pide la cadena de `neondb_owner` sin mostrarla y corre
`go run . -catalogo`. No cambia tablas, claves ni permisos, ni hay que tocar
Render. Usa ids desde 101 con `FirstOrCreate`: repetirlo no duplica nada.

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
| `ORIGENES_PERMITIDOS` | `http://localhost:5173,https://eventosports-web.onrender.com` (sin espacios ni `/` al final) |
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

### Prueba de punta a punta en Render (6-dic-2026, 13:30)
Un script de Node (desde la PC, contra las dos URL públicas) recorrió todo lo del hito 3 con las
cuentas de ejemplo y una cuenta nueva. 39 de 42 comprobaciones dieron lo esperado; las otras 3 no
llegaron a la API (ver la nota de abajo). La salida, línea por línea, está en
`docs/hito3/prueba_render_salida.txt`.

| Grupo | Petición | Resultado |
| --- | --- | --- |
| Salud | `GET /salud` de la API y de pagos | 200 y 200 `{"estado":"ok"}` |
| Sesión | `POST /login {}` · ana · luis | 400 · 200 · 200 |
| Registro | `{}` · usuario `ana` (ya existe) · clave de 5 letras | 400 · 409 · 400 |
| Registro | `prueba_hito3_7ac2` con `origen: prueba` | 201, rol jugador, origen prueba, con token |
| Sedes | sin token · ana (jugador) · luis (organizador) | 401 · 403 · 200 |
| CORS | `Origin: http://localhost:5173` · `Origin: https://malo.example` | lo nombra · no lo nombra |
| Avisos | `GET /ws` sin token · WebSocket de luis y de ana | 401 · los dos abiertos |
| Inscripción | ana en el evento 25 (2,50 USD) | 201 reservada (inscripción 1) |
| Pagos | `{}` · tarjeta 5555… · luis paga por ana | 400 · 422 · 403 |
| Pagos | ana con 4000 0000 0000 0002 | 202 pendiente, `tarjeta_final` 0002, sin la tarjeta completa |
| Pagos | otro pago mientras ese está pendiente | 409 |
| Pagos | lo resuelve pagos por la cola | rechazado en ~2 s; la inscripción sigue reservada |
| Pagos | ana reintenta con 4242 4242 4242 4242 | 202 → aprobado por 250 en ~4 s → inscripción **confirmada** |
| Pagos | luis (organizador del evento) ve el pago · `GET /inscripciones` de ana | 200 · la 1 confirmada |
| Avisos | lo que llegó por WebSocket | luis: `inscripcion_nueva`, `pago_aprobado`; ana: `pago_rechazado`, `pago_aprobado` |
| Cupón | `prueba_hito3_7ac2` paga el 25 con 4242 y `bienvenida10` | 202 con BIENVENIDA10 → aprobado por **225** (10 % menos) |
| MCP | `POST /mcp` sin token · `initialize` con el token de ana | 401 · 200, servidor `eventosports` |
| MCP | `tools/list` · `tools/call mis_inscripciones` | las 6 herramientas · trae la inscripción confirmada |

**Las 3 que no llegaron a la API:** `?ciudad=' OR 1=1 --`, `?deporte=' OR 1=1 --` y
`/inscripciones/1 OR 1=1` respondieron 403 con una página `Blocked` de Cloudflare
(`Server: cloudflare`), que está delante de Render y frena las URL con forma de inyección SQL
antes de que lleguen al servicio. Es una capa más, no la nuestra: la defensa de la API está en
`inyeccion_test.go` (CI). Con pedidos que Cloudflare deja pasar, la API respondió lo suyo:
`?ciudad=Manta'` → 200 `[]`, `?deporte=futbol'x` → 422 y `/inscripciones/1abc` → 400.

**Datos que dejó la prueba en Neon:** la inscripción 1 de ana en el evento 25 (confirmada, con
un pago rechazado y uno aprobado) y la cuenta `prueba_hito3_7ac2` con la inscripción 2
(confirmada con BIENVENIDA10). Ocupan 2 de los 14 cupos del evento 25. ana todavía puede usar
el cupón. `docs/hito3/embudo.sql` deja fuera el origen `prueba`.

Render duerme el servicio gratuito tras 15 minutos sin peticiones HTTP, y un pagos dormido no
revisa la cola: lo pendiente se cobra cuando despierta (eso es la resiliencia, no un error).
Antes de una demostración se abre `https://eventosports-pagos.onrender.com/salud` y se espera el
`{"estado":"ok"}`. No se usa un servicio que lo despierte cada pocos minutos: las 750 horas del
mes son de toda la cuenta.

## Cliente web (Render - Static Site, hito 3)
- **URL:** https://eventosports-web.onrender.com
- **Rama:** `despliegue` · **Root Directory:** `cliente`
- **Build Command:** `npm ci && npm run build` · **Publish Directory:** `dist`
- **Variables de entorno:** `VITE_API_URL=https://eventosports.onrender.com` y `NODE_VERSION=22`
  (Vite 8 pide Node 20.19 o más).
- **Redirects/Rewrites:** Source `/*`, Destination `/index.html`, Action **Rewrite**. Sin la
  regla, abrir o recargar `/mis-inscripciones` da 404, porque esas rutas las resuelve React.
- En la API, `ORIGENES_PERMITIDOS` lleva la dirección del sitio: CORS y el WebSocket usan la
  misma lista.

**Comprobación (6-dic-2026, 16:30):** `/`, `/mis-inscripciones`, `/eventos/1`, `/privacidad.html`,
`/og.png` y `/fuentes/geist.woff2` responden 200. El `OPTIONS /eventos` con
`Origin: https://eventosports-web.onrender.com` devuelve ese mismo origen en
`Access-Control-Allow-Origin`, y `http://localhost:5173` sigue permitido. En el navegador cargan
los eventos publicados y `?ref=instagram` muestra el cupón y guarda la llegada.
