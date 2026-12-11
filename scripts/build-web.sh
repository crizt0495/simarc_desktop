#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────────
# scripts/build-web.sh — verifikasi & build versi website SIMARC.
#
# Menghasilkan:
#   frontend/dist/            bundle SPA (dipakai Vercel & server lokal)
#   dist/simarc-web           biner server web (build tag "web")
#
# Menjalankan server lokal:
#   PORT=8099 dist/simarc-web
#   lalu buka http://127.0.0.1:8099
# ─────────────────────────────────────────────────────────────────
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "=== 1. Type check & build frontend ==="
(
  cd frontend
  npm ci --silent
  npx tsc --noEmit
  npm run build
)

echo "=== 2. Vet & build server web (tag web) ==="
go vet -tags web ./...
mkdir -p dist
go build -tags web -o dist/simarc-web .

echo "=== 3. Build desktop dipastikan tetap sehat ==="
go build ./...

echo
echo "SELESAI"
echo "  Biner web : $ROOT/dist/simarc-web"
echo "  Frontend  : $ROOT/frontend/dist"
echo "  Jalankan  : PORT=8099 \"$ROOT/dist/simarc-web\""
