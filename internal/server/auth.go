package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"akena-watch/internal/store"

	"golang.org/x/crypto/bcrypt"
)

// hashDummy se compara cuando el usuario no existe para que el tiempo de
// respuesta no revele si la cuenta existe (enumeración por temporización).
var hashDummy = func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("akena-watch-timing-dummy"), bcrypt.DefaultCost)
	if err != nil {
		return nil
	}
	return h
}()

const (
	sessionCookie = "akena_session"
	sessionTTL    = 30 * 24 * time.Hour
)

type ctxKey int

const ctxUserKey ctxKey = iota

// --- sesiones ---

func newSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Server) currentUser(r *http.Request) (store.User, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return store.User{}, store.ErrNotFound
	}
	return s.st.UserForSession(c.Value)
}

func userFrom(r *http.Request) *store.User {
	u, _ := r.Context().Value(ctxUserKey).(*store.User)
	return u
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, u store.User) error {
	token, err := newSessionToken()
	if err != nil {
		return err
	}
	if err := s.st.CreateSession(u.ID, token, sessionTTL); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
		MaxAge:   int(sessionTTL.Seconds()),
	})
	return nil
}

// isHTTPS indica si la petición llegó por HTTPS (conexión directa o a través
// de un proxy inverso que lo declare). Se usa para marcar la cookie de sesión
// como Secure y evitar que viaje por canales sin cifrar.
func isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	// Solo un proxy local puede informar del esquema original: desde otra
	// dirección la cabecera la controla el cliente.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return false
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return strings.EqualFold(strings.TrimSpace(strings.Split(proto, ",")[0]), "https")
	}
	return false
}

func (s *Server) clearSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = s.st.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r), MaxAge: -1,
	})
}

// --- middlewares de autenticación ---

func (s *Server) authPage(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxUserKey, &u)))
	}
}

func (s *Server) adminPage(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if u == nil || !u.IsAdmin() {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (s *Server) authJSON(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "sesión inválida o expirada")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxUserKey, &u)))
	}
}

func (s *Server) adminJSON(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if u == nil || !u.IsAdmin() {
			writeErr(w, http.StatusForbidden, "se requiere rol de administrador")
			return
		}
		next(w, r)
	}
}

// --- instalación (primer arranque) y login ---

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func validateCredentials(username, password string) error {
	if len(username) < 3 || len(username) > 32 {
		return errors.New("el usuario debe tener entre 3 y 32 caracteres")
	}
	if !usernameRe.MatchString(username) {
		return errors.New("el usuario solo puede contener letras, números, guiones y guiones bajos")
	}
	if len(password) < 8 {
		return errors.New("la contraseña debe tener al menos 8 caracteres")
	}
	return nil
}

// validateEmail valida un correo opcional: vacío es válido.
func validateEmail(email string) error {
	if email == "" {
		return nil
	}
	if len(email) > 254 || !emailRe.MatchString(email) {
		return errors.New("el correo no es válido")
	}
	return nil
}

var telegramRe = regexp.MustCompile(`^-?\d{1,32}$`)

// validateTelegramID valida un ID de chat de Telegram opcional
// (vacío es válido; los chats de grupo/canal pueden ser negativos).
func validateTelegramID(id string) error {
	if id == "" {
		return nil
	}
	if !telegramRe.MatchString(id) {
		return errors.New("el ID de Telegram debe ser numérico (p. ej. 123456789 o -1001234567890)")
	}
	return nil
}

