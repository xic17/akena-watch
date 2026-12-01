package server

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	limiteHerramientasMaxEntradas = 10000
	limiteHerramientasOlvido      = 10 * time.Minute
)

// limiteHerramientas es un cubo de fichas por usuario para las herramientas de
// red (escaneo, DNS, whois…). Son las peticiones más caras en red saliente y
// CPU: sin límite, una cuenta podría usar la instancia como escáner.
type limiteHerramientas struct {
	mu             sync.Mutex
	cubos          map[int64]*cuboHerramientas
	capacidad      float64
	recargaSegundo float64
	ultimaLimpieza time.Time
}

type cuboHerramientas struct {
	fichas float64
	ultimo time.Time
}

// nuevoLimiteHerramientas crea un límite con ráfaga de `capacidad` y recarga
// sostenida de `porMinuto` peticiones por minuto.
func nuevoLimiteHerramientas(capacidad int, porMinuto float64) *limiteHerramientas {
	return &limiteHerramientas{
		cubos:          map[int64]*cuboHerramientas{},
		capacidad:      float64(capacidad),
		recargaSegundo: porMinuto / 60,
		ultimaLimpieza: time.Now(),
	}
}

// permitir consume una ficha; si no queda, indica cuánto hay que esperar.
func (l *limiteHerramientas) permitir(usuario int64, ahora time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.limpiar(ahora)

	c := l.cubos[usuario]
	if c == nil {
		if len(l.cubos) >= limiteHerramientasMaxEntradas {
			// Caso patológico: se reinicia el mapa en vez de dejar fuera para
			// siempre a los usuarios nuevos.
			l.cubos = map[int64]*cuboHerramientas{}
		}
		c = &cuboHerramientas{fichas: l.capacidad, ultimo: ahora}
		l.cubos[usuario] = c
	}
	if l.recargaSegundo > 0 {
		c.fichas += ahora.Sub(c.ultimo).Seconds() * l.recargaSegundo
		if c.fichas > l.capacidad {
			c.fichas = l.capacidad
		}
	}
	c.ultimo = ahora

	if c.fichas < 1 {
		if l.recargaSegundo <= 0 {
			return false, time.Minute
		}
		espera := time.Duration((1 - c.fichas) / l.recargaSegundo * float64(time.Second))
		if espera < time.Second {
			espera = time.Second
		}
		return false, espera
	}
	c.fichas--
	return true, 0
}

func (l *limiteHerramientas) limpiar(ahora time.Time) {
	if ahora.Sub(l.ultimaLimpieza) < time.Minute {
		return
	}
	l.ultimaLimpieza = ahora
	for id, c := range l.cubos {
		if ahora.Sub(c.ultimo) > limiteHerramientasOlvido {
			delete(l.cubos, id)
		}
	}
}

// limitarHerramienta aplica el límite a una ruta ya autenticada.
func (s *Server) limitarHerramienta(l *limiteHerramientas, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if u := userFrom(r); u != nil {
			if ok, espera := l.permitir(u.ID, time.Now()); !ok {
				seg := int((espera + time.Second - 1) / time.Second)
				if seg < 1 {
					seg = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(seg))
				writeErr(w, http.StatusTooManyRequests,
					fmt.Sprintf("demasiadas peticiones a las herramientas; espera %d s", seg))
				return
			}
		}
		next(w, r)
	}
}
