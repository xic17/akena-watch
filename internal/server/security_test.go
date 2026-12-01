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

func respuestaDePrueba(t *testing.T, ruta string) *http.Response {
	t.Helper()

	st, err := store.Open(filepath.Join(t.TempDir(), "akena.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	s := New(st, NewHub(), notifier.NewManager(st), "v1.4.0")

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ruta, nil))
	return rec.Result()
}

func directivaCSP(csp, nombre string) string {
	for _, d := range strings.Split(csp, ";") {
		d = strings.TrimSpace(d)
		if strings.HasPrefix(d, nombre+" ") {
			return d
		}
	}
	return ""
}

func TestCabecerasDeSeguridad(t *testing.T) {
	res := respuestaDePrueba(t, "/api/version")

	esperadas := map[string]string{
		"X-Content-Type-Options":            "nosniff",
		"X-Frame-Options":                   "DENY",
		"Referrer-Policy":                   "strict-origin-when-cross-origin",
		"Cross-Origin-Opener-Policy":        "same-origin",
		"Cross-Origin-Resource-Policy":      "same-origin",
		"X-Permitted-Cross-Domain-Policies": "none",
	}
	for cabecera, valor := range esperadas {
		if got := res.Header.Get(cabecera); got != valor {
			t.Errorf("%s = %q, esperado %q", cabecera, got, valor)
		}
	}
	if pp := res.Header.Get("Permissions-Policy"); !strings.Contains(pp, "camera=()") {
		t.Errorf("Permissions-Policy = %q, esperado que bloquee la cámara", pp)
	}
	if hsts := res.Header.Get("Strict-Transport-Security"); !strings.Contains(hsts, "max-age=31536000") {
		t.Errorf("Strict-Transport-Security = %q", hsts)
	}
	if cc := res.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, esperado no-store en la API", cc)
	}

	csp := res.Header.Get("Content-Security-Policy")
	for _, directiva := range []string{
		"default-src 'self'",
		"script-src 'self'",
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data:",
		"connect-src 'self'",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	} {
		if !strings.Contains(csp, directiva) {
			t.Errorf("CSP sin %q: %s", directiva, csp)
		}
	}
	if scripts := directivaCSP(csp, "script-src"); strings.Contains(scripts, "unsafe-inline") {
		t.Errorf("script-src no debe permitir 'unsafe-inline': %q", scripts)
	}
}

// Los estáticos también pasan por el middleware: si no, una respuesta de
// /static/ sería la única sin política.
func TestCabecerasDeSeguridadEnEstaticos(t *testing.T) {
	res := respuestaDePrueba(t, "/static/app.js")
	if res.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("/static/ se sirve sin Content-Security-Policy")
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("/static/ se sirve sin X-Content-Type-Options")
	}
	// Los estáticos llevan ?v= para invalidar: deben poder cachearse.
	if res.Header.Get("Cache-Control") == "no-store" {
		t.Fatal("/static/ no debería servirse con Cache-Control: no-store")
	}
}
