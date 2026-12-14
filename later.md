# Επόμενα βήματα (για αργότερα)

Αυτό το αρχείο καταγράφει τα επόμενα βήματα. Δεν έχουν ξεκινήσει.

## 1. HTTPS (άμεσα, πριν από οτιδήποτε άλλο)
- Δείξε ένα subdomain (π.χ. `test.tenteskonstantinidis.gr`) στην IP `46.62.227.147` (A record).
- Στο server: `apt install -y certbot python3-certbot-nginx` και `certbot --nginx -d <subdomain>`.
- Ρύθμιση redirect από HTTP σε HTTPS.
- Ανανέωση πιστοποιητικού: έλεγχος με `certbot renew --dry-run`.

## 2. Deploy script
- Ένα script που κάνει `npm run build` (Node 22) και `rsync` του `dist/` στον server.

## 3. Admin page + Go backend (σχέδιο, δεν έχει ξεκινήσει)
- Hosting: Hetzner (το BitRoute αποχωρεί).
- Go server, standard library (`net/http`), με:
  - login για τον πελάτη (ένας λογαριασμός αρχικά)
  - upload φωτογραφιών με έλεγχο τύπου και μεγέθους, και resize
  - JSON API για την αρχική (λίστα φωτογραφιών ανά θέση/κατηγορία)
- Αποθήκευση: SQLite για τη λίστα, αρχεία εικόνων στον δίσκο του Hetzner.
- Admin UI: upload, ετικέτα, σειρά, διαγραφή.
- Αρχική: διαβάζει τη λίστα από το API κατά τη φόρτωση (χωρίς rebuild).
- nginx: `/api` και `/admin` προς τον Go binary, το υπόλοιπο στατικά.

## Ανοιχτές αποφάσεις
- Πόσοι λογαριασμοί admin;
- Ποιες θέσεις φωτογραφιών (hero, προϊόντα, πριν/μετά, gallery);
- Επιβεβαίωση του SQLite + δίσκου για αποθήκευση.

## Εκκρεμότητες από το CLAUDE.md
- Φόρμα επικοινωνίας μέσω Go backend.
- 301 redirects από τα παλιά URLs (`?page_id=...`).
