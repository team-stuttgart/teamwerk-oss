#!/usr/bin/env bash
# Lädt die TeamWERK-VideoAnalyse (früher SpielWERK) eines GitHub-Releases auf den TeamWERK-Server (Change
# spielwerk-analyse). Ausgeliefert wird sie dort über GET /api/spielwerk/downloads.
# Quelle ist ein öffentliches Repository: es braucht kein Token.
#
# Aufrufer: `make publish-videoanalyse` (alt: `make publish-spielwerk`).
#
#   REMOTE=<ssh-ziel> REPO=<owner>/<repo> [TAG=vX.Y.Z] [ENV_FILE=/etc/teamwerk/env] \
#     [DEFAULT_DIR=/var/lib/teamwerk/spielwerk] deploy/publish-spielwerk.sh
#
# Ohne TAG gilt das neueste Release. Das Zielverzeichnis kommt aus
# SPIELWERK_DIR in ENV_FILE auf dem Server, sonst DEFAULT_DIR. Der Tausch ist
# atomar (Verzeichnis.new befüllen, dann umbenennen): nie wird eine Mischung
# aus alter und neuer Version ausgeliefert.
set -euo pipefail

: "${REMOTE:?REMOTE (SSH-Ziel) fehlt}"
: "${REPO:?SPIELWERK_REPO (owner/repo) fehlt, in .env setzen}"
ENV_FILE="${ENV_FILE:-/etc/teamwerk/env}"
DEFAULT_DIR="${DEFAULT_DIR:-/var/lib/teamwerk/spielwerk}"
TAG="${TAG:-$(gh release view -R "$REPO" --json tagName -q .tagName)}"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Lade TeamWERK-VideoAnalyse von $REPO $TAG …"
# teamwerk-videoanalyse-<v>-…: ab 0.3.0; spielwerk-<v>-…: davor
gh release download "$TAG" -R "$REPO" -p 'teamwerk-videoanalyse-*' -p 'spielwerk-*' -D "$tmp"
# Nur, was der Server ausliefert (Whitelist in spielwerk_downloads.go): macOS für
# Apple Silicon und Intel (ZIP/DMG), Windows x64 (ZIP).
for f in "$tmp"/*; do
  case "$(basename "$f")" in
    spielwerk-*-macos-arm64.zip|spielwerk-*-macos-arm64.dmg) ;;
    spielwerk-*-macos-x64.zip|spielwerk-*-macos-x64.dmg) ;;
    spielwerk-*-windows-x64.zip) ;;
    teamwerk-videoanalyse-*-macos-arm64.zip|teamwerk-videoanalyse-*-macos-x64.zip) ;;
    teamwerk-videoanalyse-*-windows-x64.zip) ;;
    *) rm -f "$f" ;;
  esac
done
if [ -z "$(ls "$tmp")" ]; then
  echo "Release $TAG hat keine App-Dateien (macos-arm64, macos-x64, windows-x64)." >&2
  exit 1
fi
echo "Assets: $(cd "$tmp" && ls | tr '\n' ' ')"
printf '%s\n' "$TAG" > "$tmp/VERSION"

# Staging per mktemp (0700): ein fester /tmp-Pfad ließe sich von einem anderen
# Nutzer vorab anlegen und mit eigenen Dateien bestücken.
STAGE=$(ssh -o BatchMode=yes "$REMOTE" 'mktemp -d /tmp/teamwerk-spielwerk.XXXXXXXX')
case "$STAGE" in /tmp/teamwerk-spielwerk.*) ;; *) echo "Unerwartetes Staging-Verzeichnis: $STAGE" >&2; exit 1 ;; esac
scp -q -o BatchMode=yes "$tmp"/* "$REMOTE:$STAGE/"

# shellcheck disable=SC2087  # Variablen werden bewusst lokal in die Kommandozeile gesetzt.
ssh -o BatchMode=yes "$REMOTE" "ENV_FILE='$ENV_FILE' DEFAULT_DIR='$DEFAULT_DIR' STAGE='$STAGE' bash -s" <<'REMOTE_SCRIPT'
set -euo pipefail
dir=$(sudo grep -E '^SPIELWERK_DIR=' "$ENV_FILE" | cut -d= -f2- || true)
dir=${dir:-$DEFAULT_DIR}
case "$dir" in /*) ;; *) echo "SPIELWERK_DIR muss absolut sein: $dir" >&2; exit 1 ;; esac
sudo rm -rf "$dir.new" "$dir.old"
sudo mkdir -p "$dir.new"
sudo install -o www-data -g www-data -m 0644 "$STAGE"/* "$dir.new/"
sudo chown www-data:www-data "$dir.new"
if [ -d "$dir" ]; then sudo mv "$dir" "$dir.old"; fi
sudo mv "$dir.new" "$dir"
sudo rm -rf "$dir.old" "$STAGE"
echo "Veröffentlicht nach $dir:"
ls -l "$dir"
REMOTE_SCRIPT
