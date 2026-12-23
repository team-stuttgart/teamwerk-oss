#!/usr/bin/env bash
# TeamWERK — Prüfweg vor jeder Veröffentlichung eines Repos (Change
# opensource-1-pii-cleanup, docs/development/pii-audit.md).
#
# Prüft die GESAMTE Historie (alle Refs, nicht nur den Tree) auf
#   1. Pfade: Datenbanken, Dumps, storage/
#   2. Inhalte: SQLite-Dateikopf unter beliebigem Namen
#   3. Namen/Adressen realer Personen aus der lokalen Namensliste
#      (make pii-denylist, liegt außerhalb des Repos)
#   4. Mailadressen bei Endkunden-Providern außerhalb von testdata/
#
# Ausgegeben werden NUR Fundorte (Pfad, Blob-ID, Anzahl) — nie der gefundene
# Text, damit die Ausgabe selbst keine personenbezogenen Daten enthält und in
# Tickets oder Chats kopiert werden darf.
#
# Aufruf im zu prüfenden Klon:  scripts/pii-audit.sh   (bash, ripgrep)
# Exit 0 = kein Fund, 1 = Fund, 2 = Namensliste fehlt.

set -euo pipefail
TAB=$'\t'
export LC_ALL=en_US.UTF-8

DENYLIST="${TEAMWERK_PII_DENYLIST:-$HOME/.config/teamwerk/pii-denylist.txt}"
[ -f "$DENYLIST" ] || { echo "✗ Namensliste fehlt: $DENYLIST (make pii-denylist)" >&2; exit 2; }
command -v rg >/dev/null 2>&1 || { echo "✗ ripgrep (rg) wird benötigt" >&2; exit 2; }

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
FOUND=0

# blob-id → erster Pfad, unter dem der Blob in der Historie vorkommt.
git rev-list --objects --all | git cat-file --batch-check='%(objecttype) %(objectname) %(rest)' |
	awk '$1=="blob" && !seen[$2]++ {p=$3; for(i=4;i<=NF;i++) p=p" "$i; print $2"\t"p}' >"$WORK/blobs.tsv"
echo "Historie: $(wc -l <"$WORK/blobs.tsv" | tr -d ' ') Blobs über alle Refs"

echo "== 1. Pfade"
# storage/ nur auf oberster Ebene (Upload-Ablage); Migrationen auch unter ihrem
# früheren Pfad migrations/ sind Schema, keine Daten.
cut -f2 "$WORK/blobs.tsv" | grep -E '(\.db($|[.-])|\.sqlite|\.sql$|^storage/)' |
	grep -vE '((^|/)migrations/[0-9]+_[A-Za-z0-9_]+\.(up|down)\.sql$|(^deploy/|^overlay/[^/]+/deploy/)stammverein-mapping-[a-z]+\.sql$)' |
	sed 's/^/  Pfad: /' | tee "$WORK/p1" || true
[ -s "$WORK/p1" ] && FOUND=1 || true

echo "== 2. SQLite-Inhalt"
mkdir "$WORK/b"
cut -f1 "$WORK/blobs.tsv" | while read -r id; do
	git cat-file blob "$id" >"$WORK/b/$id"
	if [ "$(head -c 15 "$WORK/b/$id" | LC_ALL=C tr -d '\000')" = "SQLite format 3" ]; then
		echo "  SQLite: $id $(grep "^$id" "$WORK/blobs.tsv" | cut -f2)"
	fi
done | tee "$WORK/p2"
[ -s "$WORK/p2" ] && FOUND=1 || true

# Scanner und sein Test enthalten Muster absichtlich.
skip_self() { grep -vE "${TAB}(scripts/pii-(scan|audit)\.sh|internal/arch/piiscan_test\.go)\$" || true; }

echo "== 3. Namen und Adressen aus der Namensliste"
{ rg --no-config -i -w -F -c -f "$DENYLIST" "$WORK/b" 2>/dev/null || true; } | sed "s#^$WORK/b/##" | sort >"$WORK/hits"
join -t "$TAB" -1 1 -2 1 <(sed 's/:/\t/' "$WORK/hits") <(sort "$WORK/blobs.tsv") 2>/dev/null |
	awk -F'\t' '{print $1"\t"$3"\t"$2}' | skip_self | awk -F'\t' '{printf "  Treffer: %s×  %s  (%s)\n", $3, $2, $1}' | tee "$WORK/p3"
[ -s "$WORK/p3" ] && FOUND=1 || true

echo "== 4. Mailadressen bei Endkunden-Providern (außerhalb testdata/)"
# Gewollt öffentliche Adressen (Maintainer, Funktionsadressen) stehen in der
# lokalen Allowlist. Adressen werden nur gezählt, nie ausgegeben.
ALLOW="${TEAMWERK_PII_ALLOWLIST:-$HOME/.config/teamwerk/pii-allowlist.txt}"
: >"$WORK/empty-allow"
[ -f "$ALLOW" ] || ALLOW="$WORK/empty-allow"
{ rg --no-config -i -o '[A-Za-z0-9._%+-]+@(gmail|googlemail|web|gmx|t-online|outlook|hotmail|live|yahoo|icloud|me|freenet|arcor|posteo|mailbox|aol)\.[a-z]{2,3}\b' "$WORK/b" 2>/dev/null || true; } |
	sed "s#^$WORK/b/##" | { grep -viF -f "$ALLOW" || true; } | cut -d: -f1 | sort | uniq -c |
	awk '{print $2"\t"$1}' >"$WORK/mails"
join -t "$TAB" -1 1 -2 1 "$WORK/mails" <(sort "$WORK/blobs.tsv") 2>/dev/null |
	awk -F'\t' '{print $1"\t"$3"\t"$2}' | { grep -vE "${TAB}testdata/" || true; } | skip_self |
	awk -F'\t' '{printf "  Mail: %s×  %s  (%s)\n", $3, $2, $1}' | tee "$WORK/p4"
[ -s "$WORK/p4" ] && FOUND=1 || true

echo ""
if [ "$FOUND" = 1 ]; then
	echo "✗ pii-audit: Funde (siehe oben). Inhalte nur lokal prüfen: git cat-file blob <id>"
	exit 1
fi
echo "✓ pii-audit: kein Fund in der gesamten Historie."
