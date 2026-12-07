# Hito 3 · EventoSports · Grupo E · Web II A

Pareja: Carlos Sebastián Mendoza Avellán y Evelin Quijije Bailon · Aplicaciones Web II · ULEAM 2026-2

## 1 · Direcciones y acceso

| Qué | Dirección |
| --- | --- |
| API | https://eventosports.onrender.com (`GET /salud`) |
| Pagos (microservicio) | https://eventosports-pagos.onrender.com (`GET /salud`) |
| Cliente web | https://eventosports-web.onrender.com |
| Servidor MCP | https://eventosports.onrender.com/mcp (Streamable HTTP, `Authorization: Bearer <token>`; `GET /salud` es el de la API) |
| Contrato publicado | https://eventosports-web.onrender.com/api.html (de `docs/openapi.yaml`) |
| Registro | pantalla `/registro` · API `POST /registro` |
| Aviso de privacidad | https://eventosports-web.onrender.com/privacidad.html |

Usuarios de ejemplo (inventados, solo para la demostración):

| Usuario | Rol | Contraseña de ejemplo |
| --- | --- | --- |
| luis | organizador | luis-2026 |
| ana | jugador | ana-2026 |
| eva | jugador (segunda del rol que solo ve lo suyo) | eva-2026 |

- **Petición que cambia el estado de un registro:** `PATCH /inscripciones/{id}/estado` con el cuerpo
  `{"estado":"cancelada"}` y el token de **luis**, organizador del evento (también la puede hacer
  **ana**, la jugadora dueña). El aviso `estado_cambiado` le llega solo a la dueña.
- **Ruta que un rol no puede usar (403):** `GET /eventos/{id}/inscripciones` con el token de **ana**
  (es solo del organizador). Sin token, 401.
- **Palabras de la lista de «Datos creíbles» legítimas en el negocio:** «prueba», solo en el título
  «Pago de prueba» de la pantalla de pago con tarjeta (el pago es de demostración: no se cobra dinero real).

## 2 · El cliente

- **Plataforma:** web (Vite + React), publicada como sitio estático en Render. Se abre en el navegador,
  en el celular o en la computadora, sin instalar nada: https://eventosports-web.onrender.com
- Cómo se corre en una máquina y dónde está publicado: `cliente/LEEME.md`. Los textos de abajo están en
  `cliente/src/textos.js`.

