-- Hito 3 · embudo (parte 8 de la hoja). Se corre en el SQL Editor de Neon.
--
-- La tabla embudo tiene una fila por usuario registrado: el origen (el ?ref=
-- del enlace; "directo" si entró sin él, "otro" si el código no era válido),
-- cuándo llegó por el enlace, cuándo se registró y cuándo completó la
-- operación con el cupón. Quien llegó y no se registró no está aquí: esas
-- visitas las cuenta la analítica web, que es la fuente que no controlamos.
--
-- Cambien las dos fechas: la de la publicación (parte 8) y la del cierre.
-- Hora de Ecuador (-05). Se deja fuera el origen "prueba": es la cuenta que
-- creó la prueba de punta a punta en Render (docs/despliegue.md), no una
-- persona que llegó por un enlace.

-- 1. Por origen: registrados, completaron con el cupón y tiempo entre el
--    registro y la operación.
SELECT origen,
       count(*)                                         AS registrados,
       count(completo_con_cupon)                        AS completaron_con_cupon,
       min(llego)                                       AS primera_llegada,
       max(registrado)                                  AS ultimo_registro,
       avg(completo_con_cupon - registrado)             AS tiempo_medio_registro_a_operacion
FROM embudo
WHERE llego >= TIMESTAMPTZ '2026-12-06 00:00:00-05'
  AND llego <  TIMESTAMPTZ '2026-12-08 00:00:00-05'
  AND origen <> 'prueba'
GROUP BY origen
ORDER BY registrados DESC;

-- 2. Por día y origen, para compararlo con las visitas por día de la analítica.
SELECT (llego AT TIME ZONE 'America/Guayaquil')::date AS dia,
       origen,
       count(*)                  AS registrados,
       count(completo_con_cupon) AS completaron_con_cupon
FROM embudo
WHERE llego >= TIMESTAMPTZ '2026-12-06 00:00:00-05'
  AND llego <  TIMESTAMPTZ '2026-12-08 00:00:00-05'
  AND origen <> 'prueba'
GROUP BY dia, origen
ORDER BY dia, origen;
