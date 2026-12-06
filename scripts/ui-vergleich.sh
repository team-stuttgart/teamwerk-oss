#!/usr/bin/env bash
# Bildpaare alt/neu für die Abnahme von ui-matchday (Aufruf: make ui-vergleich).
#
#   1. Frontend + Binary bauen
#   2. frische DB migrieren und mit docs/ui-matchday/seed.py füllen (synthetischer Demo-Verein)
#   3. zwei Server starten: A klassisch, B mit UI_VARIANT=matchday (je eigene DB-Kopie)
#   4. Bildpaare laut docs/ui-matchday/shots.txt → docs/ui-matchday/.build/{alt,neu}/*.jpg
#
# Umgebung: FILTER=<task> (z. B. 1.2), SKIP_WEB_BUILD=1, KEEP=1
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
HERE="$ROOT/docs/ui-matchday"
BUILD="$HERE/.build"
PORT_A="${UI_PORT_A:-18091}"
PORT_B="${UI_PORT_B:-18092}"
GO="${GO:-go}"
# Vereins-Branding für beide Server (Logo, theme.css), damit alt und neu dieselben
# Farben zeigen. Default: Instanz-Assets aus einem benachbarten Ops-Repo, sonst neutral.
ASSETS="${UI_ASSETS:-$ROOT/../teamwerk-ops/stuttgart/assets}"
[ -d "$ASSETS" ] || ASSETS=""
CLUB_NAME="${UI_CLUB_NAME:-Team Stuttgart}"
CLUB_SHORT="${UI_CLUB_SHORT:-Team Stuttgart}"

echo "==> 1/4 Frontend und Binary bauen"
[ "${SKIP_WEB_BUILD:-}" = "1" ] || pnpm -C "$ROOT/web" build >/dev/null
rm -rf "$BUILD/db" "$BUILD/store" "$BUILD/assets" && mkdir -p "$BUILD/db" "$BUILD"/store/{a,b}/{uploads,files,media,beitrag,diary,videos,mri}
(cd "$ROOT" && "$GO" build -o "$BUILD/teamwerk" ./cmd/teamwerk)

echo "==> 2/4 synthetische Demo-DB anlegen (migrate + docs/ui-matchday/seed.py)"
(cd "$BUILD" && env -u GOROOT DB_PATH="$BUILD/db/demo.db" LOG_FORMAT=text ./teamwerk migrate up >/dev/null)
python3 -I "$HERE/seed.py" "$BUILD/db/demo.db" "$BUILD/ids.json" "$BUILD/assets"
for n in a b; do # Platzhalterdateien (Dokumente, Demo-Video) in beide Stores
  [ -d "$BUILD/assets/files" ] && cp -R "$BUILD/assets/files/." "$BUILD/store/$n/files/"
  [ -d "$BUILD/assets/videos" ] && cp -R "$BUILD/assets/videos/." "$BUILD/store/$n/videos/"
done
cp "$BUILD/db/demo.db" "$BUILD/db/a.db"; cp "$BUILD/db/demo.db" "$BUILD/db/b.db"

start() { # name port variant
  local n="$1" port="$2" variant="$3" st="$BUILD/store/$1"
  (
    cd "$BUILD"
    exec env LISTEN_HOST=127.0.0.1 PORT="$port" DB_PATH="$BUILD/db/$n.db" BASE_URL="http://127.0.0.1:$port" UI_VARIANT="$variant" \
      JWT_SECRET="ui-vergleich-secret-mindestens-32-bytes!!" LOG_FORMAT=text MAILER_DISABLED=true \
      AUTH_RATE_LIMIT_PER_MIN=0 VAPID_PUBLIC_KEY= VAPID_PRIVATE_KEY= TYPO3_IMPORT_URL= AUDIT_DB_PATH="$BUILD/db/audit-$n.db" \
      UPLOAD_DIR="$st/uploads" FILES_DIR="$st/files" MEDIA_DIR="$st/media" BEITRAGSLAUF_DIR="$st/beitrag" \
      TRAINING_DIARY_DIR="$st/diary" VIDEO_STORAGE_DIR="$st/videos" MATCH_REPORT_IMAGE_DIR="$st/mri" \
      INSTANCE_ASSETS_DIR="$ASSETS" CLUB_NAME="$CLUB_NAME" CLUB_SHORT="$CLUB_SHORT" \
      ./teamwerk
  ) > "$BUILD/server-$n.log" 2>&1 &
  echo $!
}
echo "==> 3/4 Server starten (alt :$PORT_A, neu :$PORT_B)"
PID_A=$(start a "$PORT_A" "")
PID_B=$(start b "$PORT_B" matchday)
trap 'kill $PID_A $PID_B 2>/dev/null || true' EXIT
for port in "$PORT_A" "$PORT_B"; do
  for _ in $(seq 1 60); do curl -fsS "http://127.0.0.1:$port/api/healthz" >/dev/null 2>&1 && break; sleep 1; done
  curl -fsS "http://127.0.0.1:$port/api/healthz" >/dev/null || { echo "ui-vergleich: Server :$port antwortet nicht – siehe $BUILD/server-*.log" >&2; exit 1; }
done

echo "==> 4/4 Bildpaare laut shots.txt ${FILTER:+(nur $FILTER)}"
node "$HERE/shots.mjs" "$BUILD/ids.json" "$HERE/shots.txt" "$BUILD" "http://127.0.0.1:$PORT_A" "http://127.0.0.1:$PORT_B" "${FILTER:-}"
echo "Fertig: $BUILD/alt und $BUILD/neu"
if [ "${KEEP:-}" = "1" ]; then echo "Server laufen weiter (Strg+C beendet)"; wait; fi
