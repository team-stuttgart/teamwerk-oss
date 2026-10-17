#!/bin/sh
# TeamWERK — Schutz vor personenbezogenen Daten und Secrets im Repo.
#
# Prüft hinzugefügte Zeilen gegen
#   1. die Namens-/Adressliste echter Mitglieder AUSSERHALB des Repos
#      ($TEAMWERK_PII_DENYLIST, Default ~/.config/teamwerk/pii-denylist.txt,
#      erzeugt mit `make pii-denylist`) — die Liste ist selbst PII und darf nie
#      ins Repo,
#   2. Secret-Muster (Private Keys, Tokens, gesetzte Env-Secrets),
#   3. verbotene Dateitypen (Datenbanken, .env, Schlüssel, Bundles), Uploads
#      unter storage/ und Fotos außerhalb der freigegebenen Bildordner,
#   4. Inhalte unabhängig vom Dateinamen: SQLite-Datenbanken (Dateikopf),
#      SQL-Dumps von Personentabellen, IBANs mit gültiger Prüfziffer (außer
#      den dokumentierten Beispiel-IBANs in IBAN_ALLOWLIST).
#
# Aufrufe:
#   pii-scan.sh --staged            gestagete Änderungen (pre-commit)
#   pii-scan.sh --message <datei>   Commit-Message (commit-msg)
#   pii-scan.sh --range <a>..<b>    Diffs + Messages eines Bereichs (pre-push)
#
# Exit 1 bei Fund. Testdaten immer mit erfundenen Namen (Max Mustermann, …).
# Notausgang TEAMWERK_PII_SKIP=1 überspringt alles mit sichtbarer Warnung —
# nur für bewusst geprüfte Ausnahmen, nie für echte Daten.
# Tests: internal/arch/piiscan_test.go.

set -u
export LC_ALL=en_US.UTF-8

DENYLIST="${TEAMWERK_PII_DENYLIST:-$HOME/.config/teamwerk/pii-denylist.txt}"
SECRET_RE='-----BEGIN [A-Z ]*PRIVATE KEY-----|gh[pousr]_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{40,}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-ant-[A-Za-z0-9_-]{20,}|^[[:space:]]*(export[[:space:]]+)?(JWT_SECRET|VAPID_PRIVATE_KEY|SMTP_PASS|METRICS_TOKEN|DEPLOY_SSH_PRIVATE_KEY)=[^[:space:]<$]{12,}'
SECRET_PLACEHOLDER_RE='change-me|example|beispiel|placeholder|xxxx|dummy|test'
FORBIDDEN_FILE_RE='(\.db|\.sqlite3?|\.db-wal|\.db-shm|\.db\..*|\.pem|\.key|\.p12|\.pfx|\.bundle|(^|/)id_(rsa|ed25519|ecdsa)[^/]*|(^|/)\.env)$|^storage/'
# Fotos nur in Ordnern mit Marken-, Icon- und Schulungsbildern; ein Mitgliederfoto
# (storage/uploads/…) unter anderem Pfad fällt sonst durch keinen Namensfilter.
IMAGE_RE='\.(png|jpe?g|gif|webp|heic|heif|bmp|tiff?)$'
IMAGE_ALLOWED_RE='^(web/public/|web/icon-src/|docs/schulung/folien/img/|overlay/[^/]+/schulung/folien/img/|overlay/[^/]+/assets/|examples/instanzen/[^/]+/assets/|tools/video-encoder/|internal/mailer/assets/|testdata/)'
# SQL-Dump einer Personentabelle (Format von sqlite3 .dump: ohne Spaltenliste).
DUMP_RE='INSERT INTO "?(members|users|member_sensitive)"? VALUES'
# Dokumentierte Beispiel-IBANs (Lehrbuch-/Bankbeispiele), in Tests erlaubt.
# Die IBANs in testdata/ haben zufällige Prüfziffern und sind damit ungültig.
# Scanner und sein Test enthalten die Muster absichtlich.
SELF_RE='^(scripts/pii-scan\.sh|internal/arch/piiscan_test\.go):'
IBAN_ALLOWLIST='DE89370400440532013000 AT611904300234573201 CH9300762011623852957 DE02120300000000202051'

# report läuft am Ende von Pipelines (Subshell) — Funde deshalb über eine Datei.
FOUND=$(mktemp)
trap 'rm -f "$FOUND"' EXIT
report() { # $1 = Art, stdin = Fundzeilen
	while IFS= read -r line; do
		[ -n "$line" ] || continue
		echo "  [$1] $line" >&2
		echo x >>"$FOUND"
	done
}

# IBANs mit gültiger Prüfziffer (ISO 13616, mod 97) aus "ort:text"-Zeilen.
iban_hits() {
	awk -v allow=" $IBAN_ALLOWLIST " '
	function valid(s,   r, i, c, rem) {
		r = substr(s, 5) substr(s, 1, 4); rem = 0
		for (i = 1; i <= length(r); i++) {
			c = substr(r, i, 1)
			if (c ~ /[0-9]/) rem = (rem * 10 + c) % 97
			else rem = (rem * 100 + index("ABCDEFGHIJKLMNOPQRSTUVWXYZ", c) + 9) % 97
		}
		return rem == 1
	}
	{
		loc = $0; sub(/:.*/, "", loc); t = substr($0, length(loc) + 2)
		while (match(t, /[A-Z][A-Z][0-9][0-9]( ?[A-Z0-9][A-Z0-9][A-Z0-9][A-Z0-9])+( ?[A-Z0-9]+)?/)) {
			cand = substr(t, RSTART, RLENGTH); t = substr(t, RSTART + RLENGTH); gsub(/ /, "", cand)
			if (length(cand) >= 15 && length(cand) <= 34 && valid(cand) && index(allow, " " cand " ") == 0)
				print loc ": IBAN " substr(cand, 1, 4) "…"
		}
	}'
}

