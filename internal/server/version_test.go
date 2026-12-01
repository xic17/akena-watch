package server

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"akena-watch/internal/notifier"
	"akena-watch/internal/store"
)

// La versión inyectada desde git ya empieza por "v" (git describe). El pie de
// página la añadía una vez más y se veía "vv1.3.3"; debe mostrarla tal cual.
func TestPieDePaginaSinVersionDuplicada(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "akena.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	s := New(st, NewHub(), notifier.NewManager(st), "v1.3.3")

	rec := httptest.NewRecorder()
	s.render(rec, "login.html", pageData{})

	cuerpo := rec.Body.String()
	if strings.Contains(cuerpo, "vv1.3.3") {
		t.Fatal("el pie de página duplica la «v» de la versión")
	}
	if !strings.Contains(cuerpo, "en memoria de Akena · v1.3.3 ·") {
		t.Fatal("el pie de página no muestra la versión tal cual")
	}
}
