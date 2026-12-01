package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Una página de terceros no debe poder abrir el WebSocket con la cookie del
// usuario, pero los clientes sin cabecera Origin (scripts, curl) sí.
func TestWebSocketSoloMismoOrigen(t *testing.T) {
	casos := []struct {
		nombre string
		origen string
		ok     bool
	}{
		{"sin cabecera", "", true},
		{"mismo host", "https://demo.akenawatch.com", true},
		{"mismo host con puerto", "http://127.0.0.1:8080", true},
		{"otro host", "https://evil.example", false},
		{"origen nulo", "null", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/ws", nil)
			r.Host = "demo.akenawatch.com"
			if c.nombre == "mismo host con puerto" {
				r.Host = "127.0.0.1:8080"
			}
			if c.origen != "" {
				r.Header.Set("Origin", c.origen)
			}
			if got := upgrader.CheckOrigin(r); got != c.ok {
				t.Fatalf("CheckOrigin = %v, esperado %v", got, c.ok)
			}
		})
	}
}
