import { StrictMode, Suspense, lazy, useEffect } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Link, Route, Routes } from 'react-router'
import '@fontsource-variable/geist'
import '@fontsource-variable/geist-mono'
import './index.css'
import { api } from './api'
import { guardarLlegada } from './llegada'
import { ProveedorAvisos } from './avisos'
import { Marco } from './componentes/Marco'
import { SoloRol } from './componentes/Piezas'
import { Cargando, Vacio } from './componentes/Momentos'
import { textos } from './textos'
import Eventos from './pantallas/Eventos'
import Evento from './pantallas/Evento'
import Entrar from './pantallas/Entrar'
import Registro from './pantallas/Registro'
import MisInscripciones from './pantallas/MisInscripciones'
import Inscripcion from './pantallas/Inscripcion'
import Pago from './pantallas/Pago'
import MisEventos from './pantallas/MisEventos'
import CrearEvento from './pantallas/CrearEvento'
import Inscritos from './pantallas/Inscritos'
// Reportes trae la librería de gráficos: se carga solo al abrir esa pantalla.
const Reportes = lazy(() => import('./pantallas/Reportes'))

// Quien llega con ?ref=… queda guardado antes de dibujar nada.
guardarLlegada()

function Privacidad() {
  // El aviso es una página estática (abre sin JavaScript): public/privacidad.html
  useEffect(() => {
    window.location.replace('/privacidad.html')
  }, [])
  return null
}

function NoEncontrada() {
  return (
    <Vacio texto={textos.general.noEncontrada}>
      <Link to="/" className="boton-principal">
        Ver los eventos
      </Link>
    </Vacio>
  )
}

function App() {
  // El plan gratis de Render duerme la API: se despierta apenas se abre la app.
  useEffect(() => {
    api.salud().catch(() => {})
  }, [])

  return (
    <Routes>
      <Route element={<Marco />}>
        <Route index element={<Eventos />} />
        <Route path="eventos/nuevo" element={<SoloRol rol="organizador"><CrearEvento /></SoloRol>} />
        <Route path="eventos/:id" element={<Evento />} />
        <Route path="eventos/:id/inscritos" element={<SoloRol rol="organizador"><Inscritos /></SoloRol>} />
        <Route path="entrar" element={<Entrar />} />
        <Route path="registro" element={<Registro />} />
        <Route path="privacidad" element={<Privacidad />} />
        <Route path="mis-inscripciones" element={<SoloRol rol="jugador"><MisInscripciones /></SoloRol>} />
        <Route path="inscripciones/:id" element={<Inscripcion />} />
        <Route path="inscripciones/:id/pago" element={<SoloRol rol="jugador"><Pago /></SoloRol>} />
        <Route path="mis-eventos" element={<SoloRol rol="organizador"><MisEventos /></SoloRol>} />
        <Route path="reportes" element={<SoloRol rol="organizador"><Suspense fallback={<Cargando texto={textos.reportes.cargando} filas={2} />}><Reportes /></Suspense></SoloRol>} />
        <Route path="*" element={<NoEncontrada />} />
      </Route>
    </Routes>
  )
}

createRoot(document.getElementById('raiz')).render(
  <StrictMode>
    <BrowserRouter>
      <ProveedorAvisos>
        <App />
      </ProveedorAvisos>
    </BrowserRouter>
  </StrictMode>,
)
