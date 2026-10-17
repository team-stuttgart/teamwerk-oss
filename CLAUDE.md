# CLAUDE.md

Guidance for Claude Code working in this repository.

## Hard Rules

- **`pnpm`, nie `npm`** für alle Frontend-/npm-Operationen.
- **Go 1.26+** für alle Go-Befehle (go.mod: `go 1.26.0`). `/usr/local/go/bin/go` (1.25 als Bootstrap) zieht via `GOTOOLCHAIN` automatisch die 1.26-Toolchain; ein global exportiertes `GOROOT=/usr/local/go` muss dafür ungesetzt sein (sonst „version does not match"-Fehler).
- **Nur `brand-*`-Tokens**, keine Raw-Tailwind-Farben (`bg-gray-50`, `text-red-600`, …).
- **Keine Unicode-Icons/Emojis in JSX** — `lucide-react`.
- **Jede Mutations-Route ruft `h.hub.Broadcast(...)`**, das Frontend abonniert mit `useLiveUpdates` (siehe Gotcha SSE).
- **Jede neue Route bekommt Tests** (Happy-Path + Fehlerfall).
- **Kein ORM** — direktes `database/sql`.
- **Nie personenbezogene Daten oder Secrets ins Repo** — weder in Code, Tests, Specs, Doku noch in Commit-Messages/PR-Texten. Keine echten Namen, Geburtsdaten, Kontaktdaten oder Mitgliedsnummern, auch nicht als „Realfall“ oder „Prod: …“; stattdessen Pseudonyme (Max Mustermann). Die Hooks `pre-commit`/`commit-msg`/`pre-push` prüfen das über `scripts/pii-scan.sh` gegen eine Namensliste außerhalb des Repos (`make pii-denylist`).

**Empfehlung (keine Pflicht):** Für Live-Analyse von Browser-Verhalten (Scroll/Layout/Decode/Focus) ist **Chrome DevTools MCP** der schnellste Weg — jsdom/Vitest sehen diese Klasse strukturell nicht (Beispiel: der `chat-open-at-unread`-Scroll-Bug war JS-korrekt + alle Vitest grün, aber live in Chrome sichtbar). Für Regressionsschutz solcher Fälle → Playwright-E2E (`make test-e2e`, siehe `docs/agent/07-testing.md`).

---

## Kapitel

Die folgenden Themen sind je in einer eigenen Datei unter `docs/agent/` abgelegt und
werden hier per `@`-Import vollständig in den Kontext geladen (eine Datei = ein Thema).

**Domänen-Gotchas** liegen unter `docs/agent/domains/` und werden **nicht** importiert.
Bevor du Code in einem Bereich änderst, lies die zugehörige Datei — welche, sagt der
Index in `06-gotchas.md`.

**Context — Was & Wie**

@docs/agent/01-overview.md
@docs/agent/02-workflow.md
@docs/agent/03-go.md
@docs/agent/04-api-db.md
@docs/agent/05-frontend.md
@docs/agent/06-gotchas.md

**Constraints — mechanisch erzwungen**

@docs/agent/07-testing.md
@docs/agent/08-verification.md

**Process — Spezifikation & Betrieb**

@docs/agent/09-openspec.md
@docs/agent/10-deployment.md
