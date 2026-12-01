package notifier

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"akena-watch/internal/netguard"
	"akena-watch/internal/store"
)

// TestFormatDomainMessage comprueba el texto del aviso de vencimiento de
// dominio: lo que verá quien lo reciba por Telegram o por un webhook.
func TestFormatDomainMessage(t *testing.T) {
	mon := store.Monitor{Name: "Web principal", URL: "https://ejemplo.com", Type: "http"}
	at := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)

	texto := formatDomainMessage(mon, "el dominio vence en 21 días (2026-11-05)", at)
	for _, esperado := range []string{
		"Dominio por vencer",
		"Web principal",
		"https://ejemplo.com",
		"el dominio vence en 21 días (2026-11-05)",
	} {
		if !strings.Contains(texto, esperado) {
			t.Fatalf("el mensaje no contiene %q:\n%s", esperado, texto)
		}
	}

	if !strings.Contains(formatDomainMessage(mon, "", at), "a punto de vencer") {
		t.Fatal("sin detalle debe usarse el texto por defecto")
	}
}

// servidorSMTPFalso acepta una conexión, sigue el diálogo SMTP mínimo y
// devuelve por el canal el cuerpo del mensaje.
func servidorSMTPFalso(t *testing.T) (addr string, recibido <-chan string) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listener: %v", err)
	}
	t.Cleanup(func() { ln.Close() })

	ch := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		escribir := func(linea string) { fmt.Fprintf(conn, "%s\r\n", linea) }
		escribir("220 falso ESMTP")

		br := bufio.NewReader(conn)
		var datos strings.Builder
		enDatos := false
		for {
			linea, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if enDatos {
				if linea == ".\r\n" {
					enDatos = false
					ch <- datos.String()
					escribir("250 OK")
					continue
				}
				datos.WriteString(linea)
				continue
			}
			cmd := strings.ToUpper(strings.TrimSpace(linea))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				escribir("250-falso")
				escribir("250 SIZE 10485760")
			case strings.HasPrefix(cmd, "MAIL FROM"), strings.HasPrefix(cmd, "RCPT TO"):
				escribir("250 OK")
			case cmd == "DATA":
				enDatos = true
				escribir("354 escribe el mensaje")
			case cmd == "QUIT":
				escribir("221 adiós")
				return
			default:
				escribir("250 OK")
			}
		}
	}()
	return ln.Addr().String(), ch
}

// En modo estricto un relay SMTP interno debe rechazarse igual que un webhook
// interno: antes se saltaba netguard por completo.
func TestSMTPRespetaLaPoliticaDeRed(t *testing.T) {
	netguard.Configurar(true)
	t.Cleanup(func() { netguard.Configurar(false) })

	cfg := `{"host":"127.0.0.1","port":2525,"from":"a@example.com","to":"b@example.com"}`
	err := sendSMTP(cfg, "alerta de prueba")
	if err == nil {
		t.Fatal("el modo estricto debe bloquear un relay en loopback")
	}
	if !strings.Contains(err.Error(), "bloqueado") {
		t.Fatalf("error = %q, esperado el de la política de red", err)
	}
}

func TestSMTPEnviaMensaje(t *testing.T) {
	netguard.Configurar(false)
	t.Cleanup(func() { netguard.Configurar(false) })

	addr, recibido := servidorSMTPFalso(t)
	host, puertoTxt, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("dirección del servidor falso: %v", err)
	}
	puerto, err := strconv.Atoi(puertoTxt)
	if err != nil {
		t.Fatalf("puerto del servidor falso: %v", err)
	}

	cfg := fmt.Sprintf(`{"host":%q,"port":%d,"from":"a@example.com","to":"b@example.com"}`,
		host, puerto)
	if err := sendSMTP(cfg, "monitor caído"); err != nil {
		t.Fatalf("sendSMTP: %v", err)
	}

	select {
	case msg := <-recibido:
		if !strings.Contains(msg, "monitor caído") {
			t.Fatalf("el servidor recibió %q, esperado el cuerpo enviado", msg)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("el servidor falso no recibió el mensaje")
	}
}
