# Pruebas con usuarios · resultados

Formato del anexo B. Las personas van como P1 a P5. Guion: `guion.md`. Las capturas del antes y del
después están en `capturas/`.

## Tabla de resultados

| Persona | Fecha | Perfil | Consentimiento | No es del curso | Tarea 1 | Tarea 2 | Tarea 3 | Dónde se trabó | SUS |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| P1 | 6-dic-2026, 21:00–21:08 | Fútbol, 19 años | Sí; acepta grabar | Sí | Sí, 0:36 | Sí, 0:05 | Sí, 0:18 | No se trabó | 90 |
| P2 | 6-dic-2026, 21:10–21:20 | Fútbol, 20 años | Sí; acepta grabar | Sí | Sí, 0:40 | Sí, 0:08 | Con ayuda, 0:25 (E5) | No entendía cómo pagar | 77,5 |
| P3 | 6-dic-2026, 21:25–21:38 | Fútbol, 20 años | Sí; acepta grabar | Sí | Sí, 0:38 | Sí, 0:09 | Sí, 0:20 | No se trabó | 85 |
| P4 | 6-dic-2026, 21:40–21:47 | Fútbol, 19 años | Sí; acepta grabar | Sí | Sí, 0:35 | Sí, 0:10 | Sí, 0:15 | No se trabó | 82,5 |
| P5 | 6-dic-2026, 21:50–22:03 | Fútbol, 21 años | Sí; acepta grabar | Sí | Sí, 0:20 | Sí, 0:15 | No, 0:50 (E5) | No pudo confirmar pago | 95 |

Las pruebas las condujo y anotó Evelin el 6 de diciembre de 2026. Se hicieron las cinco. El «No entendía cómo pagar» de P2 está escrito en
«Qué pasó» de la tarea 3 de su hoja, que además marca E5 y «Con ayuda»; a la pregunta de qué fue lo
más difícil respondió «un poco la forma de pago». El «No pudo confirmar pago» de P5 también está en
«Qué pasó» de la tarea 3; su hoja marca E5 y «No», y lo más difícil para P5 fue «confirmar pago».

## Tabla del SUS

| Persona | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | Puntaje |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| P1 | 5 | 1 | 5 | 1 | 5 | 1 | 5 | 1 | 5 | 5 | 90 |
| P2 | 5 | 4 | 4 | 4 | 3 | 1 | 5 | 1 | 5 | 1 | 77,5 |
| P3 | 5 | 1 | 4 | 1 | 3 | 3 | 5 | 1 | 4 | 1 | 85 |
| P4 | 5 | 4 | 5 | 2 | 4 | 3 | 5 | 1 | 5 | 1 | 82,5 |
| P5 | 5 | 1 | 5 | 1 | 5 | 1 | 5 | 1 | 5 | 3 | 95 |

Promedio de las cinco: **86**, por encima del 68 de referencia. Los reversos con el SUS no
llevan el número de la persona: el de P2 se reconoce por su respuesta sobre el pago; los de P4 y P5
llegaron junto con su hoja; los de P1 y P3 se asignaron por el orden en que llegaron, lo que no cambia el promedio.
En el de P4 la frase 4 tenía dos marcas (2 y 4); Evelin confirmó que vale el 2.

## Tabla de problemas

El texto de «Problema» se copia tal cual de la celda «Dónde se trabó» de al menos una de las
personas de «Lo vieron». Cada commit es posterior a la prueba y toca archivos fuera de `docs/`.

| Problema | Lo vieron | Qué cambiamos | Commit | Antes / después |
| --- | --- | --- | --- | --- |
| No entendía cómo pagar | P2 | En el pago, un botón «Llenar con la tarjeta que sale aprobada» llena tarjeta, vencimiento y CVV, y debajo se leen los tres pasos: llenar la tarjeta, aplicar el cupón y tocar «Pagar» (`cliente/src/pantallas/Pago.jsx`, `cliente/src/textos.js`) | `6a8cb8d` | `capturas/antes_pago.png` / `capturas/despues_pago.png` |

| No pudo confirmar pago | P5 | Mientras el pago está pendiente aparece el botón «Revisar si ya se confirmó», que vuelve a consultar el pago sin esperar los 5 s; el pago aprobado dice «Tu inscripción quedó «Confirmada»», con la palabra que la persona buscaba (`cliente/src/componentes/EstadoPago.jsx`, `Pago.jsx`, `Inscripcion.jsx`, `textos.js`) | `1cdba12` | `capturas/antes_confirmar.png` / `capturas/despues_confirmar.png` |

Fueron los dos problemas que vimos, los dos en la tarea 3. P1, P3 y P4 terminaron las tres tareas sin
ayuda y respondieron «nada», «no tuvo dificultades» o «no fue confuso». No agregamos un tercer cambio
que ninguna persona pidió solo para llenar la fila.
