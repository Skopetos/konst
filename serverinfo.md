# Server info: web1 (Hetzner)

Τελευταία ενημέρωση: 15/12/2026

## Βασικά
| | |
|---|---|
| Πάροχος | Hetzner Cloud |
| Πλάνο | CX23: 2 vCPU, 4 GB RAM, 40 GB disk, 20 TB traffic |
| Location | Helsinki (`hel1`) |
| Όνομα στο panel | `ubuntu-4gb-hel1-1` |
| Hostname | `web1` (πριν ήταν `incopter`) |
| IPv4 | `46.62.227.147` |
| IPv6 | `2a01:4f9:c015:3e44::/64` |
| OS | Ubuntu 24.04.5 LTS (ΟΧΙ upgrade στο 26.04 χωρίς snapshot πρώτα) |
| Swap | Κανένα (0 B), εκκρεμεί να μπει 2 GB |

## Πρόσβαση
- SSH: `ssh root@46.62.227.147` από WSL (κλειδί στο `~/.ssh/` του WSL)
- Μόνο με SSH key. `PasswordAuthentication no`, `PermitRootLogin without-password`
- Μόνος χρήστης με shell: `root`
- **Ποτέ** μην αλλάξεις ρυθμίσεις SSH/firewall χωρίς να κρατάς ανοιχτό ένα δεύτερο session

## Ασφάλεια
- **UFW ενεργό:** ανοιχτά μόνο `OpenSSH (22)` και `80,443/tcp` (IPv4 + IPv6)
- **fail2ban** ενεργό (jail `sshd`)
- **unattended-upgrades** ενεργό (αυτόματα security updates)
- Hetzner Backups: **ΑΠΕΝΕΡΓΟΠΟΙΗΜΕΝΑ** (εκκρεμεί)

## Web server: Caddy (μόνο αυτός)
- Ο **nginx αφαιρέθηκε πλήρως** (purge). Μην τον ξαναβάλεις.
- Config: `/etc/caddy/Caddyfile`
- Admin API: `127.0.0.1:2019` (μόνο τοπικά)
- Ακούει στη θύρα `80`
- Μετά από κάθε αλλαγή:
  ```bash
  caddy validate --config /etc/caddy/Caddyfile
  systemctl reload caddy
  ```
- Νέος κωδικός για basic auth: `caddy hash-password`
- Για HTTPS: αντί για `:80` γράφεις το domain στο block, και το Caddy βγάζει αυτόματα Let's Encrypt (το domain πρέπει να έχει A record προς `46.62.227.147`)

### Τρέχον Caddyfile (δομή)
```
:80 {
    root * /var/www/test-konstantinidi
    file_server
    header X-Robots-Tag "noindex, nofollow"
    basic_auth {
        client <bcrypt hash>
        guest  <bcrypt hash>
    }
}
```

## Sites
| Site | Φάκελος | URL | Σημειώσεις |
|---|---|---|---|
| Test: Τέντες Κωνσταντινίδης | `/var/www/test-konstantinidi` (χωρίς «s» στο τέλος) | `http://46.62.227.147` | Astro static build, basic auth (`client`, `guest`), noindex. Χωρίς HTTPS (σκέτη IP). |

- `/var/www/html`: default φάκελος, αχρησιμοποίητος
- Τα αρχεία του site έχουν owner uid `1000`, επειδή ανέβηκαν από το WSL. Δεν πειράζει, γιατί είναι readable (644/755).

## Deploy (Astro → server)
```bash
npm run build
rsync -avz --delete dist/ root@46.62.227.147:/var/www/test-konstantinidi/
```
- Δεν χρειάζεται restart του Caddy για αλλαγές αρχείων.
- Το `--delete` σβήνει στον server ό,τι δεν υπάρχει στο `dist/`. Πρόσεχε να είναι σωστό το path.

## Σχέδιο για πολλαπλά sites
- Κάθε site: δικός του φάκελος `/var/www/<site>` και δικό του block στο Caddyfile με το domain του (αυτόματο HTTPS)
- Go backends: το καθένα σε δική του τοπική θύρα (π.χ. `8081`, `8082`) ως systemd service, ακούγοντας **μόνο σε `127.0.0.1`**, με `reverse_proxy /api/* localhost:808X` στο Caddy. Οι θύρες αυτές ΔΕΝ ανοίγουν στο UFW.
- Βίντεο εκτός server (YouTube / Cloudflare), γιατί ο δίσκος είναι το πρώτο όριο

## Εκκρεμότητες
- [ ] Hetzner Backups: Enable
- [ ] Swap 2 GB
- [ ] Subdomain για το test site (π.χ. `konstantinidis.test.<domain>`) για HTTPS
- [ ] Αν αναλάβουμε το tenteskonstantinidis.gr: domain από τη BitRoute (Papaki), μεταφορά email ΠΡΙΝ αλλάξουν τα DNS
