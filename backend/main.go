// Backend για το site της Κωνσταντινίδης: panel φωτογραφιών για τον πελάτη + JSON API για την αρχική.
//
// Εκκίνηση (τοπικά):
//
//	printf '%s' 'ο-κωδικός-σας' | go run . hash-password   # βγάζει hash
//	ADMIN_PASSWORD_HASH='$2a$10$...' COOKIE_SECURE=false go run .
//	→ http://127.0.0.1:8081/admin/
//
// Μεταβλητές περιβάλλοντος:
//
//	ADDR                 διεύθυνση ακρόασης (προεπιλογή 127.0.0.1:8081)
//	DATA_DIR             φάκελος για τη βάση και τις εικόνες (προεπιλογή ./data)
//	SITE_DIR             φάκελος με το build του Astro (προεπιλογή ../frontend/dist)
//	ADMIN_USER           όνομα χρήστη admin (προεπιλογή admin)
//	ADMIN_PASSWORD_HASH  bcrypt hash του κωδικού (υποχρεωτικό)
//	COOKIE_SECURE        "false" μόνο για τοπική ανάπτυξη σε http (προεπιλογή true)
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type config struct {
	addr         string
	dataDir      string
	siteDir      string
	adminUser    string
	adminHash    string
	cookieSecure bool
}

func loadConfig() config {
	return config{
		addr:         getenv("ADDR", "127.0.0.1:8081"),
		dataDir:      getenv("DATA_DIR", "./data"),
		siteDir:      getenv("SITE_DIR", "../frontend/dist"),
		adminUser:    getenv("ADMIN_USER", "admin"),
		adminHash:    os.Getenv("ADMIN_PASSWORD_HASH"),
		cookieSecure: getenv("COOKIE_SECURE", "true") != "false",
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "hash-password" {
		if err := printPasswordHash(os.Stdin); err != nil {
			log.Fatal(err)
		}
		return
	}

	cfg := loadConfig()
	if cfg.adminHash == "" {
		log.Fatal("Λείπει το ADMIN_PASSWORD_HASH. Δες τις οδηγίες στην κορυφή του main.go (εντολή hash-password)")
	}

	uploads := filepath.Join(cfg.dataDir, "uploads")
	if err := os.MkdirAll(uploads, 0o755); err != nil {
		log.Fatal(err)
	}

	store, err := openStore(filepath.Join(cfg.dataDir, "photos.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	app := &app{
		cfg:      cfg,
		store:    store,
		uploads:  uploads,
		sessions: newSessions(),
	}

	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("ακούει στο http://%s", cfg.addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("κλείσιμο: %v", err)
	}
}

// printPasswordHash διαβάζει τον κωδικό από stdin και τυπώνει bcrypt hash.
func printPasswordHash(in *os.File) error {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && line == "" {
		return fmt.Errorf("δεν δόθηκε κωδικός στο stdin")
	}
	pw := strings.TrimRight(line, "\r\n")
	if len(pw) < 10 {
		return fmt.Errorf("ο κωδικός πρέπει να έχει τουλάχιστον 10 χαρακτήρες")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	fmt.Println(string(hash))
	return nil
}
