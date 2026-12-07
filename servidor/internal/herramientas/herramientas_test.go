package herramientas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventosports/internal/modelo"
	"eventosports/internal/negocio"
	"eventosports/internal/sesion"
)

// memoria cumple negocio.Almacen, Consulta y Operacion sin base de datos.
// Las pruebas del servidor MCP prueban la puerta, no el almacén.
type memoria struct {
	usuarios      map[uint]modelo.Usuario
	sedes         map[uint]modelo.Sede
	eventos       []modelo.Evento
	inscripciones []modelo.Inscripcion
	pagos         []modelo.Pago
}

func (m *memoria) ConContexto(context.Context) negocio.Consulta { return m }
func (m *memoria) Transaccion(_ context.Context, f func(negocio.Operacion) error) error {
	return f(m)
}

func (m *memoria) Eventos(f negocio.Filtro) ([]modelo.Evento, error) {
	var v []modelo.Evento
	for _, e := range m.eventos {
		if (f.Deporte == "" || e.Deporte == f.Deporte) && (f.Nivel == "" || e.Nivel == f.Nivel) &&
			(f.Ciudad == "" || strings.EqualFold(m.sedes[e.SedeID].Ciudad, f.Ciudad)) {
			v = append(v, e)
		}
	}
	return v, nil
}
func (m *memoria) Evento(id uint) (modelo.Evento, error) {
	for _, e := range m.eventos {
		if e.ID == id {
			return e, nil
		}
	}
	return modelo.Evento{}, negocio.ErrNoExiste
}
func (m *memoria) EventoBloqueado(id uint) (modelo.Evento, error) { return m.Evento(id) }
func (m *memoria) Sede(id uint) (modelo.Sede, error) {
	s, ok := m.sedes[id]
	if !ok {
		return s, negocio.ErrNoExiste
	}
	return s, nil
}
// Los reportes del organizador van por GraphQL, no por MCP: aquí no se usan.
func (m *memoria) InscripcionesPorEstado(uint) ([]negocio.ConteoEstado, error) { return nil, nil }
func (m *memoria) EventosMasPedidos(uint, int) ([]negocio.EventoPedido, error) { return nil, nil }
func (m *memoria) Sedes() ([]modelo.Sede, error) {
	var v []modelo.Sede
	for _, s := range m.sedes {
		v = append(v, s)
	}
	return v, nil
}
func (m *memoria) SolicitudesActivas(uint) (int64, error) { return 0, nil }
func (m *memoria) Usuario(id uint) (modelo.Usuario, error) {
	u, ok := m.usuarios[id]
	if !ok {
		return u, negocio.ErrNoExiste
	}
	return u, nil
}
func (m *memoria) Inscripcion(id uint) (modelo.Inscripcion, error) {
	if id == 0 || int(id) > len(m.inscripciones) {
		return modelo.Inscripcion{}, negocio.ErrNoExiste
	}
	return m.inscripciones[id-1], nil
}
func (m *memoria) InscripcionBloqueada(id uint) (modelo.Inscripcion, error) { return m.Inscripcion(id) }
func (m *memoria) Confirmadas(evento uint) (int64, error) {
	var n int64
	for _, i := range m.inscripciones {
		if i.EventoID == evento && i.Estado == "confirmada" {
			n++
		}
	}
	return n, nil
}
func (m *memoria) Activas(evento, jugador uint) (int64, error) {
	var n int64
	for _, i := range m.inscripciones {
		if i.EventoID == evento && i.JugadorID == jugador && i.Estado != "cancelada" {
			n++
		}
	}
	return n, nil
}
func (m *memoria) Inscripciones(evento uint) ([]modelo.Inscripcion, error) {
	var v []modelo.Inscripcion
	for _, i := range m.inscripciones {
		if i.EventoID == evento {
			v = append(v, i)
		}
	}
	return v, nil
}
func (m *memoria) InscripcionesDeJugador(jugador uint) ([]modelo.Inscripcion, error) {
	var v []modelo.Inscripcion
	for k := len(m.inscripciones) - 1; k >= 0; k-- { // de la más nueva a la más vieja
		if m.inscripciones[k].JugadorID == jugador {
			v = append(v, m.inscripciones[k])
		}
	}
	return v, nil
}
func (m *memoria) UltimaInscripcion(evento, jugador uint) (modelo.Inscripcion, error) {
	for k := len(m.inscripciones) - 1; k >= 0; k-- {
		if i := m.inscripciones[k]; i.EventoID == evento && i.JugadorID == jugador {
			return i, nil
		}
	}
	return modelo.Inscripcion{}, negocio.ErrNoExiste
}
func (m *memoria) UltimoPago(inscripcion uint) (modelo.Pago, error) {
	for k := len(m.pagos) - 1; k >= 0; k-- {
		if m.pagos[k].InscripcionID == inscripcion {
			return m.pagos[k], nil
		}
	}
	return modelo.Pago{}, negocio.ErrNoExiste
}
func (m *memoria) CrearEvento(e *modelo.Evento) error {
	e.ID = uint(100 + len(m.eventos))
	m.eventos = append(m.eventos, *e)
	return nil
}
func (m *memoria) CrearInscripcion(i *modelo.Inscripcion) error {
	i.ID = uint(len(m.inscripciones) + 1)
	m.inscripciones = append(m.inscripciones, *i)
	return nil
}
func (m *memoria) CrearPago(p *modelo.Pago) error {
	p.ID = uint(len(m.pagos) + 1)
	m.pagos = append(m.pagos, *p)
	return nil
}
func (m *memoria) VerificarPago(id uint) error {
	m.pagos[id-1].Verificado = true
	return nil
}
func (m *memoria) GuardarEstado(i modelo.Inscripcion) error {
	m.inscripciones[i.ID-1].Estado = i.Estado
	return nil
}