# Zeilen "datei:inhalt" aus einem Unified-Diff (nur hinzugefügte Zeilen).
added_lines() {
	awk '/^\+\+\+ b\//{f=substr($0,7);next} /^\+\+\+ /{f="";next} /^\+/{if(f!="")print f":"substr($0,2)}'
}

# ripgrep (Aho-Corasick) ist mit ~4000 Mustern um Größenordnungen schneller
# als grep -i; ohne rg bleibt es korrekt, nur langsamer.
match_denylist() {
	if command -v rg >/dev/null 2>&1; then
		rg --no-config -i -w -F -f "$DENYLIST" || true
	else
		grep -iwF -f "$DENYLIST" || true
	fi
}

check_text() { # stdin = "ort:text"-Zeilen
	tmp=$(mktemp)
	cat >"$tmp"
	if [ -f "$DENYLIST" ]; then
		# Der Scanner und sein Test (bewusst kontaminierte Fälle) melden sich nicht selbst.
		grep -vE "$SELF_RE" "$tmp" | match_denylist | cut -c1-200 | report "Personenbezug"
	fi
	grep -vE "$SELF_RE" "$tmp" | grep -E -- "$SECRET_RE" | grep -viE "$SECRET_PLACEHOLDER_RE" | sed -E 's/(.{40}).*/\1…/' | report "Secret"
	grep -vE "$SELF_RE" "$tmp" | grep -E -- "$DUMP_RE" | cut -d: -f1 | sort -u | sed 's/$/: SQL-Dump einer Personentabelle/' | report "Dump"
	grep -vE "$SELF_RE" "$tmp" | iban_hits | report "IBAN"
	rm -f "$tmp"
}

check_files() { # stdin = Dateinamen
	tmp=$(mktemp)
	cat >"$tmp"
	grep -E "$FORBIDDEN_FILE_RE" "$tmp" | grep -vE '(^|/)\.env\.example$' | report "Verbotene Datei"
	grep -iE "$IMAGE_RE" "$tmp" | grep -vE "$IMAGE_ALLOWED_RE" | report "Foto außerhalb der Bildordner"
	rm -f "$tmp"
}

# SQLite-Dateien am Dateikopf erkennen, egal wie sie heißen (der Vorfall vom
# 11.10.2026 waren Backup-Kopien unter unauffälligen Namen).
# $1 = Revision-Präfix für git show (":" = Index, "<commit>:" = Stand im Bereich).
check_content() { # stdin = Dateinamen
	while IFS= read -r f; do
		[ -n "$f" ] || continue
		head=$(git show "$1$f" 2>/dev/null | head -c 15 | LC_ALL=C tr -d '\000')
		[ "$head" = "SQLite format 3" ] && echo "$f: SQLite-Datenbank (Dateikopf)"
	done | report "Datenbank"
}

require_denylist() {
	[ -f "$DENYLIST" ] && return 0
	[ "${TEAMWERK_PII_SKIP_NAMES:-}" = "1" ] && {
		echo "⚠ pii-scan: Namensliste fehlt ($DENYLIST) — Namensprüfung bewusst übersprungen." >&2
		return 0
	}
	echo "✗ pii-scan: Namensliste fehlt: $DENYLIST" >&2
	echo "  Erzeugen mit:  make pii-denylist" >&2
	echo "  (Notausgang nur bewusst: TEAMWERK_PII_SKIP_NAMES=1)" >&2
	exit 1
}

if [ "${TEAMWERK_PII_SKIP:-}" = "1" ]; then
	echo "⚠ pii-scan: TEAMWERK_PII_SKIP=1 — Prüfung auf personenbezogene Daten und Secrets ÜBERSPRUNGEN." >&2
	exit 0
fi

case "${1:-}" in
--staged)
	require_denylist
	git diff --cached --name-only --diff-filter=AR | check_files
	git diff --cached --name-only --diff-filter=ACMR | check_content ":"
	git diff --cached -U0 --no-color --diff-filter=ACMR | added_lines | check_text
	;;
--message)
	require_denylist
	grep -v '^#' "$2" | sed 's/^/commit-message:/' | check_text
	;;
--range)
	require_denylist
	git diff --name-only --diff-filter=AR "$2" | check_files
	git diff --name-only --diff-filter=ACMR "$2" | check_content "${2##*..}:"
	git diff -U0 --no-color --diff-filter=ACMR "$2" | added_lines | check_text
	git log --format='%B' "$2" | sed 's/^/commit-message:/' | check_text
	;;
*)
	echo "Aufruf: $0 --staged | --message <datei> | --range <a>..<b>" >&2
	exit 2
	;;
esac

if [ -s "$FOUND" ]; then
	echo "" >&2
	echo "✗ pii-scan: personenbezogene Daten oder Secrets gefunden (siehe oben)." >&2
	echo "  Echte Namen/Daten durch Pseudonyme ersetzen (z. B. Max Mustermann)," >&2
	echo "  Secrets nur in .env bzw. /etc/teamwerk/env. Kein --no-verify." >&2
	exit 1
fi
exit 0
