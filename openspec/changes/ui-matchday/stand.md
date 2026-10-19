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

## Erledigt

- 0.1 Variante `matchday` (Go) · 0.2 Schriften · 0.3 Marker + Gate · 0.4 `matchday.css` · 0.5 Komponenten · 0.6 Tab-Leiste + Seitenleiste
- 0.7 Abnahme-Werkzeug mit synthetischem Demo-Verein (`seed.py`), Board befüllt für 0.6 und 1.1
- 1.1 Start · 1.2 Termine-Liste/-Detail/Absage
- Abnahme-Board vollständig befüllt (43 Paare, alle Tasks; Stand nach 1.2)

## Offen / nächster Schritt

- 1.3 Kalender (Agent, Opus) läuft → prüfen, committen, Paare 1.3 aufs Board
- Danach Seiten nach `tasks.md` §1–4 in Reihenfolge; Kalender/Chat mit Opus, Listen/Formulare Sonnet, Kleines Haiku
- Demo zum Durchklicken: `scratchpad/demo/start.sh` (neu :18095, alt :18096) bzw. `KEEP=1 make ui-vergleich`

## Folgepunkte (eigene Changes)

- Zusage direkt auf Start: `/api/dashboard` liefert die eigene Rückmeldung nicht.

## Regeln für jede Seite

Ein Commit pro Task; `tasks.md` abhaken; `status.txt` pflegen; Paar aufs Board. Klassisch darf sich nichts ändern (Prod).
