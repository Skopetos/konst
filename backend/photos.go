package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp" // αποκωδικοποίηση WebP
	_ "image/jpeg"              // αποκωδικοποίηση JPEG
	_ "image/png"               // αποκωδικοποίηση PNG
)

const (
	maxUploadBytes  = 20 << 20 // 20 MB ανά αίτημα (ένα αρχείο)
	maxSourcePixels = 60_000_000
	fullMaxEdge     = 2000 // η μεγάλη έκδοση που φαίνεται στο άνοιγμα της φωτογραφίας
	thumbMaxEdge    = 600  // η μικρογραφία στην αρχική και στο panel
	fullQuality     = 85
	thumbQuality    = 80
)

// Οι κατηγορίες πρέπει να ταιριάζουν με τα φίλτρα του Gallery.astro.
var categories = map[string]string{
	"tentes":       "Τέντες",
	"pergolas":     "Πέργκολες",
	"anemofraktes": "Ανεμοφράκτες",
}

var errUnsupportedImage = errors.New("Μη υποστηριζόμενος τύπος εικόνας (JPG, PNG ή WebP)")
var errImageTooLarge = errors.New("Η εικόνα έχει πολλά pixels")

func (a *app) toDTO(p photo) photo {
	p.URL = "/uploads/" + p.ID + ".jpg"
	p.ThumbURL = "/uploads/" + p.ID + "-thumb.jpg"
	return p
}

func (a *app) handleListPhotos(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.list(r.Context())
	if err != nil {
		log.Printf("list: %v", err)
		writeErr(w, http.StatusInternalServerError, "Σφάλμα διακομιστή")
		return
	}
	for i := range list {
		list[i] = a.toDTO(list[i])
	}
	writeJSON(w, http.StatusOK, list)
}

func (a *app) handleUploadPhoto(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "Μη έγκυρο αρχείο ή πάνω από 20 MB")
		return
	}
	defer r.MultipartForm.RemoveAll()

	category := r.FormValue("category")
	if _, ok := categories[category]; !ok {
		writeErr(w, http.StatusBadRequest, "Μη έγκυρη κατηγορία")
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if len([]rune(title)) > 120 {
		writeErr(w, http.StatusBadRequest, "Ο τίτλος είναι πολύ μεγάλος (έως 120 χαρακτήρες)")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Δεν βρέθηκε αρχείο")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Δεν ήταν δυνατή η ανάγνωση του αρχείου")
		return
	}

	id, err := newID()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Σφάλμα διακομιστή")
		return
	}
	base := filepath.Join(a.uploads, id)

	if err := processImage(data, base); err != nil {
		removeFiles(base)
		switch {
		case errors.Is(err, errUnsupportedImage), errors.Is(err, errImageTooLarge):
			writeErr(w, http.StatusUnprocessableEntity, err.Error())
		default:
			log.Printf("επεξεργασία εικόνας: %v", err)
			writeErr(w, http.StatusInternalServerError, "Σφάλμα επεξεργασίας εικόνας")
		}
		return
	}

	p := photo{
		ID:        id,
		Category:  category,
		Title:     title,
		CreatedAt: time.Now().Unix(),
	}
	if err := a.store.insert(r.Context(), p); err != nil {
		removeFiles(base)
		log.Printf("insert: %v", err)
		writeErr(w, http.StatusInternalServerError, "Σφάλμα βάσης δεδομένων")
		return
	}
	writeJSON(w, http.StatusCreated, a.toDTO(p))
}

func (a *app) handleDeletePhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isID(id) {
		writeErr(w, http.StatusBadRequest, "Μη έγκυρο ID")
		return
	}
	if err := a.store.delete(r.Context(), id); err != nil {
		if errors.Is(err, errNotFound) {
			writeErr(w, http.StatusNotFound, "Η φωτογραφία δεν βρέθηκε")
			return
		}
		log.Printf("delete: %v", err)
		writeErr(w, http.StatusInternalServerError, "Σφάλμα βάσης δεδομένων")
		return
	}
	removeFiles(filepath.Join(a.uploads, id))
	w.WriteHeader(http.StatusNoContent)
}

// processImage ελέγχει την εικόνα, διορθώνει τον προσανατολισμό από το EXIF,
// αφαιρεί τα metadata (π.χ. GPS) και γράφει δύο JPEG: τη μεγάλη έκδοση και τη μικρογραφία.
func processImage(data []byte, base string) error {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return errUnsupportedImage
	}
	switch format {
	case "jpeg", "png", "webp":
	default:
		return errUnsupportedImage
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxSourcePixels {
		return errImageTooLarge
	}

	img, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	full := imaging.Fit(img, fullMaxEdge, fullMaxEdge, imaging.Lanczos)
	if err := writeJPEG(base+".jpg", full, fullQuality); err != nil {
		return err
	}
	thumb := imaging.Fit(full, thumbMaxEdge, thumbMaxEdge, imaging.Lanczos)
	return writeJPEG(base+"-thumb.jpg", thumb, thumbQuality)
}

func writeJPEG(path string, img image.Image, quality int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := imaging.Encode(f, img, imaging.JPEG, imaging.JPEGQuality(quality)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func removeFiles(base string) {
	os.Remove(base + ".jpg")
	os.Remove(base + "-thumb.jpg")
}

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func isID(s string) bool {
	if len(s) != 32 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
