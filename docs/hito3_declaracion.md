# Hito 3 · Declaración de EventoSports

Pareja: Carlos Sebastián Mendoza Avellán y Evelin Quijije Bailon · Aplicaciones Web II · 2026-2

## Plataforma del cliente y por qué

**Primero web (Vite, en `http://localhost:5173`), después una app Android para los jugadores.**

En EventoSports hay dos usuarios con necesidades distintas. El **organizador** publica eventos, revisa
la lista de inscritos y verifica los comprobantes de pago: lo hace sentado, con pantalla grande, y le
sirve la web. El **jugador** reserva su cupo y paga por transferencia desde la app de su banco, en el
celular, y a veces con señal irregular (las canchas de Manta, como dice la ficha del hito 1). Por eso,
después de la web, el cliente natural del jugador es una app Android.

Empezamos por la web porque la API ya está preparada para ese origen (CORS y `/ws` aceptan solo
`origenFront`) y se prueba en cualquier navegador. Por pensar en Android, los avisos van por
**WebSocket** y no por SSE: `EventSource` es del navegador, mientras que la misma ruta `/ws?token=…`
sirve en el navegador y en Android.

## Contrato de los mensajes de pagos

> Actualizado el 6-dic-2026, al construir pagos con la Guía 1. La versión del 27 de noviembre
> describía los avisos del WebSocket; aquí están los mensajes entre la API y el microservicio de
> pagos, y abajo los avisos que salen después.

- **La cola:** una tabla de pendientes en PostgreSQL, `cola_mensajes`, en la base de la API. La API
  deja el mensaje en la misma transacción que guarda la solicitud de pago (o quedan los dos o
  ninguno), sin un servicio más que publicar. Cada servicio la revisa cada 2 segundos con
  `FOR UPDATE SKIP LOCKED`. Pagos entra con su propio usuario, `pagos_cola`, que solo puede leer,
  publicar y marcar mensajes en esa tabla: no ve ninguna otra tabla de la API.

| Mensaje | Campos (nombre: tipo) | Lo publica | Lo consume |
| --- | --- | --- | --- |
| `cobro_pedido` | `clave`: texto · `inscripcion_id`: entero · `jugador_id`: entero · `monto`: entero, centavos · `cupon`: texto · `tarjeta`: texto | API (`POST /inscripciones/{id}/pago`) | pagos |
| `cobro_resuelto` | `clave`: texto · `inscripcion_id`: entero · `estado`: `aprobado` o `rechazado` · `monto`: entero, centavos · `cupon`: texto · `monto_cobrado`: entero, centavos · `motivo`: texto | pagos | API |

- **Clave de idempotencia:** el campo `clave` (26 letras al azar, `crypto/rand.Text()`), que la API
  genera una vez por pago y viaja en los dos mensajes. Es la `PRIMARY KEY` de la tabla `cobros` de
  pagos (`INSERT ... ON CONFLICT (clave) DO NOTHING`) y `UNIQUE` en `solicitudes_pago` de la API.
- **Prueba que lo comprueba:** `TestMismoPagoDosVecesSeCobraUnaVez`, en `pagos/internal/cobros`.
- **Estado de pagado:** la inscripción pasa de `reservada` a `confirmada` cuando llega
  `cobro_resuelto` con `aprobado`. `confirmada` ya era el estado de una inscripción pagada (por
  transferencia verificada); no se agregó otro. Ningún `PATCH` la deja confirmada sin pago.
- **El cupón:** lo aplica pagos. `BIENVENIDA10` descuenta 10 %, una vez por jugador (250 → 225).
- **Tarjetas:** solo las dos de prueba (4242 4242 4242 4242 se aprueba, 4000 0000 0000 0002 se
  rechaza). La API rechaza cualquier otra con 422 antes de guardar nada, y pagos guarda solo los
  4 últimos dígitos.

### Avisos por el WebSocket

Los avisos llegan por `GET /ws?token=…`, un objeto JSON por mensaje, con `tipo`, `id` (de la
inscripción) y `estado` (de la inscripción después del cambio). Se envían después del COMMIT.

| `tipo` | Cuándo se envía | Quién lo recibe | Campos además de `tipo`, `id` y `estado` |
| --- | --- | --- | --- |
| `inscripcion_nueva` | Un jugador se inscribe | Solo el organizador **del evento** | `evento_id` |
| `estado_cambiado` | Cambia el estado con `PATCH /inscripciones/{id}/estado` | Solo el jugador dueño | — |
| `pago_aprobado` | Llega `cobro_resuelto` aprobado | El jugador dueño y el organizador del evento | `motivo` (si se cobró sin cupos), `evento_id` (al organizador) |
| `pago_rechazado` | Llega `cobro_resuelto` rechazado | Solo el jugador dueño | `motivo` |

Ejemplo: `{"tipo":"pago_aprobado","id":11,"estado":"confirmada"}`

Reglas:
- Un aviso puede perderse si la conexión está cerrada. El dato correcto siempre está en
  `GET /inscripciones/{id}` y `GET /inscripciones/{id}/pago`.
- El cliente ignora los `tipo` que no conoce.
- Nunca viajan el token, la contraseña ni la tarjeta.