func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	// Comprobación adelantada: si ya hay usuarios no tiene sentido gastar
	// bcrypt. La garantía real frente a dos instalaciones a la vez la da
	// CreateFirstUser, que inserta de forma atómica.
	n, err := s.st.CountUsers()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "error interno")
		return
	}
	if n > 0 {
		writeErr(w, http.StatusBadRequest, "la instalación ya fue completada")
		return
	}

	var in struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		Email      string `json:"email"`
		TelegramID string `json:"telegram_id"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.TelegramID = strings.TrimSpace(in.TelegramID)
	if err := validateCredentials(in.Username, in.Password); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateEmail(in.Email); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateTelegramID(in.TelegramID); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "error interno")
		return
	}
	u, err := s.st.CreateFirstUser(in.Username, string(hash), store.RoleAdmin, in.Email, in.TelegramID)
	switch {
	case errors.Is(err, store.ErrAlreadyInstalled):
		writeErr(w, http.StatusBadRequest, "la instalación ya fue completada")
		return
	case errors.Is(err, store.ErrEmailTaken):
		writeErr(w, http.StatusBadRequest, "ese correo ya está registrado")
		return
	case errors.Is(err, store.ErrUsernameTaken):
		writeErr(w, http.StatusBadRequest, "ese nombre de usuario ya existe")
		return
	case err != nil:
		writeErr(w, http.StatusInternalServerError, "no se pudo crear el administrador")
		return
	}
	if err := s.startSession(w, r, u); err != nil {
		writeErr(w, http.StatusInternalServerError, "no se pudo iniciar la sesión")
		return
	}
	writeOK(w, map[string]any{"redirect": "/dashboard"})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	usuario := strings.TrimSpace(in.Username)
	ip := clientIP(r)

	// Anti fuerza bruta: agotados los intentos no se comprueba siquiera la
	// contraseña (ahorra el coste de bcrypt) y se responde 429 con Retry-After.
	if d := s.limite.espera(usuario, ip); d > 0 {
		seg := int((d + time.Second - 1) / time.Second)
		if seg < 1 {
			seg = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(seg))
		writeErr(w, http.StatusTooManyRequests,
			fmt.Sprintf("demasiados intentos fallidos; vuelve a probar en %d s", seg))
		return
	}

	u, err := s.st.GetUserByUsername(usuario)
	valida := false
	if err == nil {
		valida = bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) == nil
	} else {
		// Misma operación y coste que con un usuario real: el tiempo de
		// respuesta no debe distinguir una cuenta existente de una inventada.
		_ = bcrypt.CompareHashAndPassword(hashDummy, []byte(in.Password))
	}
	if !valida {
		bloqueo := s.limite.fallo(usuario, ip)
		if bloqueo > 0 {
			log.Printf("acceso fallido desde %s: usuario %q (bloqueado %s)", ip, usuario, bloqueo)
		} else {
			log.Printf("acceso fallido desde %s: usuario %q", ip, usuario)
		}
		writeErr(w, http.StatusUnauthorized, "usuario o contraseña incorrectos")
		return
	}
	s.limite.exito(usuario, ip)
	if err := s.startSession(w, r, u); err != nil {
		writeErr(w, http.StatusInternalServerError, "no se pudo iniciar la sesión")
		return
	}
	writeOK(w, map[string]any{"redirect": "/dashboard"})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.clearSession(w, r)
	writeOK(w, map[string]any{"redirect": "/login"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	writeOK(w, map[string]any{
		"id":          u.ID,
		"username":    u.Username,
		"email":       u.Email,
		"telegram_id": u.TelegramID,
		"role":        u.Role,
	})
}

// handleUpdateProfile permite a cada usuario editar su propio perfil:
// correo e ID de Telegram.
func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var in struct {
		Email      string `json:"email"`
		TelegramID string `json:"telegram_id"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.TelegramID = strings.TrimSpace(in.TelegramID)
	if err := validateEmail(in.Email); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateTelegramID(in.TelegramID); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.st.UpdateProfile(u.ID, in.Email, in.TelegramID); err == store.ErrEmailTaken {
		writeErr(w, http.StatusBadRequest, "ese correo ya está registrado")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "no se pudo actualizar el perfil")
		return
	}
	writeOK(w, map[string]any{"email": in.Email, "telegram_id": in.TelegramID})
}

func (s *Server) handlePing(w http.ResponseWriter, _ *http.Request) {
	// Health check usado por el keep-alive de Cloudflare Containers.
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeOK(w, map[string]any{
		"name":    "akena-watch",
		"version": s.version,
	})
}
