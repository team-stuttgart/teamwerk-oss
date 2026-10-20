# Stand ui-matchday (Übergabe)

Zum Weitermachen nach einer Unterbrechung: diese Datei, `tasks.md` und `git log --oneline feat/ui-matchday` lesen.

## Wo was liegt

| Was | Wo |
|---|---|
| Branch | `feat/ui-matchday` (nicht gepusht) |
| Entwurf (Soll) | vboard-Board „TeamWERK – Seiten im Stil 5D (Team Stuttgart)“ |
| Abnahme (Ist alt/neu) | vboard-Board „TeamWERK 5D – Abnahme (alt/neu)“ (`b_61f79685681bf79d`) |
| Aussehen der Variante | `web/src/matchday.css` |
| Komponenten | `web/src/components/ui/` |
| Bildpaare | `make ui-vergleich [FILTER=1.2]` → `docs/ui-matchday/.build/{alt,neu}` |
| Board-Items | `python3 -I docs/ui-matchday/board.py docs/ui-matchday/.build docs/ui-matchday/shots.txt docs/ui-matchday/status.txt <out.json> [filter]` → `delete`-Keys löschen, `items` per `create_items` (upload) anlegen |
| Abnahme-Status | `docs/ui-matchday/status.txt` |

## Erledigt (Stand 20.10.2026)

- Alle Tasks 0.1–5.3 umgesetzt und je Task committet (`git log --oneline main..feat/ui-matchday`).
- Abnahme-Board vollständig: 55 Bildpaare alt/neu über alle Routen; Status je Task „umgesetzt“ – Abnahme durch den Verein steht aus (`docs/ui-matchday/status.txt` → „abgenommen“).
- Volles Gate grün: `go vet`, `go test ./...`, `pnpm -C web build`, 2000 Vitest, Lint ohne neue Warnungen (31 wie auf `main`), `openspec validate ui-matchday --strict`.

## Offen / nächster Schritt

- Abnahme auf dem Board durch den Verein; danach PR nach `main` (Prod bleibt klassisch, Beta mit `UI_VARIANT=matchday`).
- Demo: neu/alt mit Demo-Verein `KEEP=1 make ui-vergleich`; mit Prod-Kopie siehe Session-Scratchpad `prod-demo/start.sh` (:18097).

## Folgepunkte (eigene Changes)

- Zusage direkt auf Start: `/api/dashboard` liefert die eigene Rückmeldung nicht.
- Kalender: Kombi Monat/Woche/Tag, Ansichts-Chips Liste/Tag/Woche/Monat/Tabelle in einem Tab, Rollen-Voreinstellungen, Dienst-Kachel.
- Dienste: Dienstkonto im Kopf (API), Absage mit Grund-Chips/Notiz, Dienste im Termin-Detail.
- Navigation: Team-Tab für Trainer, „Zuletzt benutzt“ in Mehr.
- Restpunkte je Seite: siehe Notizen in `docs/ui-matchday/status.txt`.

## Regeln für jede Seite

Ein Commit pro Task; `tasks.md` abhaken; `status.txt` pflegen; Paar aufs Board. Klassisch darf sich nichts ändern (Prod).
