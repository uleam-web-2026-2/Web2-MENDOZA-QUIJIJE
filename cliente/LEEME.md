# Cliente web de EventoSports

La aplicación que usa la persona para llegar a la API: buscar eventos deportivos en Manabí, inscribirse, pagar y, si organiza, publicar eventos y ver sus reportes. Es una aplicación web (Vite + React) que se publica como sitio estático en Render.

- **Cliente publicado:** https://eventosports-web.onrender.com
- **API:** https://eventosports.onrender.com
- **Contrato publicado:** https://eventosports-web.onrender.com/api.html (se genera de `docs/openapi.yaml` y `npm run build` lo copia de `docs/api.html`)
- **Aviso de privacidad:** https://eventosports-web.onrender.com/privacidad.html

## Por qué web

Las personas llegan desde una publicación en una red social: con un enlace web abren la app al instante, sin instalar nada, y el mismo enlace sirve en el celular y en la computadora. La analítica de terceros y el cupón de `?ref=` funcionan directamente en la página.

## Cómo correrlo

Necesita Node.js 20.19 o más (lo pide Vite 8).

```bash
cd cliente
npm install
npm run dev        # http://localhost:5173
npm run build      # deja la versión publicable en dist/
```

La dirección de la API va en la variable `VITE_API_URL` (ver `.env.example`). Sin ella usa la API publicada. Para trabajar con la API local, crear `cliente/.env.local` con `VITE_API_URL=http://localhost:8080` (ese archivo no se sube). El origen `http://localhost:5173` ya está permitido en CORS y en el WebSocket.

El plan gratis de Render duerme la API: la primera petición puede tardar un minuto. Al abrir la app se llama `GET /salud` para despertarla, y los textos de carga lo dicen.

## Cómo se publica en Render

Static Site, conectado a este repositorio, rama `despliegue`:

| Campo | Valor |
| --- | --- |
| Root Directory | `cliente` |
| Build Command | `npm ci && npm run build` |
| Publish Directory | `dist` |
| Variables de entorno | `VITE_API_URL=https://eventosports.onrender.com` y `NODE_VERSION=22` |
| Redirects/Rewrites | Source `/*`, Destination `/index.html`, Action **Rewrite** |

Después, en el servicio de la API, `ORIGENES_PERMITIDOS` lleva la dirección del cliente separada por coma de `http://localhost:5173`. Sin eso, CORS y el WebSocket rechazan al cliente publicado.

## Cuentas de ejemplo

| Rol | Usuario | Contraseña |
| --- | --- | --- |
| Jugadora | `ana` | `ana-2026` |
| Jugadora (la que no debe ver lo de ana) | `eva` | `eva-2026` |
| Organizador | `luis` | `luis-2026` |

Pagos con tarjeta de demostración: `4242 4242 4242 4242` se aprueba y `4000 0000 0000 0002` se rechaza. Cupón: `BIENVENIDA10` (10 %, una vez por jugador).

## Pantallas por rol y rutas de la API que usa cada una

| Pantalla | Dirección | Quién | Rutas de la API |
| --- | --- | --- | --- |
| Eventos (inicio) y búsqueda con IA | `/` | todos (la IA, con sesión) | `GET /salud`, `GET /eventos?deporte=&nivel=&ciudad=`, `POST /eventos/interpretar` |
| Detalle del evento | `/eventos/:id` | todos | `GET /eventos/{id}`, `POST /eventos/{id}/inscripciones`, `PATCH /inscripciones/{id}/estado`, `GET /inscripciones/{id}/pago` |
| Iniciar sesión | `/entrar` | público | `POST /login` |
| Crear cuenta | `/registro` | público | `POST /registro` |
| Privacidad | `/privacidad.html` | público | — |
| Mis inscripciones | `/mis-inscripciones` | jugador | `GET /inscripciones`, `GET /inscripciones/{id}/pago`, `PATCH /inscripciones/{id}/estado` |
| Detalle de inscripción | `/inscripciones/:id` | jugador dueño u organizador del evento | `GET /inscripciones/{id}`, `GET /eventos/{id}`, `GET /inscripciones/{id}/pago`, `PATCH /inscripciones/{id}/estado` |
| Pago de prueba | `/inscripciones/:id/pago` | jugador | `GET /inscripciones/{id}`, `GET /eventos/{id}`, `POST /inscripciones/{id}/pago`, `GET /inscripciones/{id}/pago` |
| Mis eventos | `/mis-eventos` | organizador | `GET /eventos` |
| Crear evento | `/eventos/nuevo` | organizador | `GET /sedes`, `POST /eventos` |
| Inscritos del evento | `/eventos/:id/inscritos` | organizador dueño | `GET /eventos/{id}`, `GET /eventos/{id}/inscripciones`, `PATCH /inscripciones/{id}/estado` |
| Reportes | `/reportes` | organizador | `POST /graphql` (consultas en `src/reportes.graphql`) |
| Avisos en vivo | todas, con sesión | jugador y organizador | `GET /ws?token=<token>` (WebSocket) |

## Cómo está hecho

| Archivo | Qué hace |
| --- | --- |
| `src/api.js` | Todas las llamadas a la API, con el token y el manejo del 401 (vuelve a «Iniciar sesión»). |
| `src/sesion.js` | El token en `sessionStorage` y lo que trae: `sub`, `nombre`, `rol` y vencimiento. |
| `src/avisos.jsx` | El WebSocket, con reconexión; muestra cada aviso y avisa a la pantalla para que se actualice sola. |
| `src/llegada.js` | El embudo: guarda `?ref=` y la hora de llegada, y el cupón. El banner del cupón lleva `data-cupon`. |
| `src/textos.js` | Todos los textos de carga, sin datos y error de cada pantalla (van a la hoja del hito). |
| `src/reportes.graphql` | Las dos consultas de la pantalla de reportes. |
| `src/index.css` | El estilo: monocromo (blanco, negro y grises), letra Geist, líneas finas y titulares en dos tiempos. Los colores son variables, así sirven igual en claro y en oscuro. |
| `src/tema.js` | El interruptor de tema claro u oscuro; la elección se guarda en el navegador (`eventosports-tema`). |
| `public/privacidad.html` | El aviso de privacidad, como página estática (abre sin JavaScript). |
| `public/og.png` | La imagen de la tarjeta al compartir (1200×630). |
| `public/fuentes/geist.woff2` | La letra Geist (licencia OFL) para la página de privacidad, que no pasa por Vite. |

`index.html` lleva `og:title`, `og:description` y `og:image`, y la analítica de terceros (Cloudflare Web Analytics, sin cookies).
