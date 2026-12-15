package main

import (
	"embed"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

//go:embed web/admin.html
var webFS embed.FS

type app struct {
	cfg      config
	store    *store
	uploads  string
	sessions *sessions
}

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()

	// Δημόσιο API για την αρχική.
	mux.HandleFunc("GET /api/photos", a.handleListPhotos)
	mux.HandleFunc("GET /uploads/{name}", a.handleUploadedFile)

	// Σύνδεση admin.
	mux.HandleFunc("POST /api/admin/login", a.handleLogin)
	mux.HandleFunc("POST /api/admin/logout", a.handleLogout)
	mux.HandleFunc("GET /api/admin/me", a.requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	// Φωτογραφίες (μόνο με σύνδεση).
	mux.HandleFunc("GET /api/admin/photos", a.requireAdmin(a.handleListPhotos))
	mux.HandleFunc("POST /api/admin/photos", a.requireAdmin(a.handleUploadPhoto))
	mux.HandleFunc("DELETE /api/admin/photos/{id}", a.requireAdmin(a.handleDeletePhoto))

	// Η σελίδα του panel.
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /admin/{$}", a.handleAdminPage)

	// Το site (Astro build). Οι διαδρομές παραπάνω έχουν προτεραιότητα.
	mux.Handle("GET /", a.siteHandler())

	return mux
}

func (a *app) siteHandler() http.Handler {
	files := http.FileServer(http.Dir(a.cfg.siteDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(filepath.Join(a.cfg.siteDir, "index.html")); err != nil {
			http.Error(w, "Το site δεν έχει χτιστεί. Τρέξτε: cd frontend && npm run build", http.StatusServiceUnavailable)
			return
		}
		files.ServeHTTP(w, r)
	})
}

func (a *app) handleAdminPage(w http.ResponseWriter, r *http.Request) {
	html, err := webFS.ReadFile("web/admin.html")
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	w.Write(html)
}

// Τα αρχεία που ανεβαίνουν έχουν μόνο ID (hex) και κατάληξη. Έτσι δεν σερβίρεται
// τίποτα άλλο από τον φάκελο uploads.
var uploadName = regexp.MustCompile(`^[a-f0-9]{32}(-thumb)?\.jpg$`)

func (a *app) handleUploadedFile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !uploadName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, filepath.Join(a.uploads, name))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
