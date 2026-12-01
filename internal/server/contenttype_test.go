package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"akena-watch/internal/notifier"
	"akena-watch/internal/store"
)

// La CSP y las cookies protegen, pero un formulario HTML no puede enviar
// application/json: exigirlo cierra el CSRF por formulario.
func TestLoginExigeContentTypeJSON(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "akena.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	s := New(st, NewHub(), notifier.NewManager(st), "test")

	req := httptest.NewRequest(http.MethodPost, "/api/login",
		strings.NewReader(`{"username":"akena","password":"x"}`))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("código = %d, esperado 400 sin Content-Type JSON", rec.Code)
	}
}
