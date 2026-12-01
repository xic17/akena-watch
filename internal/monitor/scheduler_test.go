package monitor

import (
	"path/filepath"
	"testing"
	"time"

	"akena-watch/internal/store"
)

func nuevoStoreDePrueba(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "akena.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func crearMonitorDePrueba(t *testing.T, st *store.Store) store.Monitor {
	t.Helper()
	u, err := st.CreateUser("akena", "hash", store.RoleAdmin, "", "")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	m, err := st.CreateMonitor(store.Monitor{
		OwnerID: u.ID, Name: "Web", Type: store.TypeHTTP, URL: "https://ejemplo.com",
		Method: "GET", ExpectedStatus: 200, TimeoutS: 5, IntervalS: 60,
		Active: true, MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("CreateMonitor: %v", err)
	}
	return m
}

// Un monitor recién creado no tiene heartbeats. loadInitialState debe
// ignorarlo en vez de desreferenciar el nil de LatestHeartbeat: en modo demo
// los datos se recrean al arrancar y el proceso abortaba con un panic.
func TestLoadInitialStateSinHeartbeats(t *testing.T) {
	st := nuevoStoreDePrueba(t)
	m := crearMonitorDePrueba(t, st)

	s := NewScheduler(st, nil, nil)
	s.loadInitialState()

	if _, ok := s.state[m.ID]; ok {
		t.Fatal("un monitor sin heartbeats no debería tener estado en memoria")
	}
}

func TestLoadInitialStateConHeartbeat(t *testing.T) {
	st := nuevoStoreDePrueba(t)
	m := crearMonitorDePrueba(t, st)

	cuando := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	if err := st.InsertHeartbeat(store.Heartbeat{
		MonitorID: m.ID, Status: store.StatusDown, CheckedAt: cuando,
	}); err != nil {
		t.Fatalf("InsertHeartbeat: %v", err)
	}

	s := NewScheduler(st, nil, nil)
	s.loadInitialState()

	got, ok := s.state[m.ID]
	if !ok {
		t.Fatal("el monitor con historial debería tener estado en memoria")
	}
	if got.status != store.StatusDown || got.consecutiveFailures != 1 {
		t.Fatalf("estado = %q/%d, esperado %q/1", got.status, got.consecutiveFailures, store.StatusDown)
	}
	if !got.lastRun.Equal(cuando) {
		t.Fatalf("lastRun = %v, esperado %v", got.lastRun, cuando)
	}
}
