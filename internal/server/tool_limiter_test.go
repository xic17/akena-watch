package server

import (
	"testing"
	"time"
)

func TestLimiteHerramientasPorUsuario(t *testing.T) {
	l := nuevoLimiteHerramientas(2, 0) // ráfaga de 2 y sin recarga
	ahora := time.Now()

	for i := 1; i <= 2; i++ {
		if ok, _ := l.permitir(1, ahora); !ok {
			t.Fatalf("la petición %d debería permitirse", i)
		}
	}
	ok, espera := l.permitir(1, ahora)
	if ok {
		t.Fatal("la tercera petición debería rechazarse")
	}
	if espera <= 0 {
		t.Fatalf("espera = %v, debería indicar cuándo reintentar", espera)
	}
	if ok, _ := l.permitir(2, ahora); !ok {
		t.Fatal("cada usuario debe tener su propio cubo")
	}
}

func TestLimiteHerramientasRecarga(t *testing.T) {
	l := nuevoLimiteHerramientas(1, 60) // una ficha por segundo
	ahora := time.Now()

	if ok, _ := l.permitir(1, ahora); !ok {
		t.Fatal("la primera petición debería permitirse")
	}
	if ok, _ := l.permitir(1, ahora); ok {
		t.Fatal("sin tiempo transcurrido no debe haber recarga")
	}
	if ok, _ := l.permitir(1, ahora.Add(1100*time.Millisecond)); !ok {
		t.Fatal("tras algo más de un segundo debería permitirse")
	}
}