| Pantalla | Rol | Rutas de la API | Carga | No hay datos | Error |
| --- | --- | --- | --- | --- | --- |
| `/` Eventos y búsqueda con IA | todos (la IA, con sesión) | `GET /salud`, `GET /eventos`, `POST /eventos/interpretar` | Estamos trayendo los eventos… la primera vez puede tardar un minuto. | Todavía no hay eventos publicados. Vuelve pronto. | No pudimos cargar los eventos. Revisa tu conexión e inténtalo de nuevo. |
| `/eventos/:id` Detalle del evento | todos | `GET /eventos/{id}`, `POST /eventos/{id}/inscripciones`, `PATCH /inscripciones/{id}/estado`, `GET /inscripciones/{id}/pago` | Estamos trayendo el evento… | Este evento ya no existe. Mira los otros eventos. | No pudimos cargar el evento. Revisa tu conexión e inténtalo de nuevo. |
| `/entrar` Iniciar sesión | público | `POST /login` | Entrando… | Escribe tu usuario y tu contraseña para entrar. | Usuario o contraseña incorrectos. |
| `/registro` Crear cuenta | público | `POST /registro` | Creando tu cuenta… | Completa los datos marcados para crear tu cuenta. | No pudimos crear tu cuenta. Inténtalo de nuevo en un momento. |
| `/mis-inscripciones` | jugador | `GET /inscripciones`, `GET /inscripciones/{id}/pago`, `PATCH /inscripciones/{id}/estado` | Estamos trayendo tus inscripciones… | Todavía no tienes inscripciones. Explora los eventos. | No pudimos cargar tus inscripciones. Revisa tu conexión e inténtalo de nuevo. |
| `/inscripciones/:id` Detalle de inscripción | jugador dueño y organizador del evento | `GET /inscripciones/{id}`, `GET /eventos/{id}`, `GET /inscripciones/{id}/pago`, `PATCH /inscripciones/{id}/estado` | Estamos trayendo tu inscripción… | No encontramos esta inscripción. Mira tus inscripciones. | No pudimos cargar la inscripción. Revisa tu conexión e inténtalo de nuevo. |
| `/inscripciones/:id/pago` Pago de prueba | jugador | `GET /inscripciones/{id}`, `GET /eventos/{id}`, `POST /inscripciones/{id}/pago`, `GET /inscripciones/{id}/pago` | Preparando tu pago… | Esta inscripción no tiene nada por pagar. | No pudimos preparar el pago. Revisa tu conexión e inténtalo de nuevo. |
| `/mis-eventos` | organizador | `GET /eventos` | Estamos trayendo tus eventos… | Todavía no tienes eventos. Crea el primero. | No pudimos cargar tus eventos. Revisa tu conexión e inténtalo de nuevo. |
| `/eventos/nuevo` Crear evento | organizador | `GET /sedes`, `POST /eventos` | Estamos trayendo las sedes… | Todavía no hay sedes para elegir. Escríbenos para agregar la tuya. | No pudimos cargar las sedes. Revisa tu conexión e inténtalo de nuevo. |
| `/eventos/:id/inscritos` Inscritos | organizador dueño | `GET /eventos/{id}`, `GET /eventos/{id}/inscripciones`, `PATCH /inscripciones/{id}/estado` | Estamos trayendo los inscritos… | Todavía nadie se inscribe en este evento. Comparte el enlace. | No pudimos cargar los inscritos. Revisa tu conexión e inténtalo de nuevo. |
| `/reportes` | organizador | `POST /graphql` | Estamos armando tus reportes… | Todavía no hay inscripciones en tus eventos. Cuando lleguen, aquí verás los números. | No pudimos cargar los reportes. Revisa tu conexión e inténtalo de nuevo. |

Los avisos en vivo (`GET /ws?token=…`) están en todas las pantallas con sesión. La pantalla `/privacidad.html`
es estática y no llama a la API.

## 3 · Matriz rol × ruta

| Ruta | Sin sesión | Jugador | Organizador |
| --- | --- | --- | --- |
| `GET /salud` | Sí | Sí | Sí |
| `POST /login` | Sí, con credenciales (429 al sexto intento en un minuto) | Sí | Sí |
| `POST /registro` | Sí | Sí | Sí |
| `GET /eventos` | Sí | Sí | Sí |
| `GET /eventos/{id}` | Sí | Sí, con su inscripción si la tiene | Sí |
| `POST /eventos` | 401 | 403 | Sí |
| `GET /sedes` | 401 | 403 | Sí |
| `POST /eventos/{id}/inscripciones` | 401 | Sí, para sí mismo | 403 |
| `GET /eventos/{id}/inscripciones` | 401 | 403 | Solo sus eventos |
| `GET /inscripciones` | 401 | Solo las suyas | 403 |
| `GET /inscripciones/{id}` | 401 | Solo la suya | Solo de sus eventos |
| `PATCH /inscripciones/{id}/estado` | 401 | Propia y transición permitida | Evento propio y transición permitida |
| `POST /inscripciones/{id}/pago` | 401 | Solo la suya | 403 |
| `GET /inscripciones/{id}/pago` | 401 | Solo la suya | Solo de sus eventos |
| `POST /eventos/interpretar` | 401 | Sí, 20 por hora | Sí, 20 por hora |
| `POST /graphql` | 401 | 403 | Sí, solo sus eventos |
| `GET /ws?token=` | Se rechaza | Sus avisos | Los avisos de sus eventos |
| `/mcp` (Bearer) | 401 | Herramientas con permisos de jugador | Herramientas con permisos de organizador |

