#!/usr/bin/env bash
# local.sh — TeamWERK lokal bauen und betreiben (eine Instanz auf diesem Rechner,
# ohne nginx/systemd). Alle Daten liegen unter ./local/ (gitignored), getrennt
# von der Entwickler-.env und ./teamwerk.db.
#
#   scripts/local.sh setup    Werkzeuge prüfen, local/env anlegen (JWT-Secret,
#                             VAPID-Schlüssel), Abhängigkeiten, Build, Migrationen,
#                             Admin anlegen (fragt nach E-Mail/Passwort)
#   scripts/local.sh build    Frontend + native Binary bauen → bin/teamwerk-local
#   scripts/local.sh run      Migrationen anwenden, Server + Scheduler starten
#   scripts/local.sh admin    weiteres Admin-Konto anlegen
#   scripts/local.sh demo     Demo-Datenbank (dev-seed) statt echter Daten nutzen
#   scripts/local.sh status   Konfiguration und Datenbestand anzeigen
#   scripts/local.sh run-all  alle Beispielinstanzen parallel starten
#
# Beispielinstanzen (fiktive Vereine unter examples/instanzen/<name>/): mit
# INSTANCE=<name> wirkt jeder Befehl auf diese Instanz, Daten in ./local/<name>/.
# instance.env überschreibt die Grundwerte, assets/ wird INSTANCE_ASSETS_DIR,
# seed.sql läuft einmal nach den ersten Migrationen; das Admin-Konto wird
# erzeugt (Zugang in local/<name>/admin-zugang.txt).
#
# Make-Kurzformen: make local-setup | local-build | local-run | local-admin | local-demo
#                  make beispiel-setup [V=<name>] | beispiel-run [V=<name>]
#
# Umgebung: PORT (Default 8080 bzw. aus instance.env), LOCAL_DIR, INSTANCE.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
INSTANCES_DIR="$REPO_ROOT/examples/instanzen"
INSTANCE="${INSTANCE:-}"
INSTANCE_DIR=""
if [ -n "$INSTANCE" ]; then
  INSTANCE_DIR="$INSTANCES_DIR/$INSTANCE"
  if [ ! -f "$INSTANCE_DIR/instance.env" ]; then
    echo "Abbruch: unbekannte Instanz '$INSTANCE' (vorhanden: $(ls "$INSTANCES_DIR" | tr '\n' ' '))" >&2
    exit 1
  fi
  LOCAL_DIR="${LOCAL_DIR:-$REPO_ROOT/local/$INSTANCE}"
fi
LOCAL_DIR="${LOCAL_DIR:-$REPO_ROOT/local}"
ENV_FILE="$LOCAL_DIR/env"
BIN="$REPO_ROOT/bin/teamwerk-local"
GO="$(command -v /usr/local/go/bin/go || command -v go || true)"

say() { printf '\033[1m==> %s\033[0m\n' "$*"; }
die() { printf 'Abbruch: %s\n' "$*" >&2; exit 1; }
rel() { echo "${1#"$REPO_ROOT"/}"; }

check_tools() {
  [ -n "$GO" ] || die "Go fehlt (https://go.dev/dl/)"
  command -v node >/dev/null || die "Node.js fehlt"
  command -v pnpm >/dev/null || die "pnpm fehlt (corepack enable && corepack prepare pnpm@latest --activate)"
  command -v openssl >/dev/null || die "openssl fehlt"
  command -v python3 >/dev/null || die "python3 fehlt (Changelog beim Build)"
}

# Liest die lokale Env in die aktuelle Shell. Das Binary läuft mit cwd=LOCAL_DIR,
# damit godotenv keine Entwickler-.env aus dem Repo nachlädt und alle relativen
# Pfade unter local/ landen.
load_env() {
  [ -f "$ENV_FILE" ] || die "$ENV_FILE fehlt — erst 'scripts/local.sh setup'"
  set -a
  # shellcheck disable=SC1090
  . "$ENV_FILE"
  set +a
}

tw() { (cd "$LOCAL_DIR" && "$BIN" "$@"); }

# Wert aus der instance.env der gewählten Beispielinstanz.
instance_val() { grep -h "^$1=" "$INSTANCE_DIR/instance.env" 2>/dev/null | tail -n1 | cut -d= -f2-; }

