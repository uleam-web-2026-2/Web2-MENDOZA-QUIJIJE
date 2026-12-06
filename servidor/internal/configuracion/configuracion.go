package configuracion

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Puerto, Base, Secreto string
	// Origenes son los front que pueden leer las respuestas (CORS) y abrir el WebSocket.
	Origenes   []string
	CabeceraIP string
	// Migracion es la conexión del dueño de las tablas; solo la usa go run . -migrar.
	Migracion string
	Demo      bool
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
		Puerto:     puerto,
		Base:       os.Getenv("DATABASE_URL"),
		Secreto:    os.Getenv("JWT_SECRET"),
		Origenes:   origenesLista,
		CabeceraIP: os.Getenv("CABECERA_IP"),
		Migracion:  os.Getenv("MIGRACION_DATABASE_URL"),
		Demo:       os.Getenv("DEMO_SEED") == "true",
	}
	if c.Base == "" {
		return c, errors.New("falta DATABASE_URL")
	}
	if len(c.Secreto) < 32 {
		return c, errors.New("JWT_SECRET debe tener al menos 32 caracteres")
	}
	return c, nil
}
