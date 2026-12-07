// Package asistente es la función del negocio que usa un modelo: convierte
// una frase («fútbol casual el sábado en Manta») en un filtro de búsqueda
// sugerido (deporte, nivel, categoría, ciudad, fecha), que la persona revisa antes de
// buscar. Adaptado del paso 1.1 de la guía 2: allí era una reserva de cancha.
//
// No sabe qué proveedor hay detrás: habla con la interfaz Modelo.
package asistente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"eventosports/internal/negocio"
)

// Modelo es lo único que el negocio sabe de la IA: recibe las
// instrucciones y el texto, y devuelve el texto que respondió.
// Cada proveedor (Gemini, Groq) es un adaptador que la cumple.
type Modelo interface {
	Completar(ctx context.Context, instrucciones, texto string) (string, error)
}

var (
	ErrNoEntendio    = errors.New("no se entendió la frase")
	ErrNoDisponible  = errors.New("el asistente no está disponible")
	ErrFraseInvalida = errors.New("la frase está vacía o es muy larga")
)

// Ecuador continental: UTC-5, sin horario de verano. Fija, porque la
// imagen distroless no trae la base de zonas horarias.
var hora = time.FixedZone("Ecuador", -5*60*60)

// Sugerencia es el filtro que la persona ve en el buscador, para confirmar.
// Un campo vacío no filtra.
type Sugerencia struct {
	Deporte string `json:"deporte"`
	Nivel   string `json:"nivel"`
	Genero  string `json:"genero"` // masculino | femenino | mixto
	Ciudad  string `json:"ciudad"`
	Fecha   string `json:"fecha"` // 2006-01-02, hora de Ecuador
}

type Asistente struct {
	modelo Modelo
	espera time.Duration // cuánto se espera al modelo, como máximo
}

func Nuevo(m Modelo, espera time.Duration) *Asistente {
	return &Asistente{modelo: m, espera: espera}
}

// Interpretar pide al modelo el filtro que describe la frase. ahora es la
// hora de la petición: el modelo tiene que saber qué día es «el sábado».
func (a *Asistente) Interpretar(ctx context.Context, frase string, ahora time.Time) (Sugerencia, error) {
	frase = strings.TrimSpace(frase)
	if frase == "" || len([]rune(frase)) > 300 {
		return Sugerencia{}, ErrFraseInvalida
	}
	// El tiempo límite: si el modelo tarda más, se corta y se responde igual.
	ctx, cancelar := context.WithTimeout(ctx, a.espera)
	defer cancelar()
	// Al modelo va solo la frase: ni el nombre ni el correo de la persona.
	texto, err := a.modelo.Completar(ctx, instrucciones(ahora.In(hora)), frase)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return leer(texto, frase, ahora)
}

func instrucciones(ahora time.Time) string {
	var b strings.Builder
	b.WriteString("Eres el asistente de EventoSports, una app de eventos deportivos en Ecuador. ")
	b.WriteString("Convierte la frase de la persona en un filtro para buscar eventos.\n")
	fmt.Fprintf(&b, "Ahora es %s %s (hora de Ecuador).\n", dias[ahora.Weekday()], ahora.Format("2006-01-02 15:04"))
	// Los próximos 7 días con su fecha: así «el sábado» no depende de que el
	// modelo sepa contar días (con Groq, «el sábado» salió miércoles).
	b.WriteString("Próximos días:")
	for i := 1; i <= 7; i++ {
		d := ahora.AddDate(0, 0, i)
		fmt.Fprintf(&b, " %s %s;", dias[d.Weekday()], d.Format("2006-01-02"))
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "Deportes: %s.\nNiveles: %s.\nCategorías: %s.\n", strings.Join(negocio.Deportes(), ", "), strings.Join(negocio.Niveles(), ", "), strings.Join(negocio.Generos(), ", "))
	b.WriteString(`Responde solo un objeto JSON con estas claves:
"entendido": true si la frase busca un evento deportivo, false si no;
"deporte": uno de la lista de deportes, o "" si la frase no lo dice;
"nivel": uno de la lista de niveles, o "" si la frase no lo dice;
"genero": una de la lista de categorías (masculino si dice hombres, femenino si dice mujeres, mixto si dice mixto), o "" si la frase no lo dice;
"ciudad": la ciudad tal como está escrita en la frase, o "" si no la dice;
"fecha": el día, con el formato 2006-01-02, o "" si la frase no lo dice.`)
	return b.String()
}

var dias = [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

// leer revisa lo que respondió el modelo. Lo que dice el modelo no se cree
// sin revisar: puede inventar un deporte que no existe, una fecha pasada o
// una ciudad que la persona no escribió.
func leer(texto, frase string, ahora time.Time) (Sugerencia, error) {
	// Algunos modelos envuelven el JSON en ```json … ```: se toma lo de adentro.
	if i, j := strings.Index(texto, "{"), strings.LastIndex(texto, "}"); i >= 0 && j > i {
		texto = texto[i : j+1]
	}
	var r struct {
		Entendido bool   `json:"entendido"`
		Deporte   string `json:"deporte"`
		Nivel     string `json:"nivel"`
		Genero    string `json:"genero"`
		Ciudad    string `json:"ciudad"`
		Fecha     string `json:"fecha"`
	}
	if err := json.Unmarshal([]byte(texto), &r); err != nil || !r.Entendido {
		return Sugerencia{}, ErrNoEntendio
	}
	// Deporte y nivel: solo los de las listas cerradas de estados.go.
	if r.Deporte != "" && !slices.Contains(negocio.Deportes(), r.Deporte) {
		return Sugerencia{}, ErrNoEntendio
	}
	if r.Nivel != "" && !slices.Contains(negocio.Niveles(), r.Nivel) {
		return Sugerencia{}, ErrNoEntendio
	}
	// La categoría que no está en la lista no filtra (no tumba lo demás).
	if r.Genero != "" && !slices.Contains(negocio.Generos(), r.Genero) {
		r.Genero = ""
	}
	// Fecha: bien escrita y desde hoy, contando «hoy» con la hora de
	// Ecuador. En el formato 2006-01-02 el orden del texto es el de las fechas.
	if r.Fecha != "" {
		if _, err := time.ParseInLocation("2006-01-02", r.Fecha, hora); err != nil || r.Fecha < ahora.In(hora).Format("2006-01-02") {
			return Sugerencia{}, ErrNoEntendio
		}
	}
	// La ciudad no está en ninguna lista: si la frase no la nombra, la
	// inventó el modelo y no filtra.
	if r.Ciudad != "" && !strings.Contains(strings.ToLower(frase), strings.ToLower(r.Ciudad)) {
		r.Ciudad = ""
	}
	s := Sugerencia{Deporte: r.Deporte, Nivel: r.Nivel, Genero: r.Genero, Ciudad: r.Ciudad, Fecha: r.Fecha}
	if s == (Sugerencia{}) {
		return Sugerencia{}, ErrNoEntendio // ningún filtro: no se entendió qué busca
	}
	return s, nil
}
