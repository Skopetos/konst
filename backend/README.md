# Backend (Go): panel φωτογραφιών

Ο Go server κάνει δύο πράγματα:
- **Panel για τον πελάτη** στο `/admin/`: σύνδεση, ανέβασμα φωτογραφιών (κατηγορία + τίτλος), λίστα, διαγραφή.
- **JSON API** `GET /api/photos` για την αρχική σελίδα.

Βιβλιοθήκες: standard library + `modernc.org/sqlite` (βάση, χωρίς cgo), `disintegration/imaging` (resize, διόρθωση EXIF), `x/image/webp`, `x/crypto/bcrypt`.

## Τοπική δοκιμή

```bash
# 1. Χτίσιμο του site (χρειάζεται Node 22.23.4+)
cd frontend && nvm use && npm run build && cd ..   # το nvm use διαβάζει το .nvmrc

# 2. Server
cd backend
printf '%s' 'ο-κωδικός-σας' | go run . hash-password     # βγάζει bcrypt hash (≥ 10 χαρακτήρες)
ADMIN_PASSWORD_HASH='<το hash>' COOKIE_SECURE=false go run .
# → site:  http://127.0.0.1:8081/
# → panel: http://127.0.0.1:8081/admin/
```

Τα δεδομένα (βάση + εικόνες) μπαίνουν στο `./data` (ή στο `DATA_DIR`).

## Μεταβλητές περιβάλλοντος

| Μεταβλητή | Προεπιλογή | Σημείωση |
|---|---|---|
| `ADDR` | `127.0.0.1:8081` | Ακούει μόνο τοπικά. Μπροστά βάζουμε Caddy. |
| `DATA_DIR` | `./data` | Εδώ μπαίνουν `photos.db` και `uploads/`. |
| `SITE_DIR` | `../frontend/dist` | Το build του Astro. Το σερβίρει ο server στο `/`. |
| `ADMIN_USER` | `admin` | Όνομα χρήστη του πελάτη. |
| `ADMIN_PASSWORD_HASH` | (υποχρεωτικό) | Το bcrypt hash. Στο systemd unit βάλτο σε `Environment=` μέσα σε μονά εισαγωγικά. |
| `COOKIE_SECURE` | `true` | Το `false` μόνο για τοπική δοκιμή σε http. |

## Τι γίνεται με κάθε φωτογραφία
- Δέχεται JPG, PNG, WebP έως 20 MB (έλεγχος με βάση το περιεχόμενο, όχι την κατάληξη).
- Διορθώνει τον προσανατολισμό από το EXIF (τα κάθετα κινητού).
- Αφαιρεί τα metadata (GPS κ.λπ.) γιατί ξαναγράφεται σε JPEG.
- Σμικρύνει στα 2000 px (μεγάλη έκδοση) και στα 600 px (μικρογραφία).

## Ασφάλεια (τι ισχύει τώρα)
- Ένας λογαριασμός admin. Κωδικός μόνο ως bcrypt hash.
- Cookie `HttpOnly`, `SameSite=Strict`, `Secure`. Τα tokens μένουν στη μνήμη (12 ώρες), οπότε restart του server → νέα σύνδεση.
- Τα αρχεία σερβίρονται μόνο με το μοτίβο `<32 hex>.jpg` ή `<32 hex>-thumb.jpg`.

## Ακόμα εκκρεμεί
- Αλλαγή σειράς (drag & drop) και επεξεργασία τίτλου/κατηγορίας.
- Rate limit στη σύνδεση.
- Σύνδεση της αρχικής (`Gallery.astro`) στο `/api/photos`.
- Systemd service και Caddy (`/api/*`, `/admin/*`, `/uploads/*` → `127.0.0.1:8081`).
- Το iPhone HEIC: το iOS συνήθως μετατρέπει σε JPEG στο file picker. Θέλει δοκιμή σε πραγματικό κινητό.

## Deploy στον server (Caddy, χωρίς Go στον server)

Το `deploy/deploy.sh` χτίζει static binary για Linux x86_64 στον υπολογιστή σας και το ανεβάζει. Ο server δεν χρειάζεται Go.

### Μία φορά (στον server)
```bash
ssh root@46.62.227.147

# Χρήστης χωρίς shell και φάκελος δεδομένων
useradd --system --no-create-home --shell /usr/sbin/nologin konst
mkdir -p /opt/konstantinidis && chown konst:konst /opt/konstantinidis
```

Στον υπολογιστή σας, βγάλτε το hash του κωδικού:
```bash
cd backend && printf '%s' 'ο-κωδικός-σας' | go run . hash-password
```

Στον server, φτιάξτε το `/etc/konst-backend.env` (με δικαιώματα 600 ώστε να το διαβάζει μόνο το root):
```bash
install -m 600 /dev/null /etc/konst-backend.env
```
και βάλτε μέσα:
```
ADDR=127.0.0.1:8081
DATA_DIR=/opt/konstantinidis
SITE_DIR=/var/www/test-konstantinidi
ADMIN_USER=admin
ADMIN_PASSWORD_HASH=<το hash>
COOKIE_SECURE=true
```

Στο Caddy: αντικαταστήστε το block του site με το `deploy/Caddyfile.block` (το block δεν έχει πια `basic_auth`, ώστε το site να ανοίγει χωρίς κωδικό· το admin έχει δικό του login). Μετά:
```bash
caddy validate --config /etc/caddy/Caddyfile
systemctl reload caddy
```

### Κάθε ανέβασμα
```bash
cd backend && ./deploy/deploy.sh      # ανεβάζει και ξεκινά ξανά το service
cd ../frontend && nvm use && npm run build && rsync -avz --delete dist/ root@46.62.227.147:/var/www/test-konstantinidi/
```

Τα αρχεία των φωτογραφιών και η βάση μένουν στο `/opt/konstantinidis`, οπότε το deploy δεν τα σβήνει.
