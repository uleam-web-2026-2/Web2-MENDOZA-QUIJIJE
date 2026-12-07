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
| P5 | No se hizo | | | | | | | | |

Las pruebas las condujo y anotó Evelin el 6 de diciembre de 2026. Se hicieron cuatro de las cinco;
P5 no alcanzó a hacerse antes del cierre. El «No entendía cómo pagar» de P2 está escrito en
«Qué pasó» de la tarea 3 de su hoja, que además marca E5 y «Con ayuda»; a la pregunta de qué fue lo
más difícil respondió «un poco la forma de pago».

## Tabla del SUS

| Persona | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | Puntaje |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| P1 | 5 | 1 | 5 | 1 | 5 | 1 | 5 | 1 | 5 | 5 | 90 |
| P2 | 5 | 4 | 4 | 4 | 3 | 1 | 5 | 1 | 5 | 1 | 77,5 |
| P3 | 5 | 1 | 4 | 1 | 3 | 3 | 5 | 1 | 4 | 1 | 85 |
| P4 | 5 | 4 | 5 | 2 | 4 | 3 | 5 | 1 | 5 | 1 | 82,5 |
| P5 | | | | | | | | | | | — |

Promedio de las cuatro: **83,8**, por encima del 68 de referencia. Los reversos con el SUS no
llevan el número de la persona: el de P2 se reconoce por su respuesta sobre el pago; el de P4 llegó junto
con su hoja; los de P1 y P3 se asignaron por el orden en que llegaron, lo que no cambia el promedio.
En el de P4 la frase 4 tenía dos marcas (2 y 4); Evelin confirmó que vale el 2.

## Tabla de problemas

El texto de «Problema» se copia tal cual de la celda «Dónde se trabó» de al menos una de las
personas de «Lo vieron». Cada commit es posterior a la prueba y toca archivos fuera de `docs/`.

| Problema | Lo vieron | Qué cambiamos | Commit | Antes / después |
| --- | --- | --- | --- | --- |
| No entendía cómo pagar | P2 | En el pago, un botón «Llenar con la tarjeta que sale aprobada» llena tarjeta, vencimiento y CVV, y debajo se leen los tres pasos: llenar la tarjeta, aplicar el cupón y tocar «Pagar» (`cliente/src/pantallas/Pago.jsx`, `cliente/src/textos.js`) | `6a8cb8d` | `capturas/antes_pago.png` / `capturas/despues_pago.png` |

Fue el único problema que vimos: P1, P3 y P4 terminaron las tres tareas sin ayuda y respondieron «nada»
, «no tuvo dificultades» o «no fue confuso». No agregamos cambios que ninguna persona pidió solo para llenar filas.
