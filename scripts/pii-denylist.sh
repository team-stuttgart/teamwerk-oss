#!/bin/sh
# Erzeugt die Namensliste für scripts/pii-scan.sh aus den echten Mitglieds- und
# Nutzerdaten. Die Liste ist selbst personenbezogen und liegt deshalb nur
# lokal (Modus 600) AUSSERHALB des Repos.
#
#   pii-denylist.sh --remote <ssh-host>   liest /var/lib/teamwerk/teamwerk.db (read-only)
#   pii-denylist.sh --db <pfad>           liest eine lokale DB
#
# Ausnahmen (öffentlich gewollte Namen wie Impressum/Datenschutz, Funktions-
# adressen) stehen zeilenweise in ~/.config/teamwerk/pii-allowlist.txt.

set -eu
export LC_ALL=en_US.UTF-8

DIR="$HOME/.config/teamwerk"
OUT="${TEAMWERK_PII_DENYLIST:-$DIR/pii-denylist.txt}"
ALLOW="$DIR/pii-allowlist.txt"

# Je Person mehrere Schreibweisen: "Vor Nach", "Nach, Vor", "Nach,Vor",
# SQL-/Go-Literale ('Vor','Nach' bzw. "Vor", "Nach") und zusammengezogen
# (VorNach/NachVor, wie in Dateinamen von SEPA-Mandaten).
SQL="
WITH p AS (
  SELECT trim(first_name) f, trim(last_name) l FROM members
  UNION SELECT trim(first_name), trim(last_name) FROM users
)
SELECT f||' '||l FROM p WHERE length(f)>1 AND length(l)>1
UNION SELECT l||', '||f FROM p WHERE length(f)>1 AND length(l)>1
UNION SELECT l||','||f FROM p WHERE length(f)>1 AND length(l)>1
UNION SELECT f||''','''||l FROM p WHERE length(f)>1 AND length(l)>1
UNION SELECT f||'\", \"'||l FROM p WHERE length(f)>1 AND length(l)>1
UNION SELECT replace(f||l,' ','') FROM p WHERE length(f)>2 AND length(l)>2
UNION SELECT replace(l||f,' ','') FROM p WHERE length(f)>2 AND length(l)>2
UNION SELECT lower(email) FROM users WHERE email LIKE '%@%'
UNION SELECT lower(recovery_email) FROM users WHERE recovery_email LIKE '%@%'
UNION SELECT trim(street) FROM members WHERE length(trim(street))>5
UNION SELECT trim(street) FROM users WHERE length(trim(street))>5;
"

case "${1:-}" in
--remote) rows=$(printf '%s' "$SQL" | env -u LC_ALL ssh "$2" "sudo sqlite3 -readonly /var/lib/teamwerk/teamwerk.db") ;;
--db) rows=$(printf '%s' "$SQL" | sqlite3 -readonly "$2") ;;
*)
	echo "Aufruf: $0 --remote <ssh-host> | --db <pfad>" >&2
	exit 2
	;;
esac

mkdir -p "$DIR"
chmod 700 "$DIR"
[ -f "$ALLOW" ] || : >"$ALLOW"
umask 077
printf '%s\n' "$rows" | grep -v '^$' | grep -vixF -f "$ALLOW" | sort -u >"$OUT"
chmod 600 "$OUT"
echo "Namensliste: $OUT ($(wc -l <"$OUT" | tr -d ' ') Einträge, Ausnahmen: $ALLOW)"