// Los usuarios de ejemplo: ana y eva juegan; luis organiza los eventos 25
// y 26; marta organiza, pero ninguno de esos dos eventos es suyo.
var (
	ana   = sesion.Usuario{ID: 1, Nombre: "ana", Rol: sesion.RolJugador}
	eva   = sesion.Usuario{ID: 2, Nombre: "eva", Rol: sesion.RolJugador}
	luis  = sesion.Usuario{ID: 3, Nombre: "luis", Rol: sesion.RolOrganizador}
	marta = sesion.Usuario{ID: 4, Nombre: "marta", Rol: sesion.RolOrganizador}
)

var tokensDePrueba = sesion.NuevosTokens("secreto-de-las-pruebas-mcp-eventosports")

// servidorMCP levanta /mcp con los datos de ejemplo: la inscripción 1 es
// de ana en el fútbol (pago por verificar) y la 2, de eva en el pádel.
func servidorMCP(t *testing.T) (string, *memoria) {
	t.Helper()
	inicio := time.Now().Add(30 * 24 * time.Hour)
	m := &memoria{
		usuarios: map[uint]modelo.Usuario{},
		sedes:    map[uint]modelo.Sede{3: {ID: 3, Nombre: "Cancha El Palmar", Ciudad: "Manta"}},
		eventos: []modelo.Evento{
			{ID: 25, Titulo: "Futbol de demostracion", Deporte: "futbol", Nivel: "casual", Inicio: inicio, Cupos: 14, Precio: 2.5, OrganizadorID: luis.ID, SedeID: 3},
			{ID: 26, Titulo: "Padel gratuito de demostracion", Deporte: "padel", Nivel: "amateur", Inicio: inicio, Cupos: 8, OrganizadorID: luis.ID, SedeID: 3},
		},
		inscripciones: []modelo.Inscripcion{
			{ID: 1, EventoID: 25, JugadorID: ana.ID, Estado: "pago_por_verificar"},
			{ID: 2, EventoID: 26, JugadorID: eva.ID, Estado: "reservada"},
		},
		pagos: []modelo.Pago{{ID: 1, InscripcionID: 1, Monto: 2.5, Banco: "Pichincha", Referencia: "DEMO-1"}},
	}
	for _, u := range []sesion.Usuario{ana, eva, luis, marta} {
		m.usuarios[u.ID] = modelo.Usuario{ID: u.ID, Nombre: u.Nombre, Rol: u.Rol}
	}
	srv := httptest.NewServer(Manejador(Nuevo(&negocio.Servicio{Almacen: m}), tokensDePrueba))
	t.Cleanup(srv.Close)
	return srv.URL + "/mcp", m
}

