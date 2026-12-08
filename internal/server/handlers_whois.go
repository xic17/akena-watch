package server

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/likexian/whois"
)

// validoParaWhois acepta una IP o un nombre de dominio con etiquetas válidas.
// Rechaza espacios, controles (CRLF), etiquetas vacías o demasiado largas: así
// no se pueden inyectar consultas en el protocolo WHOIS (puerto 43).
func validoParaWhois(s string) bool {
	if net.ParseIP(s) != nil {
		return true
	}
	s = strings.TrimSuffix(s, ".")
	if s == "" || len(s) > 253 || !strings.Contains(s, ".") {
		return false
	}
	for _, etiqueta := range strings.Split(s, ".") {
		if etiqueta == "" || len(etiqueta) > 63 {
			return false
		}
		if etiqueta[0] == '-' || etiqueta[len(etiqueta)-1] == '-' {
			return false
		}
		for i := 0; i < len(etiqueta); i++ {
			c := etiqueta[i]
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
				(c >= '0' && c <= '9') || c == '-' {
				continue
			}
			return false
		}
	}
	return true
}

// handleWhois consulta el registro WHOIS de un dominio o IP desde el
// servidor (puerto 43, con resolución del servidor correcto vía IANA).
func (s *Server) handleWhois(w http.ResponseWriter, r *http.Request) {
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	if !validoParaWhois(domain) {
		writeErr(w, http.StatusBadRequest, "indica un dominio o IP válidos")
		return
	}

	// La librería no se puede cancelar y el registro puede tardar: se limita
	// cuántas consultas van a la vez para no acumular goroutines huérfanas.
	select {
	case s.whoisEnCurso <- struct{}{}:
		defer func() { <-s.whoisEnCurso }()
	default:
		w.Header().Set("Retry-After", "5")
		writeErr(w, http.StatusTooManyRequests, "demasiadas consultas WHOIS en curso; prueba en unos segundos")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	// la librería no acepta contexto: se ejecuta en una goroutine y
	// se abandona si supera el timeout
	type res struct {
		text string
		err  error
	}
	ch := make(chan res, 1)
	go func() {
		text, err := whois.Whois(domain)
		ch <- res{text, err}
	}()

	var out res
	select {
	case <-ctx.Done():
		writeErr(w, http.StatusGatewayTimeout, "la consulta WHOIS tardó demasiado")
		return
	case out = <-ch:
	}

	if out.err != nil {
		writeErr(w, http.StatusBadGateway, "consulta WHOIS falló: "+out.err.Error())
		return
	}
	if strings.TrimSpace(out.text) == "" {
		writeErr(w, http.StatusNotFound, "el registro WHOIS está vacío (el dominio puede no tener whois)")
		return
	}
	writeOK(w, map[string]any{"domain": domain, "text": out.text})
}
