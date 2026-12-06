package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// El token del WebSocket viaja en la dirección (GET /ws?token=...). El
// registro debe anotar la ruta y el estado, pero nunca el token: ni el de la
// consulta ni el de la cabecera Authorization.
func TestRegistroNoGuardaElToken(t *testing.T) {
	var salida bytes.Buffer
	registro := slog.New(slog.NewJSONHandler(&salida, nil))
	manejador := registrarPeticiones(registro)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))

	const token = "eyJhbGciOiJIUzI1NiJ9.cuerpo-de-prueba.firma-de-prueba"
	r := httptest.NewRequest(http.MethodGet, "/ws?token="+token, nil)
	r.Header.Set("Authorization", "Bearer "+token)
	manejador.ServeHTTP(httptest.NewRecorder(), r)

	linea := salida.String()
	if strings.Contains(linea, token) || strings.Contains(linea, "token=") {
		t.Fatalf("el registro guardó el token: %s", linea)
	}
	var anotado map[string]any
	if err := json.Unmarshal([]byte(linea), &anotado); err != nil {
		t.Fatalf("el registro no es JSON: %v", err)
	}
	if anotado["ruta"] != "/ws" || anotado["metodo"] != "GET" || anotado["estado"] != float64(http.StatusUnauthorized) {
		t.Fatalf("faltan datos de la petición: %v", anotado)
	}
}
