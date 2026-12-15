#!/usr/bin/env bash
# Χτίζει τον backend για Linux x86_64 (χωρίς Go στον server) και τον ανεβάζει.
# Χρήση:  ./deploy/deploy.sh            (από τον φάκελο backend/)
#         HOST=root@1.2.3.4 ./deploy/deploy.sh
set -euo pipefail

HOST="${HOST:-root@46.62.227.147}"
cd "$(dirname "$0")/.."

mkdir -p build
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o build/konst-backend .
echo "χτίστηκε: build/konst-backend ($(du -h build/konst-backend | cut -f1))"

scp build/konst-backend deploy/konst-backend.service "$HOST":/tmp/
ssh "$HOST" '
  set -e
  install -m 755 /tmp/konst-backend /usr/local/bin/konst-backend
  install -m 644 /tmp/konst-backend.service /etc/systemd/system/konst-backend.service
  rm -f /tmp/konst-backend /tmp/konst-backend.service
  systemctl daemon-reload
  systemctl enable konst-backend >/dev/null
  systemctl restart konst-backend
  sleep 1
  systemctl --no-pager --lines=0 status konst-backend
'
