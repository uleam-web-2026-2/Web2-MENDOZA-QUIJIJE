// Los tres momentos de una pantalla: cargando, listo (con o sin datos) y error.
import { useCallback, useEffect, useRef, useState } from 'react'

export function useCarga(cargar, deps = []) {
  const [estado, setEstado] = useState({ fase: 'cargando', datos: null, error: null })
  const vuelta = useRef(0)

  // eslint-disable-next-line react-hooks/exhaustive-deps
  const ejecutar = useCallback(async (silencioso) => {
    const n = ++vuelta.current
    if (!silencioso) setEstado((e) => ({ ...e, fase: 'cargando', error: null }))
    try {
      const datos = await cargar()
      if (n === vuelta.current) setEstado({ fase: 'listo', datos, error: null })
    } catch (error) {
      if (n !== vuelta.current) return
      // Al refrescar en silencio (por un aviso), un fallo no borra lo que ya se ve.
      setEstado((e) => (silencioso && e.fase === 'listo' ? e : { fase: 'error', datos: null, error }))
    }
  }, deps)

  useEffect(() => {
    ejecutar(false)
  }, [ejecutar])

  return {
    ...estado,
    recargar: () => ejecutar(false),
    refrescar: () => ejecutar(true),
    poner: (datos) => setEstado({ fase: 'listo', datos, error: null }),
  }
}
