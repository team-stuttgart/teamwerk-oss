#!/usr/bin/env bash
# Erzeugt die Screenshots der Schulungsfolien neu (Aufruf über `make schulung`).
#
# Alle Daten sind erfunden; eine echte Datenbank wird nicht gelesen.
#
#   1. Frontend + Binary bauen
#   2. frische DB migrieren und füllen:  docs/ui-matchday/seed.py (Verein, Kader, Termine, Dienste, Chat)
#                                        + tools/seed_schulung.py (Videos, Analysen, App-Downloads)
#   3. Demo-Server starten, gestaltet wie die Instanz (Standard: examples/instanzen/musterstadt;
#      kein Mail, kein Push, kein Verbandsabruf)
#   4. Screenshots laut shots.txt        → docs/schulung/folien/img/*.jpg
#   5. nur mit SCHULUNG_VIDEOANALYSE: Bilder der Desktop-App (va-*.jpg) aus einem erfundenen,
#      fertig analysierten Spiel, angemeldet als Trainer am Demo-Server
#
# Optionen (Umgebung):
#   SCHULUNG_INSTANCE=<ordner>  Gestaltung einer Instanz: <ordner>/assets (Logo, Farben, Icons),
#                          <ordner>/instance.env und ggf. <ordner>/seed.sql. Die Daten bleiben erfunden.
#   SCHULUNG_ENV=<datei>   Env-Datei für Vereinsname und Oberfläche (Default <ordner>/instance.env);
#                          gelesen werden nur CLUB_NAME, CLUB_SHORT, CLUB_HOMEPAGE_URL, SUPPORT_EMAIL, UI_VARIANT
#   SCHULUNG_PORT=18090    Port des Demo-Servers
#   SKIP_WEB_BUILD=1       vorhandenes Frontend-Build nutzen
#   SCHULUNG_VIDEOANALYSE=<ordner>  Checkout von teamwerk-oss-videoanalyse mit gebautem
#                          target/release (teamwerk-videoanalyse, hb); braucht ffmpeg.
#                          Ohne: die Folien zur VideoAnalyse entfallen.
#   KEEP=1                 Server nach den Screenshots laufen lassen (zum Durchklicken, Strg+C beendet)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
HERE="$ROOT/docs/schulung"
BUILD="$HERE/.build"
STORE="$BUILD/store"
INSTANCE="$(cd "${SCHULUNG_INSTANCE:-$ROOT/examples/instanzen/musterstadt}" && pwd)"
ENV_FILE="${SCHULUNG_ENV:-$INSTANCE/instance.env}"
[ -d "$INSTANCE/assets" ] || { echo "schulung: $INSTANCE/assets fehlt" >&2; exit 1; }
# Nur Gestaltungswerte übernehmen, nie Zugangsdaten oder Hosts der Instanz.
envval() { [ -f "$ENV_FILE" ] || return 0; sed -nE "s/^$1=\"?([^\"]*)\"?[[:space:]]*$/\1/p" "$ENV_FILE" | tail -1; }
CLUB_NAME="$(envval CLUB_NAME)"; CLUB_NAME="${CLUB_NAME:-SV Musterstadt}"
CLUB_SHORT="$(envval CLUB_SHORT)"; CLUB_SHORT="${CLUB_SHORT:-$CLUB_NAME}"
CLUB_HOMEPAGE_URL="$(envval CLUB_HOMEPAGE_URL)"
SUPPORT_EMAIL="$(envval SUPPORT_EMAIL)"
UI_VARIANT="$(envval UI_VARIANT)"
echo "schulung: Gestaltung $INSTANCE · $CLUB_NAME${UI_VARIANT:+ · UI_VARIANT=$UI_VARIANT}"
PORT="${SCHULUNG_PORT:-18090}"
GO="${GO:-go}"

for tool in sqlite3 python3 node pnpm ffmpeg; do
  command -v "$tool" >/dev/null || { echo "schulung: '$tool' nicht gefunden" >&2; exit 1; }
done

echo "==> 1/4 Frontend und Binary bauen"
rm -rf "$BUILD"
mkdir -p "$STORE"/{uploads,files,media,beitrag,diary,videos,mri,video-analyses,video-encoder,videoanalyse} "$HERE/folien/img"
if [ "${SKIP_WEB_BUILD:-}" != "1" ]; then
  pnpm -C "$ROOT/web" build >/dev/null
fi
(cd "$ROOT" && "$GO" build -o "$BUILD/teamwerk" ./cmd/teamwerk)

echo "==> 2/4 erfundene Demo-DB anlegen"
(cd "$BUILD" && env -u GOROOT DB_PATH="$BUILD/demo.db" LOG_FORMAT=text ./teamwerk migrate up >/dev/null)
[ ! -f "$INSTANCE/seed.sql" ] || sqlite3 "$BUILD/demo.db" < "$INSTANCE/seed.sql"
# Termine relativ zu heute, damit Übersicht und Terminliste gefüllt sind
SEED_TODAY="$(date +%F)" SEED_CLUB="$CLUB_SHORT" \
  python3 -I "$ROOT/docs/ui-matchday/seed.py" "$BUILD/demo.db" "$BUILD/ids.json" "$BUILD/assets"