Transiciones (`servidor/internal/negocio/estados.go`): de `reservada` a `pago_por_verificar` o
`confirmada` (jugador) o `cancelada` (los dos); de `pago_por_verificar` a `confirmada` o `reservada`
(organizador) o `cancelada` (los dos); de `confirmada` a `cancelada` (los dos). Desde `cancelada`, ninguna (422).

## 4 · Los mensajes de pagos

| Mensaje | Campos | Lo publica | Lo consume |
| --- | --- | --- | --- |
| `cobro_pedido` | `clave`, `inscripcion_id`, `jugador_id`, `monto` (centavos), `cupon`, `tarjeta` | API (`POST /inscripciones/{id}/pago`) | pagos |
| `cobro_resuelto` | `clave`, `inscripcion_id`, `estado` (`aprobado` o `rechazado`), `monto` (centavos), `cupon`, `monto_cobrado` (centavos), `motivo` | pagos | API |

- **Tabla de pendientes:** `cola_mensajes`, en la base de la API (columna `tema` con el nombre del
  mensaje). La API no llama a pagos por HTTP: escribe el mensaje en la misma transacción que la
  solicitud. Pagos entra con su usuario `pagos_cola`, que solo ve esa tabla.
- **Clave de idempotencia:** `clave`. Es la `PRIMARY KEY` de `cobros` (base de pagos) y `UNIQUE` en
  `solicitudes_pago` (base de la API). Ver `docs/hito3/esquema.sql`.
- **Prueba:** `TestMismoPagoDosVecesSeCobraUnaVez` (`pagos/internal/cobros`), corre en la integración continua.
- Tarjetas de demostración: 4242 4242 4242 4242 (aprobada) y 4000 0000 0000 0002 (rechazada). Cupón: `BIENVENIDA10`, 10 %, una vez por jugador.

## 5 · Los avisos del WebSocket

Dirección: `wss://eventosports.onrender.com/ws?token=<token>`. Sin token o con uno vencido, la conexión
se rechaza. Cada aviso es un JSON con `tipo`, `id` (de la inscripción) y `estado`.

| `tipo` | Cuándo sale | Quién lo recibe |
| --- | --- | --- |
| `inscripcion_nueva` | Un jugador se inscribe | El organizador del evento (lleva `evento_id`) |
| `estado_cambiado` | `PATCH /inscripciones/{id}/estado` | Solo el jugador dueño |
| `pago_aprobado` | Llega `cobro_resuelto` aprobado | El jugador dueño y el organizador del evento |
| `pago_rechazado` | Llega `cobro_resuelto` rechazado | Solo el jugador dueño (lleva `motivo`) |

Ejemplo: `{"tipo":"estado_cambiado","id":11,"estado":"cancelada"}`

## 6 · Los reportes de GraphQL

`POST /graphql` con el token de **luis** (organizador). Sin token, 401; con el de **ana**, 403. Las
consultas están en `cliente/src/reportes.graphql`; el esquema, en `docs/esquema.graphql`.

```graphql
query InscripcionesPorEstado {
  inscripcionesPorEstado { estado cantidad }
}
```

```graphql
query EventosMasPedidos($limite: Int = 5) {
  eventosMasPedidos(limite: $limite) {
    id titulo deporte inicio cupos inscritos confirmadas ocupacion
    porEstado { estado cantidad }
  }
}
```

- **Límite:** profundidad máxima 8 (`graphql.MaxDepth`, `servidor/internal/reportes`).
- **Consulta que lo supera** (profundidad 10, por la introspección; se rechaza con un error de profundidad):

```graphql
{ __schema { types { fields { type { ofType { ofType { ofType { ofType { ofType { name } } } } } } } } } }
```

## 7 · La IA y el servidor MCP

- **Función del negocio:** la búsqueda en lenguaje natural de la pantalla de eventos. El modelo
  convierte la frase en filtros (deporte, nivel, ciudad y fecha), que el servidor valida contra sus listas.
