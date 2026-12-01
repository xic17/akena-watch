package server

import (
	"net/http"
	"strings"
)

// cabecerasDeSeguridad aplica la política de seguridad del navegador a todas las
// respuestas (páginas, API, estáticos y errores).
//
// Todo lo que carga el dashboard sale del propio binario: no hay CDNs ni
// recursos externos. Los scripts son solo /static/app.js y ningún elemento usa
// ya manejadores en línea (los botones declaran data-accion), así que script-src
// no necesita 'unsafe-inline'. Los estilos en cambio sí: las plantillas y el JS
// usan atributos style="..." para ajustes de rejilla y márgenes, de modo que
// style-src conserva 'unsafe-inline' hasta que esos casos pasen a clases CSS.
func (s *Server) cabecerasDeSeguridad(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data:; font-src 'self'; connect-src 'self'; "+
				"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), geolocation=(), microphone=(), payment=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("X-Permitted-Cross-Domain-Policies", "none")
		// Páginas y API pueden llevar datos de sesión o del usuario: no se
		// cachean. Los estáticos sí (llevan ?v= para invalidar).
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			h.Set("Cache-Control", "no-store")
		}
		// Solo surte efecto bajo HTTPS; en HTTP el navegador la ignora. Se emite
		// siempre porque el binario también vive detrás de un proxy TLS.
		h.Set("Strict-Transport-Security", "max-age=31536000")
		next.ServeHTTP(w, r)
	})
}