[ -d "$BUILD/assets/files" ] && cp -R "$BUILD/assets/files/." "$STORE/files/"
[ -d "$BUILD/assets/videos" ] && cp -R "$BUILD/assets/videos/." "$STORE/videos/"
python3 -I "$HERE/tools/seed_schulung.py" "$BUILD/demo.db" "$BUILD/ids.json" "$STORE"

echo "==> 3/4 Demo-Server starten (http://127.0.0.1:$PORT)"
# Start aus $BUILD heraus: dort liegt keine .env, die DB_PATH & Co. überschreiben könnte.
# AUTH_RATE_LIMIT_PER_MIN=0: jeder Seitenaufruf der SPA löst /api/auth/refresh aus; mit der
# Prod-Drosselung (10/min und IP) scheitert sonst nach gut 20 Screenshots der nächste Login mit 429.
(
  cd "$BUILD"
  exec env LISTEN_HOST=127.0.0.1 PORT="$PORT" DB_PATH="$BUILD/demo.db" BASE_URL="http://127.0.0.1:$PORT" \
    JWT_SECRET="schulung-demo-secret-mindestens-32-bytes" LOG_FORMAT=text MAILER_DISABLED=true \
    AUTH_RATE_LIMIT_PER_MIN=0 AUDIT_DB_PATH="$BUILD/audit.db" \
    VAPID_PUBLIC_KEY= VAPID_PRIVATE_KEY= TYPO3_IMPORT_URL= BWHV_ORG_ID= ANALYTICS_URL= UI_VARIANT="$UI_VARIANT" \
    CLUB_NAME="$CLUB_NAME" CLUB_SHORT="$CLUB_SHORT" INSTANCE_ASSETS_DIR="$INSTANCE/assets" \
    CLUB_HOMEPAGE_URL="$CLUB_HOMEPAGE_URL" SUPPORT_EMAIL="$SUPPORT_EMAIL" \
    UPLOAD_DIR="$STORE/uploads" FILES_DIR="$STORE/files" MEDIA_DIR="$STORE/media" \
    BEITRAGSLAUF_DIR="$STORE/beitrag" TRAINING_DIARY_DIR="$STORE/diary" \
    VIDEO_STORAGE_DIR="$STORE/videos" MATCH_REPORT_IMAGE_DIR="$STORE/mri" \
    VIDEO_STREAM_SECRET="schulung-demo-stream-secret-mindestens-32" VIDEO_ANALYSIS_DIR="$STORE/video-analyses" VIDEO_ENCODER_DIR="$STORE/video-encoder" \
    SPIELWERK_DIR="$STORE/videoanalyse" \
    ./teamwerk
) > "$BUILD/server.log" 2>&1 &
SERVER_PID=$!
trap 'kill $SERVER_PID 2>/dev/null || true' EXIT
for _ in $(seq 1 60); do
  curl -fsS "http://127.0.0.1:$PORT/api/healthz" >/dev/null 2>&1 && break
  kill -0 $SERVER_PID 2>/dev/null || { echo "schulung: Server beendet — siehe $BUILD/server.log" >&2; exit 1; }
  sleep 1
done
curl -fsS "http://127.0.0.1:$PORT/api/healthz" >/dev/null || { echo "schulung: Server antwortet nicht — siehe $BUILD/server.log" >&2; exit 1; }
sleep 2 # der Video-Worker hat das wartende Video jetzt aufgegriffen und schläft (seed_schulung.py)
sqlite3 "$BUILD/demo.db" < "$BUILD/after-start.sql"

echo "==> 4/4 Screenshots laut shots.txt"
node "$HERE/tools/shots.mjs" "$BUILD/ids.json" "$HERE/shots.txt" "$HERE/folien/img" "http://127.0.0.1:$PORT"

if [ -n "${SCHULUNG_VIDEOANALYSE:-}" ]; then
  echo "==> zusätzlich: Bilder der VideoAnalyse"
  VA="$(cd "$SCHULUNG_VIDEOANALYSE" && pwd)"
  [ -x "$VA/scripts/schulung-bilder.sh" ] || { echo "schulung: $VA/scripts/schulung-bilder.sh fehlt" >&2; exit 1; }
  VIDEO_ID="$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["video"])' "$BUILD/ids.json")"
  IFS='|' read -r GAME_ID GAST DATUM < <(sqlite3 "$BUILD/demo.db" \
    "SELECT g.id, g.opponent, g.date FROM videos v JOIN games g ON g.id = v.game_id WHERE v.id = $VIDEO_ID")
  "$VA/scripts/schulung-bilder.sh" "$HERE/folien/img" "http://127.0.0.1:$PORT" \
    "$GAME_ID" "$VIDEO_ID" "$CLUB_SHORT" "$GAST" "$DATUM"
  python3 -I "$HERE/tools/folien.py"
fi

echo "Fertig: $HERE/folien/index.html im Browser öffnen."
if [ "${KEEP:-}" = "1" ]; then
  echo "Server läuft weiter auf http://127.0.0.1:$PORT — vorstand@beispiel.de / trainer@beispiel.de, Passwort Schulung2026! (Strg+C beendet)"
  wait $SERVER_PID
fi
