package server

import (
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Solo se acepta el origen del propio host: una página de terceros no
	// puede abrir el WebSocket con las cookies del usuario. Los clientes que
	// no son navegadores (sin cabecera Origin) siguen permitidos.
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		return err == nil && u.Host == r.Host
	},
}

// handleWS sirve el canal de tiempo real. La autenticación viaja solo en la
// cookie de sesión: un token en la URL acabaría en logs de proxy e historiales.
func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	u, err := s.currentUser(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "sesión inválida")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.hub.Add(u.ID, conn)
	defer s.hub.Remove(u.ID, conn)

	// El cliente no envía mensajes: solo mantenemos la conexión viva
	// con pings del protocolo WebSocket.
	conn.SetReadLimit(1024)
	conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return nil
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}
