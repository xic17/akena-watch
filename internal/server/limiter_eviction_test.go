package server

import (
	"testing"
	"time"
)

// Con el mapa lleno hay que desalojar claves no bloqueadas en vez de dejar de
// registrar fallos: si no, inundar con usuarios inventados degrada el bloqueo.
func TestLoginLimiterDesalojaEntradasNoBloqueadas(t *testing.T) {
	l := newLoginLimiter(LoginLimit{Intentos: 2, Bloqueo: time.Minute, Memoria: time.Minute})
	l.tope = 2

	// ana ocupa una entrada y queda bloqueada.
	l.fallo("ana", "1.1.1.1")
	l.fallo("ana", "1.1.1.1")
	// bea ocupa la segunda, sin bloquear.
	l.fallo("bea", "2.2.2.2")

	l.fallo("carla", "3.3.3.3")

	if _, ok := l.porUsuario["carla"]; !ok {
		t.Fatal("con el mapa lleno debe registrarse la clave nueva desalojando otra")
	}
	if _, ok := l.porUsuario["ana"]; !ok {
		t.Fatal("nunca se desaloja una entrada con bloqueo activo")
	}
	if _, ok := l.porUsuario["bea"]; ok {
		t.Fatal("debería desalojarse la entrada no bloqueada más antigua")
	}

	// Si todas las entradas están bloqueadas, no se toca ninguna.
	l2 := newLoginLimiter(LoginLimit{Intentos: 2, Bloqueo: time.Minute, Memoria: time.Minute})
	l2.tope = 1
	l2.fallo("ana", "1.1.1.1")
	l2.fallo("ana", "1.1.1.1")
	l2.fallo("bea", "2.2.2.2")
	if _, ok := l2.porUsuario["bea"]; ok {
		t.Fatal("no debe desalojarse un bloqueo activo para meter otra clave")
	}
}
