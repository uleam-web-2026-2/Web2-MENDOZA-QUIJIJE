package configuracion

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// TiempoEscritura es el WriteTimeout del servidor: pasado ese tiempo, la
// conexión se corta y el cliente no recibe ningún mensaje.
const TiempoEscritura = 15 * time.Second

type Config struct {
	Puerto, Base, Secreto string
	// Origenes son los front que pueden leer las respuestas (CORS) y abrir el WebSocket.
	Origenes   []string
	CabeceraIP string
	// Migracion es la conexión del dueño de las tablas; solo la usa go run . -migrar.
	Migracion string
	// MigracionCola es la conexión con la que pagos entra a la cola
	// (pagos_cola); solo la usa -migrar, para crear ese usuario con sus permisos.
	MigracionCola string
	Demo          bool
	// Hito 3 · IA. TiempoIA es cuánto se espera al modelo; LimiteIA, cuántas
	// veces por hora puede usar el asistente cada usuario.
	TiempoIA time.Duration
	LimiteIA int
}

func Leer() (Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, err
	}
	puerto := os.Getenv("PUERTO")
	if puerto == "" {
		puerto = os.Getenv("PORT")
	}
	if puerto == "" {
		puerto = "8080"
	}

	var origenesLista []string
	origenes := os.Getenv("ORIGENES_PERMITIDOS")
	if origenes == "" {
		origenes = "http://localhost:5173"
	}
	for _, o := range strings.Split(origenes, ",") {
		if o = strings.TrimSpace(o); o != "" {
			origenesLista = append(origenesLista, o)
		}
	}

	c := Config{
		Puerto:        puerto,
		Base:          os.Getenv("DATABASE_URL"),
		Secreto:       os.Getenv("JWT_SECRET"),
		Origenes:      origenesLista,
		CabeceraIP:    os.Getenv("CABECERA_IP"),
		Migracion:     os.Getenv("MIGRACION_DATABASE_URL"),
		MigracionCola: os.Getenv("MIGRACION_COLA_URL"),
		Demo:          os.Getenv("DEMO_SEED") == "true",
	}
	if c.Base == "" {
		return c, errors.New("falta DATABASE_URL")
	}
	if len(c.Secreto) < 32 {
		return c, errors.New("JWT_SECRET debe tener al menos 32 caracteres")
	}
	// Al modelo se le esperan 5 s menos que el WriteTimeout: si no responde
	// a tiempo, la API todavía alcanza a contestar el 503 con su mensaje.
	c.TiempoIA = TiempoEscritura - 5*time.Second
	// El hito pide 20 usos por hora o menos; si la variable falta, 20.
	c.LimiteIA = 20
	if v := os.Getenv("LIMITE_IA_POR_HORA"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 20 {
			return c, fmt.Errorf("LIMITE_IA_POR_HORA debe ser un entero de 1 a 20, llegó %q", v)
		}
		c.LimiteIA = n
	}
	return c, nil
}