func token(t *testing.T, u sesion.Usuario) string {
	t.Helper()
	tk, err := tokensDePrueba.Emitir(u)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// conBearer agrega la cabecera a cada petición, como el programa del hito.
type conBearer struct{ token string }

func (c conBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

// conectar abre una sesión con el cliente del SDK oficial. Con bearer, el
// token va en la cabecera; si no, en la dirección (?token=).
func conectar(t *testing.T, url, tk string, bearer bool) (*mcp.ClientSession, error) {
	t.Helper()
	transporte := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if bearer {
		transporte.HTTPClient = &http.Client{Transport: conBearer{tk}}
	} else if tk != "" {
		transporte.Endpoint += "?token=" + tk
	}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	s, err := cliente.Connect(context.Background(), transporte, nil)
	if err == nil {
		t.Cleanup(func() { s.Close() })
	}
	return s, err
}

func conectado(t *testing.T, url string, u sesion.Usuario, bearer bool) *mcp.ClientSession {
	t.Helper()
	s, err := conectar(t, url, token(t, u), bearer)
	if err != nil {
		t.Fatalf("%s no pudo conectarse: %v", u.Nombre, err)
	}
	return s
}

func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nombre, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := servidorMCP(t)
	s := conectado(t, url, ana, true)
	lista, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista.Tools) != 6 {
		t.Fatalf("se esperaban 6 herramientas y hay %d", len(lista.Tools))
	}
	for _, h := range lista.Tools {
		esquema, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(esquema), `"properties"`) {
			t.Errorf("%s: sin descripción o sin parámetros: %s", h.Name, esquema)
		}
	}
}

