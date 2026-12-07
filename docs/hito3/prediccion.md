# Predicción · criterios 8 y 9 del cambio del cliente

Escrita antes de tocar código, en la rama `cambio-del-cliente`. Son los archivos que creemos que vamos
a tocar para el **criterio 8** (pago en efectivo en el local: lo confirma el organizador sin
comprobante y se vence a las 2 horas) y el **criterio 9** (si se cancela la inscripción con el pago
por confirmar, ese pago se anula y una confirmación posterior responde 409).

La idea: un pago «por confirmar» nuevo, guardado en la API principal (no en `pagos/`), con su medio,
su referencia, su fecha de vencimiento y su estado (`por_confirmar`, `confirmado`, `vencido`,
`anulado`). La inscripción sigue `reservada` hasta que el organizador confirma; ahí pasa a
`confirmada`, como con tarjeta. El vencimiento se calcula con el reloj del servicio
(`Servicio.Ahora`), así la prueba lo comprueba moviendo el reloj, sin esperar 2 horas.

| Archivo | Por qué |
| --- | --- |
| `servidor/internal/modelo/modelos.go` | El struct del pago por confirmar (`PagoLocal`, tabla `pagos_locales`): inscripción, medio, referencia, monto, comprobante, estado, vence. |
| `servidor/internal/negocio/pagos_locales.go` (nuevo) | Las reglas: crear el pago en efectivo (solo el jugador dueño, inscripción reservada, sin otro pago activo), confirmarlo (solo el organizador del evento, 409 si está vencido o anulado), vencer a las 2 horas y anular. |
| `servidor/internal/negocio/pagos.go` | El pago con tarjeta no debe aceptarse si hay un pago en efectivo por confirmar; y la interfaz de la transacción gana las operaciones del pago por confirmar. |
| `servidor/internal/negocio/servicio.go` | `CambiarEstado`: al cancelar una inscripción, anular su pago por confirmar (efectivo o tarjeta pendiente) en la misma transacción. |
| `servidor/internal/datos/almacen_gorm.go` | Las consultas: guardar, leer bloqueado, buscar el último pago por confirmar, contar los activos y anular. |
| `servidor/internal/datos/base.go` | `AutoMigrate` de la tabla nueva. |
| `servidor/internal/datos/permisos.go` | Los permisos del usuario de la API sobre `pagos_locales` y su secuencia. |
| `servidor/internal/eventosports/pagos.go` | Los manejadores HTTP: crear, ver y confirmar el pago por confirmar. |
| `servidor/internal/eventosports/rutas.go` | Las rutas nuevas con su rol: el jugador crea, el organizador confirma (el jugador recibe 403). |
| `servidor/internal/eventosports/pago_local_test.go` (nuevo) | `TestCriterio8…` y `TestCriterio9…` contra PostgreSQL, como las pruebas de pagos que ya existen. |

Fuera de la cuenta: `docs/openapi.yaml` (el contrato), que también se actualiza.

No se toca `pagos/` ni ninguna prueba `_test.go` que ya existía.

Uso de IA: hecho en conjunto por Sebastián y Claude Code (Claude Opus 5.5), leyendo el código actual
del servicio, el almacén y las rutas.
