#!/bin/sh
# Sichtbarkeits-Wächter (Change opensource-1-pii-cleanup, Abschnitt 6): rot,
# wenn das Repository öffentlich ist, ohne dass docs/development/publication-checklist.md das
# Gate „Veröffentlichung“ als bestanden ausweist. Verhindert nichts, macht den
# Zustand aber bei jedem CI-Lauf sichtbar — am 11.10.2026 war das Repo fünf
# Monate unbemerkt öffentlich.
#
# Umgebung: GITHUB_REPOSITORY + GH_TOKEN (in CI gesetzt), oder VISIBILITY
# direkt (Tests). CHECKLIST überschreibt den Pfad der Checkliste.
# Tests: internal/arch/visibility_gate_test.go.
set -eu

CHECKLIST="${CHECKLIST:-docs/development/publication-checklist.md}"
if [ -z "${VISIBILITY:-}" ]; then
	VISIBILITY=$(gh api "repos/$GITHUB_REPOSITORY" --jq .visibility)
fi
echo "Sichtbarkeit: $VISIBILITY"

case "$VISIBILITY" in
private | internal)
	exit 0
	;;
public)
	if grep -qx 'Gate „Veröffentlichung“: bestanden' "$CHECKLIST" 2>/dev/null; then
		echo "Öffentlich mit bestandenem Gate ($CHECKLIST)."
		exit 0
	fi
	echo "::error::Repository ist ÖFFENTLICH, aber $CHECKLIST weist das Gate „Veröffentlichung“ nicht als bestanden aus. Sofort privat stellen und den Prüfweg (docs/development/pii-audit.md) durchlaufen."
	exit 1
	;;
*)
	echo "::error::Unbekannte Sichtbarkeit '$VISIBILITY'"
	exit 1
	;;
esac