write_env() {
  if [ -f "$ENV_FILE" ]; then
    say "$(rel "$ENV_FILE") existiert — bleibt unverändert"
    return
  fi
  say "Lege $(rel "$ENV_FILE") an"
  mkdir -p "$LOCAL_DIR"
  chmod 700 "$LOCAL_DIR"
  local port="${PORT:-}" vapid
  if [ -z "$port" ] && [ -n "$INSTANCE" ]; then port="$(instance_val PORT)"; fi
  port="${port:-8080}"
  vapid="$("$BIN" gen-vapid)"
  umask 077
  cat > "$ENV_FILE" <<EOF
# Lokale TeamWERK-Instanz (scripts/local.sh). Pfade relativ zu $(rel "$LOCAL_DIR")/.
# Vollständige Liste aller Schlüssel: .env.example
PORT=$port
# Nur an localhost binden; leer = auch aus dem lokalen Netz erreichbar.
LISTEN_HOST=127.0.0.1
BASE_URL=http://localhost:$port
JWT_SECRET=$(openssl rand -base64 48 | tr -d '\n')
# Signiert die zeitlich begrenzten Video-Streaming-Links.
VIDEO_STREAM_SECRET=$(openssl rand -base64 48 | tr -d '\n')
DB_PATH=./teamwerk.db
AUDIT_DB_PATH=./audit.db
UPLOAD_DIR=./storage/uploads
FILES_DIR=./storage/files
MEDIA_DIR=./storage/media
BEITRAGSLAUF_DIR=./storage/beitragslauf-protokolle
TRAINING_DIARY_DIR=./storage/training-diary
BWHV_REPORT_DIR=./storage/bwhv-reports
VIDEO_ENCODER_DIR=./storage/video-encoder
VIDEO_STORAGE_DIR=./storage/videos
MATCH_REPORT_IMAGE_DIR=./storage/match-report-images
HSTS_ENABLED=false
LOG_FORMAT=text

# Vereinsidentität
CLUB_NAME="Mein Verein e. V."
CLUB_SHORT="Mein Verein"
SUPPORT_EMAIL=

# Kein Mailversand, solange kein SMTP eingetragen ist. Zum Aktivieren
# MAILER_DISABLED leeren und SMTP_* setzen.
MAILER_DISABLED=true
SMTP_HOST=
SMTP_PORT=587
SMTP_USER=
SMTP_PASS=
SMTP_FROM=

# Push (lokal nur in Chrome/Firefox auf localhost)
$vapid

# Abrufe nach außen: BWHV-Verbandsdaten (0 = aus) und Hallen-Geocoding (off = aus).
# Für den Verbandsabruf z. B. BWHV_ORG_ID=216 setzen.
BWHV_ORG_ID=0
GEOCODER_URL=off
EOF
  if [ -n "$INSTANCE" ]; then
    {
      echo
      echo "# -- Beispielinstanz $INSTANCE ($(rel "$INSTANCE_DIR")/instance.env)"
      echo "# Spätere Zeilen überschreiben die Grundwerte oben."
      grep -v '^PORT=' "$INSTANCE_DIR/instance.env"
      if [ -d "$INSTANCE_DIR/assets" ]; then echo "INSTANCE_ASSETS_DIR=$INSTANCE_DIR/assets"; fi
    } >> "$ENV_FILE"
  fi
}

build() {
  check_tools
  say "Abhängigkeiten (pnpm install)"
  pnpm -C "$REPO_ROOT/web" install --frozen-lockfile
  say "Frontend bauen"
  (cd "$REPO_ROOT" && git log --format="%ad|%s" --date=format:"%d.%m.%Y" --no-merges 2>/dev/null \
    | grep -E "\|(feat|fix)(\([^)]*\))?:" \
    | python3 scripts/gen-changelog.py > web/public/CHANGELOG.md) || true
  pnpm -C "$REPO_ROOT/web" build
  say "Binary bauen → $(rel "$BIN")"
  local hash
  hash="$(git -C "$REPO_ROOT" rev-parse --short HEAD 2>/dev/null || echo local)"
  (cd "$REPO_ROOT" && "$GO" build -ldflags "-X 'main.buildHash=$hash'" -o "$BIN" ./cmd/teamwerk)
}

migrate() {
  load_env
  mkdir -p "$LOCAL_DIR/storage"/{uploads,files,media,beitragslauf-protokolle,training-diary,bwhv-reports,video-encoder,videos,match-report-images}
  say "Migrationen anwenden"
  tw migrate up
  apply_seed
}

# seed.sql einer Beispielinstanz genau einmal einspielen (INSERT OR IGNORE —
# was danach in der App geändert wird, bleibt erhalten).
apply_seed() {
  if [ -z "$INSTANCE" ] || [ ! -f "$INSTANCE_DIR/seed.sql" ] || [ -f "$LOCAL_DIR/.seed-applied" ]; then
    return 0
  fi
  if ! command -v sqlite3 >/dev/null; then
    echo "Hinweis: sqlite3 fehlt — $(rel "$INSTANCE_DIR")/seed.sql nicht eingespielt" >&2
    return 0
  fi
  say "Einstellungen der Instanz einspielen ($(rel "$INSTANCE_DIR")/seed.sql)"
  sqlite3 "$LOCAL_DIR/${DB_PATH#./}" < "$INSTANCE_DIR/seed.sql"
  touch "$LOCAL_DIR/.seed-applied"
}