- **Ruta:** `POST /eventos/interpretar` con sesión (cualquier rol). Cuerpo de ejemplo:
  `{"texto":"fútbol casual el sábado en Manta"}`
- **Proveedores:** Google Gemini (`gemini-3.5-flash-lite`, por defecto) y Groq (`openai/gpt-oss-20b`).
  Se cambian con la variable **`PROVEEDOR_IA`** (`gemini` o `groq`); las claves van en `GEMINI_API_KEY`
  y `GROQ_API_KEY`, solo en el servidor.
- **Límite de uso:** 20 por hora y por usuario (`LIMITE_IA_POR_HORA`); la 21.ª responde 429. Si el
  proveedor falla, la API responde antes de 15 segundos con un mensaje para el usuario.

Herramientas MCP (`servidor/internal/herramientas`), con los permisos del usuario del token:

| Herramienta | Qué hace | Cambia algo | Argumentos de ejemplo | Rol que no la puede usar |
| --- | --- | --- | --- | --- |
| `buscar_eventos` | Busca eventos con cupos libres, por deporte, nivel, categoría (masculino, femenino o mixto) y ciudad | No | `{"deporte":"futbol","genero":"femenino","ciudad":"Manta"}` | — |
| `ver_evento` | Un evento con su sede y cupos | No | `{"evento_id":25}` | — |
| `mis_inscripciones` | Las inscripciones de la persona | No | `{}` | organizador |
| `inscribirme` | Inscribe a la persona en un evento | Sí | `{"evento_id":25}` | organizador |
| `cambiar_estado` | Cambia el estado de una inscripción | Sí | `{"id":11,"estado":"cancelada"}` | el que no es dueño ni organizador del evento |
| `inscritos_de_mi_evento` | Los inscritos de un evento propio | No | `{"evento_id":25}` | jugador |

Para comprobar los permisos: `inscribirme` con el token de **luis** (organizador) devuelve un error, y
`GET /eventos/25/inscripciones` muestra que no se creó ninguna inscripción.

## 8 · El embudo

> Medido el domingo 6 de diciembre hacia las 21:00, unas horas después de publicar.

- **Fecha de la publicación:** domingo 6 de diciembre de 2026, en WhatsApp (estado y grupos) e Instagram.
- **Enlaces, uno por red:** `ref` lo lee la app (cupón y origen al registrarse) y `utm_source` lo lee
  Umami, porque WhatsApp no manda la página de origen.
  - WhatsApp: `https://eventosports-web.onrender.com/?ref=whatsapp&utm_source=whatsapp&utm_medium=social&utm_campaign=lanzamiento`
  - Instagram: `https://eventosports-web.onrender.com/?ref=instagram&utm_source=instagram&utm_medium=social&utm_campaign=lanzamiento`
- **Analítica de terceros:** Umami Cloud (sin cookies), en `index.html` y `privacidad.html`.
- **Consulta del embudo:** `docs/hito3/embudo.sql` (deja fuera el origen `prueba`).

Por red (la tabla `embudo` cuenta a quien se registró; Umami, a quien llegó aunque no se registre):

| Origen | Llegaron (Umami, por `utm_source`) | Se registraron (`embudo`) | Completaron con el cupón (`embudo`) |
| --- | --- | --- | --- |
| Instagram | 7 | 5 | 1 |
| WhatsApp | 7 | 3 | 0 |
| Directo (sin `?ref=`) | — | 2 | 0 |
| Otro valor de `utm_source` (`aDqCFYfU`) | 2 | — | — |

En total, Umami contó **15 visitantes, 16 visitas y 62 páginas vistas** en las últimas 24 horas.

**Lo que se ve:** de 14 llegadas marcadas por red, 8 personas crearon cuenta y 1 completó un pago con
el cupón (Instagram). Las dos fuentes no cuentan lo mismo, y por eso no cuadran del todo:
- Umami cuenta por navegador y no usa cookies: si alguien abre el enlace en el navegador de Instagram
  y después en Chrome, son dos visitas.
