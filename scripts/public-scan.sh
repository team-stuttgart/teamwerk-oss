#!/usr/bin/env bash
# public-scan.sh — Gate: der Tree, der ins öffentliche Repo geht, enthält keine
# Host-, Provider- oder Vereinswerte einer konkreten Instanz
# (Change opensource-5-deploy-portabilitaet).
#
# Geprüft werden alle getrackten Dateien außer den Pfaden aus
# scripts/public-exclude.txt. Erlaubte Fundstellen stehen mit Begründung in
# scripts/public-scan-allow.txt. Ausgabe: Datei und Zeile, nie mehr.
#
# Aufruf: scripts/public-scan.sh [Repo-Wurzel]   Exit 1 bei Treffern.
set -euo pipefail

root="${1:-$(git rev-parse --show-toplevel)}"
cd "$root"

# Muster und Ausschlussliste liegen in eigenen Dateien
# (scripts/public-scan-patterns.txt, scripts/public-exclude.txt), die selbst
# nicht ins Basis-Repo gehen: sie verraten, wonach gesucht wird. Fehlt der
# Musterkatalog (z. B. im Basis-Repo), gibt es nichts zu prüfen.
PATTERNS_FILE="${PUBLIC_SCAN_PATTERNS:-scripts/public-scan-patterns.txt}"
if [ ! -f "$PATTERNS_FILE" ]; then
  echo "public-scan: kein Musterkatalog ($PATTERNS_FILE) — übersprungen"
  exit 0
fi
PATTERNS_I=$(grep -v -E '^[[:space:]]*(#|$)' "$PATTERNS_FILE" | grep -v '^cs:' | paste -sd'|' - || true)
PATTERNS_CS=$(grep -E '^cs:' "$PATTERNS_FILE" | sed 's/^cs://' | paste -sd'|' - || true)

excludes=()
while IFS= read -r line; do
  case "$line" in ''|'#'*) continue ;; esac
  case "$line" in */) line="$line**" ;; esac
  excludes+=(":(exclude,glob)$line")
done < <(cat scripts/public-exclude.txt 2>/dev/null || true)

hits=$( { [ -z "$PATTERNS_I" ] || git grep -I -n -i -E "$PATTERNS_I" -- . "${excludes[@]}" || true
          [ -z "$PATTERNS_CS" ] || git grep -I -n -E "$PATTERNS_CS" -- . "${excludes[@]}" || true; } | cut -d: -f1,2 | sort -u)

allow_re=$(grep -v -E '^[[:space:]]*(#|$)' scripts/public-scan-allow.txt 2>/dev/null | cut -f1 | paste -sd'|' - || true)
if [ -n "$allow_re" ] && [ -n "$hits" ]; then
  hits=$(printf '%s\n' "$hits" | awk -F: -v re="$allow_re" '$1 !~ re' || true)
fi

if [ -n "$hits" ]; then
  echo "public-scan: Host-/Vereinswerte im öffentlichen Tree:" >&2
  printf '  %s\n' $hits >&2
  echo "Werte in Konfiguration/overlay verschieben oder mit Begründung in scripts/public-scan-allow.txt aufnehmen." >&2
  exit 1
fi
echo "public-scan: sauber"
