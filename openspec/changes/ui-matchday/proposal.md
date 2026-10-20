# Proposal: ui-matchday

## Why

Die Oberfläche ist funktional vollständig, wirkt aber wie eine generische Verwaltungs-App: weiße Karten, kleine Schrift, Navigation über ein Hamburger-Menü. Auf dem Handy, wo Spieler und Eltern die App fast ausschließlich nutzen, liegen die häufigsten Aufgaben (zu- oder absagen, Treffzeit nachsehen, Dienst eintragen) hinter mehreren Tipps. Mit dem Verein wurde im Oktober 2026 auf einem Whiteboard eine neue Gestaltung entwickelt und abgestimmt (Richtung „5D · Matchday mit Spielfeld“, Vereinsfarben aus `theme.css`):

- gelber Seitenkopf als Hallenboden mit Spielfeldlinien (Torraum, 6-m- und 9-m-Linie), unten schräg angeschnitten
- kräftige, kursive Condensed-Schrift für Titel, Zahlen und Bedienelemente, um −8° geschert
- Tab-Leiste unten (Start · Kalender · Dienste bzw. Team · Chat · Mehr) statt Hamburger auf dem Handy
- Kalender mit Liste, Tag, Woche, Monat und Tabelle in einem Tab
- Verwaltung im selben Stil, ohne eigene Formensprache

Die bestehende Architektur trägt das bereits: Alle Bedienelemente beziehen ihre Klassen aus `lib/buttonStyles.ts` und `lib/typography.ts`, Gates erzwingen das, und `UI_VARIANT` schaltet pro Instanz eine Oberflächen-Variante ein. Die neue Gestaltung wird deshalb als zweite Variante `matchday` umgesetzt: Prod bleibt unverändert klassisch, die Beta zeigt das neue Design, `main` bleibt jederzeit releasefähig.

## What Changes

- **Variante `matchday`** in `internal/app/ui_variant.go` (neben `eckfahne`). Mit `UI_VARIANT=matchday` liefert der Server `<html data-ui="matchday">`.
- **Zentrale Controls als Komponenten** unter `web/src/components/ui/`: `Button`, `HeaderButton`, `Chip`/`ChipGroup`, `Tabs`, `Field` (Label + Input/Select/Textarea), `Card`, `Stamp` (Status-Stempel), `ListRow`, `Sheet`, `PageHeader`, `BottomNav`. Sie bauen auf den bestehenden Konstanten auf; die Konstanten bekommen Marker-Klassen (`ui-*`), über die `index.css` unter `[data-ui='matchday']` das neue Aussehen setzt. Ohne Variante sieht alles aus wie heute.
- **Spielfeld-Kopf:** `PAGE_HEADER` zeichnet in der Variante den gelben Hallenboden mit Spielfeldlinien (CSS-Maske, Farbe aus `brand-ink`/`brand-accent`).
- **Schrift:** Barlow und Barlow Condensed werden wie Hanken Grotesk selbst ausgeliefert (`web/public/fonts`, OFL); kein neuer externer Dienst.
- **Navigation auf dem Handy:** In der Variante zeigt `AppShell` unter 640 px eine Tab-Leiste unten. „Mehr“ öffnet die bisherige Navigation; Desktop behält die Seitenleiste.
- **Seite für Seite** (Reihenfolge nach Reichweite und Häufigkeit, siehe design.md §6): Start, Termine/Kalender (Liste, Detail, Woche, Monat, Tabelle), Dienste, Chat, Mehr/Profil, Mitfahrten, Mein Team, Staffeln, Rangliste, Anwesenheit, Trainingstagebuch, Videos, Dokumente, Spielberichte, Einstieg, Verwaltung. Jede Seite stellt auf die zentralen Komponenten um und wird einzeln abgenommen.
- **Abnahme über vboard:** Ein Skript nimmt je Funktion einen Screenshot klassisch und einen mit `matchday` auf (gleiche Binary, gleiche anonymisierte DB, Handy-Format) und legt die Paare auf einem vboard-Board ab. Eine Seite gilt als fertig, wenn ihr Paar dort abgenommen ist.

Nicht Teil dieses Changes: neue Fachfunktionen, neue API-Routen, Änderungen an Rechten. Wo der Entwurf neue Funktionen zeigt (Rollen-Tab „Team“ für Trainer, „Zuletzt benutzt“ in „Mehr“, Kombi-Ansicht Monat/Woche/Tag), entsteht ein eigener Change.

## Capabilities

### New Capabilities

- `ui-abnahme`: Vergleichs-Screenshots klassisch/`matchday` je Funktion und ihre Ablage auf vboard.

### Modified Capabilities

- `component-standards`: zentrale UI-Komponenten, Marker-Klassen der Konstanten, Aussehen unter `data-ui="matchday"`, Spielfeld-Kopf.
- `mobile-navigation`: Tab-Leiste unten in der Variante `matchday`.
- `beta-umgebung`: `UI_VARIANT` kennt `matchday`.

## Impact

- Frontend: `lib/buttonStyles.ts`, `lib/typography.ts`, `index.css`, `index.html`, neue `components/ui/*`, `AppShell`, danach jede Seite unter `pages/` einzeln.
- Backend: eine Zeile in `ui_variant.go` und deren Test.
- Werkzeug: `scripts/ui-vergleich.sh` + `docs/ui-matchday/shots.txt`, nutzt die Bausteine von `make schulung` (Anonymisierung, Playwright).
- Prod sieht keine Änderung, solange `UI_VARIANT` nicht gesetzt ist. Kein RAM-Mehrbedarf; Schriftdateien zusammen ca. 100 KB, nur in der Variante geladen.

## Test-Anforderungen

| Was | Test | Erwartung |
|---|---|---|
| Variante bekannt | `internal/app/ui_variant_test.go` `TestWithUIVariant_Matchday` | `<html data-ui="matchday">` in `index.html` |
| Prod unverändert | bestehender Test „leer/unbekannt“ | `index.html` unverändert |
| Marker an Konstanten | `web/src/lib/__tests__/matchday.gate.test.ts` | jede exportierte Control-Konstante trägt genau einen `ui-*`-Marker |
| Komponenten nutzen Konstanten | `components/ui/__tests__/*.test.tsx` | gerenderte Klassen enthalten die Konstante (keine Kopie) |
| Tab-Leiste | `AppShell.bottomnav.test.tsx` | nur mit `data-ui="matchday"` und unter 640 px; aktiver Tab folgt der Route |
| Seiten | je Seite bestehende Vitest grün, Paar auf vboard abgenommen | keine fachliche Änderung |

Invariante: Ohne `UI_VARIANT` ist das gerenderte DOM jeder Seite bis auf die zusätzlichen `ui-*`-Marker identisch mit heute.