- Nuestra tabla guarda el origen al registrarse, aunque la persona se haya registrado horas después.
- En Instagram el enlace de la descripción no se puede tocar, así que algunas personas lo copiaron a
  mano. Por eso Instagram tiene 5 registros con solo 7 llegadas.
- `aDqCFYfU` es un valor de `utm_source` que no pusimos nosotros. Probablemente lo agregó la app que
  abrió el enlace: son 2 vistas y no se cuentan en ninguna red.

Capturas en `docs/hito3/red_social/`: `whatsapp_estado.png`, `instagram_publicacion.webp`,
`umami_resumen.png`, `umami_fuentes.png` y `embudo_neon.png` (el resultado de la consulta 1 de
`embudo.sql` en el SQL Editor de Neon).

## 9 · El cambio anunciado

El pedido: pagar con DeUna y en efectivo, dentro de la API principal. Qué se hizo y cómo se muestra
en vivo: `docs/hito3/cambio_del_cliente.md`.

- Pull request: [#1 «Cambio del cliente»](https://github.com/uleam-web-2026-2/Web2-MENDOZA-QUIJIJE/pull/1), abierto hacia `main` y sin fusionar · rama `cambio-del-cliente` · predicción en
  `docs/hito3/prediccion.md` (commit `74666d7`, subido solo y antes que el código).
- Parte medida (criterios 8 y 9): commit `7dc63f2`, cerrada con `docs/hito3/listos-8-9.md`
  (`94a4717`). DeUna (criterios 1 a 7) va después, en `9ad0fb9`.
- Pruebas: `TestCriterio2…`, `TestCriterio4…`, `TestCriterio5…`, `TestCriterio8…` y
  `TestCriterio9…`, en verde en la integración continua. No cambia ningún archivo de `pagos/` ni
  ninguna prueba que ya existía.

| Archivo | Predicho | Tocado de verdad (hasta `listos-8-9.md`) |
| --- | --- | --- |
| `servidor/internal/modelo/modelos.go` | Sí | Sí |
| `servidor/internal/negocio/pagos_locales.go` (nuevo) | Sí | Sí |
| `servidor/internal/negocio/pagos.go` | Sí | Sí |
| `servidor/internal/negocio/servicio.go` | Sí | Sí |
| `servidor/internal/datos/almacen_gorm.go` | Sí | Sí |
| `servidor/internal/datos/base.go` | Sí | Sí |
| `servidor/internal/datos/permisos.go` | Sí | Sí |
| `servidor/internal/eventosports/pagos.go` | Sí | Sí |
| `servidor/internal/eventosports/rutas.go` | Sí | Sí |
| `servidor/internal/eventosports/pago_local_test.go` (nuevo) | Sí | Sí |

Los 10 predichos se tocaron y no se tocó ninguno fuera de la predicción (sin contar `docs/`): 100 % y
100 %. En esa parte se agregaron 564 líneas y se borraron 2 (sin contar `docs/`). Después, DeUna tocó
además `negocio/reportes.go`, `reportes/reportes.go`, `reportes/esquema.graphql` y la prueba nueva
`eventosports/pago_deuna_test.go`, fuera de la parte medida.

## 10 · Recuadro de cumplimiento

☑ Todo publicado con HTTPS · ☑ Contrato sin «(plan)» · ☑ Cliente completo de los dos roles ·
☑ Cinco pruebas con sus cambios (los dos problemas que salieron, cada uno con su cambio; ver `docs/hito3/pruebas/resultados.md`) · ☑ Embudo medido con analítica de un tercero ·
☑ Pagos aparte, con su cola · ☑ Pendiente con pagos caído y cobro una sola vez ·
☑ WebSocket con sesión · ☑ Reportes por GraphQL con límite · ☑ 401, 403, CORS y 429 ·
☑ IA desde el servidor, con dos proveedores · ☑ Servidor MCP con los permisos del usuario ·
☑ Pull request del cambio con su predicción · ☑ Integración continua en verde

La declaración de la plataforma y del contrato de los mensajes está en `docs/hito3_declaracion.md`.
