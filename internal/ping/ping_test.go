package ping

import (
	"context"
	"strings"
	"testing"

	"akena-watch/internal/netguard"
)

// icmpPing resuelve el nombre en cada paquete: la política de red debe
// aplicarse a la IP concreta que se va a usar, no solo al host de entrada.
func TestICMPRechazaDestinosBloqueados(t *testing.T) {
	casos := []struct {
		nombre   string
		host     string
		estricto bool
	}{
		{"loopback en modo estricto", "127.0.0.1", true},
		{"rango privado en modo estricto", "10.0.0.1", true},
		{"link-local siempre bloqueado", "169.254.169.254", false},
		{"no especificada siempre bloqueada", "0.0.0.0", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			netguard.Configurar(c.estricto)
			t.Cleanup(func() { netguard.Configurar(false) })

			res := icmpPing(context.Background(), c.host, 1)
			if res.OK {
				t.Fatal("no debería enviarse un ICMP a un destino bloqueado")
			}
			if !res.Fatal {
				t.Fatal("el bloqueo debe ser permanente para la sesión")
			}
			if !strings.Contains(res.Error, "bloqueado") {
				t.Fatalf("error = %q, esperado el de la política de red", res.Error)
			}
		})
	}
}
