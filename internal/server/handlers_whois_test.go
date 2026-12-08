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

func TestValidoParaWhois(t *testing.T) {
	validos := []string{
		"example.com", "sub.example.co.uk", "example.com.", "a-b.example.com",
		"xn--bcher-kva.example", "1.2.3.4", "2001:db8::1",
	}
	for _, d := range validos {
		if !validoParaWhois(d) {
			t.Errorf("%q debería ser válido", d)
		}
	}

	invalidos := []string{
		"", " ", "localhost", "exa mple.com", "example.com\r\nN",
		"-a.com", "a-.com", ".a.com", "a..com",
		strings.Repeat("a", 64) + ".com", "example.com\x00", "exámple.com",
	}
	for _, d := range invalidos {
		if validoParaWhois(d) {
			t.Errorf("%q debería rechazarse", d)
		}
	}
}

func TestWhoisRechazaDominioConCRLF(t *testing.T) {
	s := servidorParaWhois(t)
	req := httptest.NewRequest(http.MethodGet, "/api/whois?domain=example.com%0d%0aN", nil)
	rec := httptest.NewRecorder()
	s.handleWhois(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("código = %d, esperado 400", rec.Code)
	}
}

func TestWhoisLimitaConsultasSimultaneas(t *testing.T) {
	s := servidorParaWhois(t)
	for i := 0; i < cap(s.whoisEnCurso); i++ {
		s.whoisEnCurso <- struct{}{}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/whois?domain=example.com", nil)
	rec := httptest.NewRecorder()
	s.handleWhois(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("código = %d, esperado 429 con el cupo lleno", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("falta Retry-After")
	}
}

func servidorParaWhois(t *testing.T) *Server {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "akena.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st, NewHub(), notifier.NewManager(st), "test")
}
