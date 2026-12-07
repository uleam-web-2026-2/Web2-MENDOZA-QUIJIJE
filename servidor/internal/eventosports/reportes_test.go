package eventosports

// Hito 3 · reportes por GraphQL (4.4): sin token se rechaza, con el rol
// equivocado se rechaza, cada organizador ve solo sus eventos y una
// consulta anidada a propósito no pasa del límite de profundidad.

import (
	"encoding/json"
	"eventosports/internal/datos"
	"eventosports/internal/negocio"
	"eventosports/internal/reportes"
	"eventosports/internal/sesion"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func servidorConReportes(db *gorm.DB) http.Handler {
	s := &negocio.Servicio{Almacen: &datos.AlmacenGORM{DB: db}}
	r := chi.NewRouter()
	(&Manejador{Servicio: s, Sesion: &sesion.Manejador{DB: db, Tokens: tokensDePrueba}, Reportes: reportes.Manejador(s)}).Rutas(r, tokensDePrueba)
	return r
}

func consulta(texto string) string {
	b, _ := json.Marshal(map[string]string{"query": texto})
	return string(b)
}

type respuestaGraphQL struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

const consultaReportes = `{
  inscripcionesPorEstado { estado cantidad }
  eventosMasPedidos(limite: 5) { id titulo cupos inscritos confirmadas ocupacion porEstado { estado cantidad } }
}`

func TestReportesPorGraphQL(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorConReportes(db)
	esperar(t, llamar(h, "POST", "/graphql", consulta(consultaReportes), ""), 401)
	ana := login(t, h, "ana", "ana-2026")
	esperar(t, llamar(h, "POST", "/graphql", consulta(consultaReportes), ana), 403)

	crearReserva(t, h, 25, ana)
	crearReserva(t, h, 26, login(t, h, "eva", "eva-2026"))
	crearReserva(t, h, 25, login(t, h, "eva", "eva-2026"))
	r := llamar(h, "POST", "/graphql", consulta(consultaReportes), login(t, h, "luis", "luis-2026"))
	esperar(t, r, 200)
	var g struct {
		Data struct {
			InscripcionesPorEstado []struct {
				Estado   string
				Cantidad int
			}
			EventosMasPedidos []struct {
				ID        string
				Inscritos int
				Cupos     int
				Ocupacion float64
				PorEstado []struct {
					Estado   string
					Cantidad int
				}
			}
		}
		Errors []any
	}
	if err := json.Unmarshal(r.Body.Bytes(), &g); err != nil || len(g.Errors) > 0 {
		t.Fatalf("respuesta: %s", r.Body.String())
	}
	if len(g.Data.InscripcionesPorEstado) != 1 || g.Data.InscripcionesPorEstado[0] != (struct {
		Estado   string
		Cantidad int
	}{"reservada", 3}) {
		t.Fatalf("por estado: %s", r.Body.String())
	}
	mas := g.Data.EventosMasPedidos
	if len(mas) != 2 || mas[0].ID != "25" || mas[0].Inscritos != 2 || mas[1].Inscritos != 1 || len(mas[0].PorEstado) != 1 {
		t.Fatalf("más pedidos: %s", r.Body.String())
	}
	if want := float64(2) / float64(mas[0].Cupos); mas[0].Ocupacion != want {
		t.Fatalf("ocupación %v, esperaba %v", mas[0].Ocupacion, want)
	}

	// Otro organizador no ve los eventos de luis: sus reportes salen vacíos.
	reg := llamar(h, "POST", "/registro", `{"usuario":"otra_org","clave":"canchas-2026","correo":"otra@example.com","rol":"organizador"}`, "")
	esperar(t, reg, 201)
	var otra struct{ Token string }
	json.Unmarshal(reg.Body.Bytes(), &otra)
	r = llamar(h, "POST", "/graphql", consulta(consultaReportes), otra.Token)
	esperar(t, r, 200)
	if !strings.Contains(r.Body.String(), `"inscripcionesPorEstado":[]`) || !strings.Contains(r.Body.String(), `"eventosMasPedidos":[]`) {
		t.Fatalf("otra organizadora vio datos ajenos: %s", r.Body.String())
	}

	// Un límite fuera de 1..20 se rechaza con errors y sin datos.
	r = llamar(h, "POST", "/graphql", consulta(`{ eventosMasPedidos(limite: 1000) { id } }`), otra.Token)
	var mal respuestaGraphQL
	json.Unmarshal(r.Body.Bytes(), &mal)
	if len(mal.Errors) == 0 || (len(mal.Data) > 0 && string(mal.Data) != "null") {
		t.Fatalf("límite 1000: %s", r.Body.String())
	}
}

// Una consulta anidada a propósito (aquí, con la introspección, que sí
// permite anidar) se rechaza con errors y sin datos: el límite es 8.
func TestConsultaMuyProfundaSeRechaza(t *testing.T) {
	db := baseDePrueba(t)
	h := servidorConReportes(db)
	luis := login(t, h, "luis", "luis-2026")
	profunda := "{ __schema { types { fields { type { ofType { ofType { ofType { ofType { ofType { name } } } } } } } } } }"
	r := llamar(h, "POST", "/graphql", consulta(profunda), luis)
	var g respuestaGraphQL
	json.Unmarshal(r.Body.Bytes(), &g)
	if len(g.Errors) == 0 || (len(g.Data) > 0 && string(g.Data) != "null") {
		t.Fatalf("la consulta de profundidad 10 tenía que rechazarse: %s", r.Body.String())
	}
	if !strings.Contains(strings.ToLower(g.Errors[0].Message), "depth") {
		t.Errorf("el error debía hablar de la profundidad: %s", g.Errors[0].Message)
	}
	// Una de profundidad 8 todavía pasa.
	ocho := "{ __schema { types { fields { type { ofType { ofType { name } } } } } } }"
	r = llamar(h, "POST", "/graphql", consulta(ocho), luis)
	g = respuestaGraphQL{}
	json.Unmarshal(r.Body.Bytes(), &g)
	if len(g.Errors) > 0 {
		t.Fatalf("profundidad %d tenía que pasar: %s", reportes.ProfundidadMaxima, r.Body.String())
	}
}

// docs/esquema.graphql es la copia que lee el docente: tiene que ser la
// misma que usa el servidor.
func TestEsquemaDeDocsEsElDelServidor(t *testing.T) {
	b, err := os.ReadFile("../../../docs/esquema.graphql")
	if err != nil {
		t.Fatal(err)
	}
	normal := func(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
	if normal(string(b)) != normal(reportes.Esquema) {
		t.Fatal("docs/esquema.graphql no es igual a servidor/internal/reportes/esquema.graphql")
	}
}
