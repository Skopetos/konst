package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "konst_session"
	sessionTTL    = 12 * time.Hour
)

// sessions κρατά τα tokens σύνδεσης στη μνήμη. Ένας admin λογαριασμός, οπότε αρκεί.
// Μετά από restart του server ο πελάτης κάνει ξανά login.
type sessions struct {
	mu sync.Mutex
	m  map[string]time.Time
}

func newSessions() *sessions {
	return &sessions{m: make(map[string]time.Time)}
}

func (s *sessions) create() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tok := base64.RawURLEncoding.EncodeToString(b)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[tok] = time.Now().Add(sessionTTL)
	return tok, nil
}

func (s *sessions) valid(tok string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.m[tok]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(s.m, tok)
		return false
	}
	return true
}

func (s *sessions) delete(tok string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, tok)
}

func (a *app) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "Μη έγκυρο αίτημα")
		return
	}

	// Ελέγχουμε και τα δύο πάντα, ώστε ο χρόνος απάντησης να μην δείχνει ποιο ήταν λάθος.
	userOK := subtle.ConstantTimeCompare([]byte(in.Username), []byte(a.cfg.adminUser)) == 1
	passOK := bcrypt.CompareHashAndPassword([]byte(a.cfg.adminHash), []byte(in.Password)) == nil
	if !userOK || !passOK {
		writeErr(w, http.StatusUnauthorized, "Λάθος όνομα χρήστη ή κωδικός")
		return
	}

	tok, err := a.sessions.create()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Σφάλμα διακομιστή")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    tok,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   a.cfg.cookieSecure,
		SameSite: http.SameSiteStrictMode, // δεν στέλνεται από άλλα sites → προστασία από CSRF
	})
	w.WriteHeader(http.StatusNoContent)
}

func (a *app) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		a.sessions.delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.cfg.cookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (a *app) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || !a.sessions.valid(c.Value) {
			writeErr(w, http.StatusUnauthorized, "Απαιτείται σύνδεση")
			return
		}
		next(w, r)
	}
}
