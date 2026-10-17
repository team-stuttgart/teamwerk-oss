#!/usr/bin/env bash
# render-config.sh — erzeugt die nginx-Konfiguration einer Instanz aus den
# Vorlagen deploy/*.conf.example und den Werten aus der Konfiguration.
#
# Werte (Umgebung vor Env-Dateien; bei mehreren Dateien gewinnt die spätere):
#   BASE_URL       öffentliche Adresse der Instanz (Pflicht), z. B. https://teamwerk.example.org
#   PORT           Port des TeamWERK-Prozesses (Default 8080)
#   ANALYTICS_URL  optional, Matomo-Basis-URL; nur ihr Origin landet in der CSP
#   BETA_BASE_URL  optional, Adresse einer Beta-Instanz (rendert dann auch die Beta-Site)
#   BETA_PORT      Port der Beta-Instanz (Default 8081)
#
# Aufruf:  deploy/render-config.sh [ENV-DATEI …]   (Default: .env)
# Ausgabe: deploy/rendered/nginx-teamwerk.conf [, nginx-teamwerk-beta.conf] (gitignored)
set -euo pipefail

cd "$(dirname "$0")/.."

KEYS='BASE_URL|PORT|ANALYTICS_URL|BETA_BASE_URL|BETA_PORT'
# Werte aus der Umgebung haben Vorrang vor allen Dateien.
fromenv=" "
for k in ${KEYS//|/ }; do [ -n "${!k:-}" ] && fromenv+="$k "; done

files=("$@")
[ ${#files[@]} -eq 0 ] && files=(.env)
for f in "${files[@]}"; do
  [ -f "$f" ] || continue
  # Nur KEY=VALUE-Zeilen der bekannten Schlüssel übernehmen, nichts ausführen;
  # eine spätere Datei überschreibt eine frühere (wie im Makefile).
  while IFS='=' read -r key val; do
    case "$fromenv" in *" $key "*) continue ;; esac
    val="${val%\"}"; val="${val#\"}"
    export "$key=$val"
  done < <(grep -E "^($KEYS)=" "$f" || true)
done

host_of() { # https://a.b/c → a.b
  local u="${1#*://}"
  printf '%s' "${u%%/*}"
}

if [ -z "${BASE_URL:-}" ]; then
  echo "render-config: BASE_URL fehlt (in .env oder als Umgebungsvariable setzen)" >&2
  exit 1
fi

ANALYTICS_SRC=""
if [ -n "${ANALYTICS_URL:-}" ]; then
  scheme="${ANALYTICS_URL%%://*}"
  ANALYTICS_SRC=" ${scheme}://$(host_of "$ANALYTICS_URL")"
fi
export ANALYTICS_SRC

out="${RENDER_OUT:-deploy/rendered}"
mkdir -p "$out"

render() { # vorlage ziel domain port
  DOMAIN="$3" PORT="$4" envsubst '${DOMAIN} ${PORT} ${ANALYTICS_SRC}' < "$1" > "$2"
  if grep -qE '\$\{(DOMAIN|PORT|ANALYTICS_SRC)\}' "$2"; then
    echo "render-config: Platzhalter in $2 nicht ersetzt" >&2
    exit 1
  fi
  echo "  $2"
}

render deploy/nginx-teamwerk.conf.example "$out/nginx-teamwerk.conf" "$(host_of "$BASE_URL")" "${PORT:-8080}"
if [ -n "${BETA_BASE_URL:-}" ]; then
  render deploy/nginx-teamwerk-beta.conf.example "$out/nginx-teamwerk-beta.conf" \
    "$(host_of "$BETA_BASE_URL")" "${BETA_PORT:-8081}"
fi
