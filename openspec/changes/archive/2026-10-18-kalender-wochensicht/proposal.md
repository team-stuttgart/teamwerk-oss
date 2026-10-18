# Proposal: kalender-wochensicht

## Why

Der Kalender zeigt einen Monat als 7-Spalten-Raster. Eine Tageszelle ist auf dem Handy rund 50 px breit und 90 px hoch; darin passt pro Termin ein Symbol und die Uhrzeit. Welche Mannschaft spielt, ob Dienste offen sind, ob es eine Notiz gibt und wann man sich trifft, steht erst im Dialog hinter dem Tippen. Offene Dienste und Notiz teilen sich zudem ein einziges rotes Warndreieck (`kalender-warnsignal`): man sieht, *dass* etwas ist, aber nicht *was*.

## What Changes

- Der Kalender zeigt **nur noch eine Woche** (Mo–So), im heutigen Aussehen, aber als **Zeitraster wie in Outlook**: Zeitachse links, Termine nach Uhrzeit positioniert und so hoch wie ihre Dauer, mit einer **Mindesthöhe** (Desktop 56 px, Handy 52 px), die nie unterschritten wird. Spiele ohne Ende gelten als 2 Stunden lang.
- Die **Treffzeit** steht als heller, gestrichelter Vorlauf über dem Spiel (Treffen bis Anwurf); ein Treffen am Vortag steht in der Kachel.
- **Gleichzeitige Termine** stehen am Desktop nebeneinander, auf dem Handy versetzt übereinander. Auf dem Handy klappt der erste Tipp den Tag breit auf und holt den Termin nach vorne, erst der Tipp auf den vorderen öffnet ihn.
- **Kurze Termine** (unter der Mindesthöhe) zeigen ihr echtes Ende mit einem Dauerbalken am linken Rand.
- **Mehrtägiges und Abwesenheiten** stehen im Ganztagsband über dem Raster.
- **Eigene Symbole**: offene Dienste (rotes Klemmbrett mit Anzahl), besetzte Dienste (Klemmbrett mit Haken), Notiz (Notizzettel). Das Notiz-Symbol wechselt **app-weit** von `AlertTriangle` zu `StickyNote`; der Termin-Dialog zeigt offene Dienst-Slots mit dem Klemmbrett.
- Navigation: Woche zurück/vor, „Heute“, Wischen; die Woche steht in der URL (`?date=`). In der aktuellen Woche markiert eine Linie die aktuelle Uhrzeit.
- `GET /api/games` nimmt `from`/`to`; der Kalender lädt je Woche. Das behebt die Kappung auf 200 Spiele (offener Befund in `docs/agent/domains/termine.md`).

## Capabilities

### New Capabilities

- `kalender-wochensicht`: Woche als Zeitraster, Position/Höhe, Stundenbereich, Treff-Vorlauf, Überschneidungen, Kachelinhalt, Symbole, Ganztagsband, Navigation, Laden je Woche.

### Modified Capabilities

- `kalender-agenda-view`: Monats-Agenda, Monatsnavigation, FAB und Monats-Leerzustand entfallen.
- `kalender-warnsignal`: Das Sammel-Warndreieck auf der Kachel entfällt.
- `kalender-spiel-rsvp`: Der (bereits abgelöste) Dienst-Punkt wird formal entfernt.
- `kalender-modus-toggle`: Spec ohne Umsetzung im Code; die Capability wird stillgelegt (Spec-Datei gelöscht, da der Change alle ihre Requirements entfernt).
- `kalender-date-param`: `?date=` wählt die Woche statt des Monats.
- `event-notes`: Hinweis-Symbol `StickyNote` statt `AlertTriangle`, gedämpft statt `brand-danger`, überall.
- `api-routes`: `GET /api/games` nimmt `from`/`to`.

## Impact

- **Frontend:** `KalenderPage.tsx` (Monatsraster → Wochen-Zeitraster; Dialoge, Wizard und Importe unverändert), neu `components/KalenderWochenRaster.tsx`, `lib/week.ts`, `lib/weekLayout.ts`; `EventNoteIndicator`, `EventInfoModal`.
- **Backend:** `internal/games` `ListGames` mit `from`/`to` (`window.go`) und Tests. Keine Migration.
- **Sichtbar für alle Nutzer:** Der Monatsüberblick entfällt; dafür bleibt `/termine`.
