# EventoSports

Plataforma de eventos deportivos de Manabí: los organizadores publican partidos y torneos de fútbol, pádel, tenis, básquet y natación, y los jugadores reservan su cupo y pagan.

Carlos Sebastián Mendoza Avellán y Evelin Quijije Bailon · Grupo E · Aplicaciones Web II A · ULEAM 2026-2.

## Dónde está publicado

| Pieza | Dirección |
| --- | --- |
| Cliente web | https://eventosports-web.onrender.com |
| API | https://eventosports.onrender.com (`GET /salud`) |
| Pagos (microservicio) | https://eventosports-pagos.onrender.com (`GET /salud`) |
| Servidor MCP | https://eventosports.onrender.com/mcp (con `Authorization: Bearer <token>`) |
| Contrato de la API | https://eventosports-web.onrender.com/api.html |
| Aviso de privacidad | https://eventosports-web.onrender.com/privacidad.html |

Render publica desde la rama `despliegue`; la base de datos está en Neon (PostgreSQL). El plan gratis duerme los servicios: la primera petición puede tardar un minuto.

Usuarios inventados para la demostración: `luis` / `luis-2026` (organizador, dueño de los eventos del catálogo), `ana` / `ana-2026` y `eva` / `eva-2026` (jugadores). Cualquiera puede crear su cuenta de jugador en `/registro`.

## Qué hace

- **Jugador:** busca eventos por deporte, nivel, categoría (masculino, femenino o mixto), ciudad y día, o escribiendo una frase («fútbol casual el sábado en Manta») que la IA convierte en filtros. Se inscribe, paga con tarjeta de demostración o por transferencia, y recibe avisos en vivo.
- **Organizador:** publica eventos en sus sedes, ve los inscritos, verifica comprobantes de transferencia y mira sus reportes.
- **Estados de una inscripción:** `reservada` → `pago_por_verificar` → `confirmada`, o `cancelada`. Desde `cancelada` no se vuelve (422).

## Cómo está hecho

| Carpeta | Qué es |
| --- | --- |
| `cliente/` | Aplicación web (Vite + React 19 + Tailwind 4), sitio estático. Ver `cliente/LEEME.md` |
| `servidor/` | API en Go (chi, GORM, PostgreSQL): REST, GraphQL para los reportes, WebSocket para los avisos, IA y servidor MCP |
| `pagos/` | Microservicio de cobros en Go, con su propia base. Habla con la API solo por la cola |
| `docs/` | Contrato, decisiones, despliegue y la hoja del hito 3 |
| `compose.yaml` | Todo en una máquina: la base (con la cola), la API y pagos |

Capas del servidor (`servidor/internal/`): `eventosports/` recibe HTTP y traduce errores a códigos; `negocio/` tiene los casos de uso y las reglas (no conoce HTTP ni GORM); `datos/` hace las consultas, transacciones y migraciones; `modelo/` tiene las entidades. Además: `sesion/` (JWT y bcrypt), `cola/` (la tabla de pendientes), `reportes/` (GraphQL), `asistente/` y `modelos/` (la IA con Gemini o Groq) y `herramientas/` (MCP).

**Pagos:** la API no llama a pagos. Guarda la solicitud y el mensaje `cobro_pedido` en la misma transacción, en la tabla `cola_mensajes`; pagos lo toma, cobra una sola vez (clave de idempotencia) y responde con `cobro_resuelto`. Tarjetas de demostración: 4242 4242 4242 4242 (aprobada) y 4000 0000 0000 0002 (rechazada). Cupón `BIENVENIDA10`: 10 %, una vez por jugador.

## Cómo correrlo en una máquina

Con Docker, desde la raíz:

```powershell
Copy-Item .env.example .env   # y poner las claves (solo letras y números)
docker compose up --build
```

API en http://localhost:8080 y pagos en http://localhost:8091. El cliente se corre aparte:

```powershell
cd cliente
npm install
npm run dev   # http://localhost:5173, con VITE_API_URL=http://localhost:8080 en cliente/.env.local
```

Sin Docker, con un PostgreSQL propio: `cd servidor`, `go run . -migrar` (con el dueño de la base en `MIGRACION_DATABASE_URL`) y después `go run .`. Las variables están en `servidor/.env.example` y `pagos/.env.example`.

Pruebas: `go test ./...` en `servidor/` y en `pagos/`. La integración continua (`.github/workflows/integracion.yml`) corre `go vet`, `go test` y `govulncheck` en cada push.

## Documentos

| Archivo | Contenido |
| --- | --- |
| `docs/hito3_hoja.md` | Hoja del hito 3: direcciones, pantallas, matriz rol × ruta, mensajes, avisos, reportes, IA, MCP y embudo |
| `docs/hito3_declaracion.md` | Plataforma del cliente y contrato de los mensajes de pagos |
| `docs/decisiones.md` | Las decisiones de cada semana y del hito 3, con sus razones |
| `docs/despliegue.md` | Neon, Render, variables, migración y catálogo de canchas |
| `docs/openapi.yaml` y `docs/api.html` | Contrato de la API y su versión navegable |
| `docs/esquema.graphql` | Esquema de los reportes |
| `docs/hito3/` | Esquema SQL, consultas del embudo y de reportes, pruebas con usuarios y publicación en redes |
| `docs/anteriores/` | Entregas anteriores: hito 1 (ficha del negocio), hito 2 (colección de Bruno y capturas) y las evidencias de los talleres 12 y 13 que cita `decisiones.md` |

## Uso de IA

Hito 1 y 2: con asistencia de Codex. Talleres 12 y 13 e hito 3: hecho en conjunto por Sebastián y Claude Code (Claude Opus 5.5). El código de tokens y guardia viene del material docente. El detalle está al final de cada sección de `docs/decisiones.md`.