func TestBuscarEventosConFiltro(t *testing.T) {
	url, _ := servidorMCP(t)
	s := conectado(t, url, eva, true)
	res := llamar(t, s, "buscar_eventos", map[string]any{"deporte": "padel", "ciudad": "manta"})
	if res.IsError || !strings.Contains(texto(res), `"id":26`) || strings.Contains(texto(res), `"id":25`) {
		t.Fatalf("buscar pádel en Manta devolvió: %s", texto(res))
	}
	if res := llamar(t, s, "buscar_eventos", map[string]any{"deporte": "ajedrez"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("un deporte fuera de la lista tenía que dar 422: %s", texto(res))
	}
}

func TestCadaQuienVeSoloLoSuyo(t *testing.T) {
	url, _ := servidorMCP(t)
	for _, bearer := range []bool{true, false} { // con la cabecera y con ?token=
		s := conectado(t, url, eva, bearer)
		res := llamar(t, s, "mis_inscripciones", map[string]any{})
		if res.IsError || !strings.Contains(texto(res), `"evento_id":26`) || strings.Contains(texto(res), `"evento_id":25`) {
			t.Fatalf("bearer=%v, eva ve: %s", bearer, texto(res))
		}
		// La lista de inscritos del fútbol es solo para su organizador.
		if res := llamar(t, s, "inscritos_de_mi_evento", map[string]any{"evento_id": 25}); !res.IsError || !strings.HasPrefix(texto(res), "403") {
			t.Fatalf("bearer=%v, eva vio los inscritos de un evento: %s", bearer, texto(res))
		}
	}
	// marta organiza, pero el evento 25 es de luis.
	if res := llamar(t, conectado(t, url, marta, true), "inscritos_de_mi_evento", map[string]any{"evento_id": 25}); !res.IsError || !strings.HasPrefix(texto(res), "403") {
		t.Fatalf("marta vio los inscritos del evento de luis: %s", texto(res))
	}
	res := llamar(t, conectado(t, url, luis, false), "inscritos_de_mi_evento", map[string]any{"evento_id": 25})
	if res.IsError || !strings.Contains(texto(res), `"jugador":"ana"`) {
		t.Fatalf("luis no ve a ana en su evento: %s", texto(res))
	}
}

func TestSinTokenSeRechaza(t *testing.T) {
	url, _ := servidorMCP(t)
	if _, err := conectar(t, url, "", false); err == nil {
		t.Fatal("sin token se conectó")
	}
	if _, err := conectar(t, url, "token-inventado", true); err == nil {
		t.Fatal("con un token inventado se conectó")
	}
	// Con curl, como el paso 2.5 de la guía: sin token, 401.
	pedido, _ := http.NewRequest("POST", url, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	pedido.Header.Set("Content-Type", "application/json")
	pedido.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := http.DefaultClient.Do(pedido)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sin token se esperaba 401 y llegó %d", resp.StatusCode)
	}
}

func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, m := servidorMCP(t)
	// ana no puede confirmar su propio pago: eso lo hace el organizador.
	res := llamar(t, conectado(t, url, ana, true), "cambiar_estado", map[string]any{"id": 1, "estado": "confirmada"})
	if !res.IsError || !strings.HasPrefix(texto(res), "403") || m.inscripciones[0].Estado != "pago_por_verificar" {
		t.Fatalf("ana: %s · la inscripción quedó %s", texto(res), m.inscripciones[0].Estado)
	}
	// Un organizador no se inscribe.
	if res := llamar(t, conectado(t, url, luis, true), "inscribirme", map[string]any{"evento_id": 26}); !res.IsError || !strings.HasPrefix(texto(res), "403") || len(m.inscripciones) != 2 {
		t.Fatalf("luis se inscribió: %s", texto(res))
	}
	luisMCP := conectado(t, url, luis, false)
	if res := llamar(t, luisMCP, "cambiar_estado", map[string]any{"id": 1, "estado": "confirmada"}); res.IsError || m.inscripciones[0].Estado != "confirmada" {
		t.Fatalf("luis no pudo confirmar el pago de ana: %s", texto(res))
	}
	// La misma máquina de estados que la API: de confirmada no se vuelve a reservada.
	if res := llamar(t, luisMCP, "cambiar_estado", map[string]any{"id": 1, "estado": "reservada"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("luis, transición prohibida: %s", texto(res))
	}
}

func TestInscribirmeYVerloEnMisInscripciones(t *testing.T) {
	url, m := servidorMCP(t)
	s := conectado(t, url, ana, true)
	res := llamar(t, s, "inscribirme", map[string]any{"evento_id": 26})
	if res.IsError || len(m.inscripciones) != 3 || m.inscripciones[2].JugadorID != ana.ID {
		t.Fatalf("ana no quedó inscrita en el pádel: %s", texto(res))
	}
	// Otra vez al mismo evento: 409, como en la API.
	if res := llamar(t, s, "inscribirme", map[string]any{"evento_id": 26}); !res.IsError || !strings.HasPrefix(texto(res), "409") {
		t.Fatalf("ana se inscribió dos veces: %s", texto(res))
	}
	res = llamar(t, s, "mis_inscripciones", map[string]any{"estado": "reservada"})
	if res.IsError || !strings.Contains(texto(res), `"evento":"Padel gratuito de demostracion"`) || strings.Contains(texto(res), `"evento_id":25`) {
		t.Fatalf("mis_inscripciones de ana, solo reservadas: %s", texto(res))
	}
	res = llamar(t, s, "ver_evento", map[string]any{"evento_id": 26})
	if res.IsError || !strings.Contains(texto(res), `"mi_inscripcion"`) || !strings.Contains(texto(res), `"cupos_libres":8`) {
		t.Fatalf("ver_evento no trae la inscripción de ana: %s", texto(res))
	}
	if res := llamar(t, s, "ver_evento", map[string]any{"evento_id": 999}); !res.IsError || !strings.HasPrefix(texto(res), "404") {
		t.Fatalf("un evento que no existe tenía que dar 404: %s", texto(res))
	}
}
