package server

import (
	"path/filepath"
	"testing"

	"akena-watch/internal/notifier"
	"akena-watch/internal/store"
)

// Quien solo puede ver un monitor no debe recibir secretos: el cuerpo de la
// petición (tokens) ni las credenciales embebidas en la URL.
func TestMonitorPayloadOcultaSecretosAQuienNoEdita(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "akena.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	s := New(st, NewHub(), notifier.NewManager(st), "test")

	m := store.MonitorWithOwner{
		Monitor: store.Monitor{
			ID: 1, OwnerID: 7, Name: "API", Type: store.TypeHTTP,
			URL: "https://usuario:clave@api.example.com/x", Method: "GET",
			Body: `{"token":"secreto"}`, Active: true,
		},
		OwnerName: "ana",
	}

	soloLectura, err := s.monitorPayload(m, false)
	if err != nil {
		t.Fatalf("monitorPayload: %v", err)
	}
	if _, ok := soloLectura["body"]; ok {
		t.Fatal("un viewer no debería recibir el cuerpo de la petición")
	}
	if got := soloLectura["url"]; got != "https://api.example.com/x" {
		t.Fatalf("url = %v, esperado sin credenciales", got)
	}

	editor, err := s.monitorPayload(m, true)
	if err != nil {
		t.Fatalf("monitorPayload: %v", err)
	}
	if editor["body"] != m.Body {
		t.Fatalf("el editor debe recibir el cuerpo: %v", editor["body"])
	}
	if editor["url"] != m.URL {
		t.Fatalf("el editor debe recibir la URL completa: %v", editor["url"])
	}
}
