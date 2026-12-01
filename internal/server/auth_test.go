package server

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"akena-watch/internal/notifier"
	"akena-watch/internal/store"
)

func TestIsHTTPS(t *testing.T) {
	casos := []struct {
		nombre   string
		remote   string
		tls      bool
		xfp      string
		esperado bool
	}{
		{"TLS directo", "203.0.113.9:4444", true, "", true},
		{"proxy local", "127.0.0.1:5555", false, "https", true},
		{"cabecera desde fuera", "203.0.113.9:4444", false, "https", false},
		{"proxy local sin cabecera", "127.0.0.1:5555", false, "", false},
		{"proxy local con http", "127.0.0.1:5555", false, "http", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = c.remote
			if c.tls {
				r.TLS = &tls.ConnectionState{}
			}
			if c.xfp != "" {
				r.Header.Set("X-Forwarded-Proto", c.xfp)
			}
			if got := isHTTPS(r); got != c.esperado {
				t.Fatalf("isHTTPS = %v, esperado %v", got, c.esperado)
			}
		})
	}
}

func TestHashDummyValido(t *testing.T) {
	coste, err := bcrypt.Cost(hashDummy)
	if err != nil {
		t.Fatalf("hashDummy no es un hash bcrypt: %v", err)
	}
	if coste != bcrypt.DefaultCost {
		t.Fatalf("coste = %d, esperado %d (mismo que las contraseñas reales)",
			coste, bcrypt.DefaultCost)
	}
}

func TestLoginUsuarioInexistente(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "akena.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	s := New(st, NewHub(), notifier.NewManager(st), "test")

	req := httptest.NewRequest(http.MethodPost, "/api/login",
		strings.NewReader(`{"username":"nadie","password":"loquesea"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("código = %d, esperado 401", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "usuario o contraseña incorrectos") {
		t.Fatalf("respuesta = %q, debería ser genérica", rec.Body.String())
	}
}
