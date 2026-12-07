// Tema claro u oscuro: atributo data-theme en <html>, guardado en
// localStorage. El script de index.html lo aplica antes de pintar.
import { useSyncExternalStore } from 'react'

const CLAVE = 'eventosports-tema'
const oyentes = new Set()

const actual = () => document.documentElement.dataset.theme || 'light'

export function cambiarTema() {
  const nuevo = actual() === 'dark' ? 'light' : 'dark'
  document.documentElement.dataset.theme = nuevo
  try {
    localStorage.setItem(CLAVE, nuevo)
  } catch {
    // sin almacenamiento: el tema vale solo para esta visita
  }
  oyentes.forEach((fn) => fn())
}

export function useTema() {
  return useSyncExternalStore((fn) => {
    oyentes.add(fn)
    return () => oyentes.delete(fn)
  }, actual)
}
