# Cambio del cliente · DeUna y efectivo

Pedido publicado el domingo 6 de diciembre de 2026 a las 08:00. Rama `cambio-del-cliente`; el pull
request «Cambio del cliente» va hacia `main` y queda abierto.

## Qué se hizo

Un pago «por confirmar» dentro de la API principal (tabla `pagos_locales`), sin tocar `pagos/`:

| Medio | Quién lo crea | Quién lo confirma | Comprobante | Se vence a las |
| --- | --- | --- | --- | --- |
| DeUna | el jugador dueño | el organizador del evento | obligatorio | 24 horas |
| Efectivo | el jugador dueño | el organizador del evento | no lleva | 2 horas |

- `POST /inscripciones/{id}/pago-local` con `{"medio":"deuna"}` o `{"medio":"efectivo"}`: 201 con la
  referencia única (`ES-…`), `estado: por_confirmar` y `vence`. La inscripción sigue `reservada`.
- `POST /inscripciones/{id}/pago-local/confirmacion` con `{"comprobante":"…"}`: solo el organizador
  del evento (el jugador recibe 403). La inscripción pasa a `confirmada` y llega `pago_aprobado` por
  WebSocket, igual que con tarjeta. Vencido, anulado o ya confirmado: 409.
- `GET /inscripciones/{id}/pago-local`: el último, con el estado que tiene a esta hora.
- El vencimiento se calcula con el reloj del servicio: un pago por confirmar cuya hora `vence` ya
  pasó está vencido. Vencido, la inscripción queda libre para pagarse otra vez, con tarjeta o DeUna.
- Al cancelar una inscripción con un pago por confirmar (efectivo, DeUna o tarjeta pendiente), ese
  pago se anula; si después llega la confirmación, la API responde 409 y la inscripción sigue
  cancelada.
- Una inscripción pagada por cualquier medio no se vuelve a pagar (409).
- GraphQL: `pagosPorMedio` da, para los eventos del organizador, cuántos pagos hay por medio
  (tarjeta, transferencia, deuna, efectivo), cuánto suman y cuántos esperan.

| Criterio | Dónde se comprueba |
| --- | --- |
| 2, 4, 5 | `TestCriterio2…`, `TestCriterio4…`, `TestCriterio5…` en `servidor/internal/eventosports/pago_deuna_test.go` |
| 8, 9 | `TestCriterio8…`, `TestCriterio9…` en `servidor/internal/eventosports/pago_local_test.go` |
| 1, 3, 6, 7 | En vivo (abajo); también los revisa `TestCriterio2…` y `TestCriterio5…` |

## Demostración (paso 5 de la guía de turnos)

Con Docker, en la raíz del repositorio y en la rama del pull request:

```powershell
git switch cambio-del-cliente
docker compose up --build
```

En otra terminal de PowerShell, las sesiones (usuarios de la siembra) y dos jugadores nuevos:

```powershell
$api = "http://localhost:8080"
function Entrar($u, $c) { (Invoke-RestMethod -Method Post "$api/login" -ContentType "application/json" -Body (@{usuario=$u; clave=$c} | ConvertTo-Json)).token }
function Registrar($u) { (Invoke-RestMethod -Method Post "$api/registro" -ContentType "application/json" -Body (@{usuario=$u; clave="cancha-2026"; correo="$u@example.com"} | ConvertTo-Json)).token }
$luis = Entrar "luis" "luis-2026"
$julia = Registrar "julia"
$marco = Registrar "marco"
function Con($t) { @{ Authorization = "Bearer $t" } }
```

**Antes de la clase: el pago DeUna vencido.** Julia aparta un cupo del evento 25 (2,50 USD, de luis)
y paga con DeUna; después se le pone una hora de vencimiento pasada en la base:

```powershell
$ij = Invoke-RestMethod -Method Post "$api/eventos/25/inscripciones" -Headers (Con $julia)
$pj = Invoke-RestMethod -Method Post "$api/inscripciones/$($ij.id)/pago-local" -Headers (Con $julia) -ContentType "application/json" -Body '{"medio":"deuna"}'
docker compose exec db psql -U eventosports -d eventosports -c "UPDATE pagos_locales SET vence = now() - interval '1 minute' WHERE id = $($pj.id);"
Invoke-RestMethod "$api/inscripciones/$($ij.id)/pago-local" -Headers (Con $julia)   # estado: vencido
```

**1 · Criterio 1.** Marco paga con DeUna: la respuesta trae la referencia y `por_confirmar`, y la
inscripción sigue `reservada`.

```powershell
$im = Invoke-RestMethod -Method Post "$api/eventos/25/inscripciones" -Headers (Con $marco)
Invoke-RestMethod -Method Post "$api/inscripciones/$($im.id)/pago-local" -Headers (Con $marco) -ContentType "application/json" -Body '{"medio":"deuna"}'
(Invoke-RestMethod "$api/inscripciones/$($im.id)" -Headers (Con $marco)).estado
```

**2 · Criterio 3.** Marco abre el cliente (`cliente/`, `npm run dev`) en «Mis inscripciones» para ver
el aviso. Luis confirma con el número de comprobante; la inscripción queda `confirmada` y al cliente
de Marco le llega el aviso «Pago aprobado» por WebSocket.

```powershell
Invoke-RestMethod -Method Post "$api/inscripciones/$($im.id)/pago-local/confirmacion" -Headers (Con $luis) -ContentType "application/json" -Body '{"comprobante":"DU-889012"}'
(Invoke-RestMethod "$api/inscripciones/$($im.id)" -Headers (Con $marco)).estado
```

**3 · Criterio 6.** Julia paga otra vez la inscripción del pago vencido (con DeUna; con tarjeta
también se puede).

```powershell
Invoke-RestMethod -Method Post "$api/inscripciones/$($ij.id)/pago-local" -Headers (Con $julia) -ContentType "application/json" -Body '{"medio":"deuna"}'
```

**4 · Criterio 7.** El reporte de GraphQL con el medio de pago:

```powershell
Invoke-RestMethod -Method Post "$api/graphql" -Headers (Con $luis) -ContentType "application/json" -Body '{"query":"{ pagosPorMedio { medio pagados monto porConfirmar } }"}' | ConvertTo-Json -Depth 5
```

Uso de IA: hecho en conjunto por Sebastián y Claude Code (Claude Opus 5.5).
