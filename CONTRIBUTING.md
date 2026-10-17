# Mitmachen bei TeamWERK

Danke für dein Interesse! Fehlerberichte, Verbesserungsvorschläge und Pull
Requests sind willkommen. Für Sicherheitslücken gilt [`SECURITY.md`](SECURITY.md),
für den Umgang miteinander der [Verhaltenskodex](CODE_OF_CONDUCT.md).

## Lokales Setup

Voraussetzungen: Go ≥ 1.26, Node ≥ 22 mit **pnpm** (nie npm), optional
`golangci-lint`, `sqlite3`, `xmllint` (SEPA-Schema-Test), `envsubst`.

```bash
cp .env.example .env     # JWT_SECRET setzen: openssl rand -base64 48
make init                # go mod tidy, pnpm install, Git-Hooks (.githooks)
go run ./cmd/teamwerk    # Backend :8080 (braucht cmd/teamwerk/web/dist — einmal `make build` oder `cd web && pnpm build`)
cd web && pnpm dev       # Frontend :5173, proxyt /api
```

## Ablauf einer Änderung

1. **Spezifikation zuerst** ([OpenSpec](https://github.com/Fission-AI/OpenSpec)):
   größere Änderungen beginnen als Change unter `openspec/changes/<name>/`
   (Proposal → Design → Specs → Tasks). Kleine Fehlerbehebungen brauchen das nicht.
   Neue Routen oder geänderte Geschäftslogik brauchen im Proposal einen Abschnitt
   `## Test-Anforderungen`.
2. **Branch** von `main`, Pull Request zurück nach `main`. `main` ist jederzeit
   releasefähig: Halbfertiges bleibt auf dem Branch oder hinter einem Schalter.
3. **Commits** im Conventional-Commits-Format, ein Commit je Task:
   `feat(duties): Dienstbörse sortiert offene Dienste nach Datum`
   (Typen `feat`, `fix`, `refactor`, `chore`, `docs`, `style`, `test`; Scope =
   Domänen-Package).
4. **Gate:** Der `pre-push`-Hook führt aus, was auch die CI prüft:
   `go vet`, `go test ./...` (inkl. Architektur-Tests), `golangci-lint`,
   `pnpm -C web build/test/lint`, `openspec validate`. Den Race-Detector
   startest du bei nebenläufigem Code selbst: `make test-race` (in der CI zu langsam).
   UI-Änderungen an Scroll/Layout/Fokus: `make test-e2e` (Playwright).

## Regeln, die Tests erzwingen

Die vollständigen Konventionen stehen in `docs/agent/` (für Menschen und
KI-Assistenten gleichermaßen). Die wichtigsten:

- **Kein ORM** — direktes `database/sql`; neue Migration mit der nächsten freien Nummer
  (`internal/db/migrations/NNN_*.up.sql` + `.down.sql`).
- **Jede neue Route bekommt Tests:** Erfolg und mindestens ein Fehlerfall
  (401/403/400/404/409). Detail- und Mutationsrouten prüfen das Recht **am Objekt**
  (Objektrechte-Matrix in `internal/permissions`).
- **Jede Mutation broadcastet** (`h.hub.Broadcast(...)`), die Seite abonniert mit
  `useLiveUpdates`.
- **Frontend:** nur `brand-*`-Farbtokens, keine Hex-Farben, Icons aus `lucide-react`,
  Klassen-Strings aus `lib/buttonStyles.ts` und `lib/typography.ts`.
- **Keine personenbezogenen Daten und keine Secrets** im Repo — auch nicht in
  Tests, Specs, Doku oder Commit-Messages. Pseudonyme wie „Max Mustermann“,
  Domains wie `example.org`. Der Hook `scripts/pii-scan.sh` prüft das mit; das
  Gate `scripts/public-scan.sh` meldet Host- und Vereinswerte einer konkreten Instanz.
- **Keine Vereinswerte im Code:** Name, Logo, Farben, Texte kommen aus der
  Konfiguration oder werden in der App gepflegt.

## Empfohlene Repository-Einstellungen

Für Maintainer: Branch-Protection auf `main` mit den CI-Jobs als Pflicht-Checks
(`gate`, `public-scan`, `visibility`), Pull Request vor dem Merge, keine Force-Pushes.
Private Vulnerability Reporting aktivieren (Settings → Security).

## Lizenz der Beiträge

Mit einem Pull Request stellst du deinen Beitrag unter die Lizenz des Projekts,
die [AGPL-3.0](LICENSE).
