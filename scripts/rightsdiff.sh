#!/usr/bin/env bash
# Rechte-Differenz: das Original (Standard: main) und der aktuelle Arbeitsstand
# laufen lokal auf je einer Kopie desselben synthetischen Vereins; jede
# GET-Route wird je Persona auf beiden Servern aufgerufen und verglichen
# (internal/permissions/rightsdiff_test.go). Keine Außenwirkung: kein Mail,
# kein Push, kein BWHV-Abruf, kein Geocoder, Ports nur auf 127.0.0.1.
#
#   scripts/rightsdiff.sh [BASIS-REF]      # Bericht: $WORK/report.txt
#
# RIGHTSDIFF_WORK=<dir> hält Arbeitsverzeichnis und Logs fest (sonst mktemp).
# RIGHTSDIFF_BASE_TOKENS=current, wenn die Basis schon Rechte-Blöcke kennt
# (Ref nach vereinsfunktionen-rechte): beide Server bekommen Tokens im
# aktuellen Format statt im Format bis Migration 077.
set -euo pipefail

ROOT=$(git rev-parse --show-toplevel)
BASE_REF=${1:-main}
WORK=${RIGHTSDIFF_WORK:-$(mktemp -d -t rightsdiff)}
SECRET="rightsdiff-$(openssl rand -hex 24)"
PORT_BASE=${RIGHTSDIFF_PORT_BASE:-18181}
PORT_BRANCH=${RIGHTSDIFF_PORT_BRANCH:-18182}
mkdir -p "$WORK"
echo "Arbeitsverzeichnis: $WORK (Basis: $BASE_REF)"

PIDS=()
cleanup() {
  for p in "${PIDS[@]:-}"; do [ -n "$p" ] && kill "$p" 2>/dev/null || true; done
  git -C "$ROOT" worktree remove --force "$WORK/base" 2>/dev/null || true
}
trap cleanup EXIT

# 1) Binaries
git -C "$ROOT" worktree add --detach "$WORK/base" "$BASE_REF" >/dev/null
cp "$WORK/base/internal/app/router.go" "$WORK/base-router.go"
for d in "$WORK/base" "$ROOT"; do
  mkdir -p "$d/cmd/teamwerk/web/dist"
  [ -e "$d/cmd/teamwerk/web/dist/index.html" ] || [ -e "$d/cmd/teamwerk/web/dist/.gitkeep" ] || touch "$d/cmd/teamwerk/web/dist/.gitkeep"
done
(cd "$WORK/base" && go build -o "$WORK/teamwerk-base" ./cmd/teamwerk)
(cd "$ROOT" && go build -o "$WORK/teamwerk-branch" ./cmd/teamwerk)

# 2) Seed auf dem Schema der Basis, je eine Kopie
(cd "$ROOT" && RIGHTSDIFF_DB="$WORK/diff.db" go test -tags rightsdiff -count=1 ./internal/permissions/ -run '^TestRightsDiffSeed$' >/dev/null)
cp "$WORK/diff.db" "$WORK/diff.base.db"
cp "$WORK/diff.db" "$WORK/diff.branch.db"

serve() { # name binary port db
  local name=$1 bin=$2 port=$3 db=$4 dir="$WORK/$1"
  mkdir -p "$dir"
  env -i PATH="$PATH" HOME="$HOME" \
    PORT="$port" DB_PATH="$db" JWT_SECRET="$SECRET" AUDIT_DB_PATH="$dir/audit.db" \
    BASE_URL="http://127.0.0.1:$port" MAILER_DISABLED=true BWHV_ORG_ID=0 GEOCODER_URL=off \
    LOG_FORMAT=text AUTH_RATE_LIMIT_PER_MIN=0 \
    UPLOAD_DIR="$dir/uploads" FILES_DIR="$dir/files" MEDIA_DIR="$dir/media" \
    BEITRAGSLAUF_DIR="$dir/beitragslauf" TRAINING_DIARY_DIR="$dir/diary" BWHV_REPORT_DIR="$dir/bwhv" \
    VIDEO_ENCODER_DIR="$dir/encoder" VIDEO_STORAGE_DIR="$dir/videos" MATCH_REPORT_IMAGE_DIR="$dir/mri" \
    VIDEO_STREAM_SECRET="$SECRET" "$bin" "${@:5}"
}

# 3) Migrationen und Server
serve base "$WORK/teamwerk-base" "$PORT_BASE" "$WORK/diff.base.db" migrate >"$WORK/base-migrate.log" 2>&1
serve branch "$WORK/teamwerk-branch" "$PORT_BRANCH" "$WORK/diff.branch.db" migrate >"$WORK/branch-migrate.log" 2>&1
serve base "$WORK/teamwerk-base" "$PORT_BASE" "$WORK/diff.base.db" >"$WORK/base.log" 2>&1 &
PIDS+=($!)
serve branch "$WORK/teamwerk-branch" "$PORT_BRANCH" "$WORK/diff.branch.db" >"$WORK/branch.log" 2>&1 &
PIDS+=($!)
for port in "$PORT_BASE" "$PORT_BRANCH"; do
  for _ in $(seq 1 50); do curl -fsS "http://127.0.0.1:$port/api/healthz" >/dev/null 2>&1 && break; sleep 0.2; done
  curl -fsS "http://127.0.0.1:$port/api/healthz" >/dev/null || { echo "Server auf $port startet nicht, Log: $WORK"; exit 1; }
done

# 4) Vergleich
(cd "$ROOT" && RIGHTSDIFF_MAIN_URL="http://127.0.0.1:$PORT_BASE" RIGHTSDIFF_BRANCH_URL="http://127.0.0.1:$PORT_BRANCH" \
  RIGHTSDIFF_SECRET="$SECRET" RIGHTSDIFF_BASE_ROUTER="$WORK/base-router.go" RIGHTSDIFF_DB="$WORK/diff.branch.db" RIGHTSDIFF_REPORT="$WORK/report.txt" \
  go test -tags rightsdiff -count=1 ./internal/permissions/ -run '^TestRightsDiff$' -v >"$WORK/diff.log" 2>&1) || {
  echo "Vergleich fehlgeschlagen, Log: $WORK/diff.log"; [ -f "$WORK/report.txt" ] && grep -B1 UNERWARTET "$WORK/report.txt" || tail -30 "$WORK/diff.log"; exit 1; }
echo "Bericht: $WORK/report.txt"
head -1 "$WORK/report.txt"