create_admin() {
  load_env
  local email="${EMAIL:-}" name="${NAME:-}" pw="${PASSWORD:-}"
  if [ -n "$INSTANCE" ] && [ -z "$email" ]; then
    # Beispielinstanz: Zugang erzeugen statt fragen.
    email="admin@$INSTANCE.example"
    name="${name:-Admin}"
    [ -n "$pw" ] || pw="$(openssl rand -base64 24 | tr -d '/+=\n')"
    (umask 077 && printf 'URL:      %s\nE-Mail:   %s\nPasswort: %s\n' "$BASE_URL" "$email" "$pw" > "$LOCAL_DIR/admin-zugang.txt")
    echo "Admin-Zugang: $(rel "$LOCAL_DIR")/admin-zugang.txt"
  fi
  [ -n "$email" ] || read -r -p "Admin-E-Mail: " email
  [ -n "$name" ] || read -r -p "Anzeigename [Admin]: " name
  if [ -z "$pw" ]; then
    read -r -s -p "Passwort (mind. 12 Zeichen): " pw; echo
  fi
  # Passwort über die Umgebung, nicht als Argument (sonst in `ps` sichtbar).
  (cd "$LOCAL_DIR" && CREATE_ADMIN_PASSWORD="$pw" "$BIN" create-admin --db "$DB_PATH" --email="$email" --name="${name:-Admin}")
}

has_users() {
  load_env
  [ -f "$LOCAL_DIR/$DB_PATH" ] || return 1
  command -v sqlite3 >/dev/null || return 1
  [ "$(sqlite3 "$LOCAL_DIR/$DB_PATH" 'SELECT COUNT(*) FROM users' 2>/dev/null || echo 0)" -gt 0 ]
}

run() {
  [ -x "$BIN" ] || build
  migrate
  load_env
  # Scheduler (Erinnerungen, Retention, WAL-Checkpoint) läuft auf dem Server per
  # Cron jede Minute — lokal als Schleife neben dem Server.
  (
    while sleep 60; do tw scheduler:run >>"$LOCAL_DIR/scheduler.log" 2>&1 || true; done
  ) &
  local sched=$!
  trap 'kill $sched 2>/dev/null || true' EXIT INT TERM
  say "${CLUB_SHORT:-TeamWERK} läuft auf $BASE_URL  (Strg+C beendet; Scheduler-Log: $(rel "$LOCAL_DIR")/scheduler.log)"
  tw
}

demo() {
  [ -x "$BIN" ] || build
  load_env
  say "Demo-Datenbank neu aufsetzen ($(rel "$LOCAL_DIR")/demo.db)"
  tw dev-seed --db=./demo.db
  perl -pi -e 's#^DB_PATH=.*#DB_PATH=./demo.db#' "$ENV_FILE"
  echo "DB_PATH in $(rel "$ENV_FILE") zeigt jetzt auf ./demo.db; zurück: DB_PATH=./teamwerk.db"
}

status() {
  load_env
  echo "Env:      $ENV_FILE"
  echo "Binary:   $BIN $( [ -x "$BIN" ] && echo '(vorhanden)' || echo '(fehlt)')"
  echo "Verein:   ${CLUB_NAME:-}"
  echo "Adresse:  $BASE_URL"
  echo "DB:       $LOCAL_DIR/${DB_PATH#./}"
  if command -v sqlite3 >/dev/null && [ -f "$LOCAL_DIR/$DB_PATH" ]; then
    echo "Nutzer:   $(sqlite3 "$LOCAL_DIR/$DB_PATH" 'SELECT COUNT(*) FROM users')"
    echo "Mitglieder: $(sqlite3 "$LOCAL_DIR/$DB_PATH" 'SELECT COUNT(*) FROM members')"
  fi
}

setup() {
  check_tools
  # SKIP_BUILD=1: vorhandenes Binary nutzen (beispiel-setup baut nur einmal).
  if [ -n "${SKIP_BUILD:-}" ] && [ -x "$BIN" ]; then :; else build; fi
  write_env
  migrate
  if has_users; then
    say "Datenbank hat bereits Nutzer — kein neuer Admin"
  else
    say "Admin-Konto anlegen"
    create_admin
  fi
  load_env
  if [ -n "$INSTANCE" ]; then
    say "Fertig. Starten mit: make beispiel-run V=$INSTANCE   →  $BASE_URL"
  else
    say "Fertig. Starten mit: make local-run   →  $BASE_URL"
  fi
}

# Alle Beispielinstanzen gleichzeitig, je mit eigenem Port aus instance.env.
run_all() {
  [ -x "$BIN" ] || build
  local n
  for d in "$INSTANCES_DIR"/*/; do
    n="$(basename "$d")"
    [ -f "$REPO_ROOT/local/$n/env" ] || SKIP_BUILD=1 INSTANCE="$n" "$0" setup
  done
  trap 'kill 0' INT TERM
  for d in "$INSTANCES_DIR"/*/; do
    n="$(basename "$d")"
    INSTANCE="$n" "$0" run 2>&1 | sed -u "s/^/[$n] /" &
  done
  wait
}

case "${1:-}" in
  setup) setup ;;
  build) build ;;
  run) run ;;
  admin) create_admin ;;
  demo) demo ;;
  status) status ;;
  run-all) run_all ;;
  *) sed -n '2,26p' "$0" | sed 's/^# \{0,1\}//'; exit 1 ;;
esac
