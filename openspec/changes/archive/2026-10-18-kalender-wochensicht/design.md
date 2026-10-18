# Design: kalender-wochensicht

## 1. Ausgangslage

- `KalenderPage.tsx` zeigte ein 7×5-Monatsraster (`min-h-[90px]` je Zelle); auf dem Handy blendeten Container-Queries Mannschaft und Gegner aus.
- Specs ohne Umsetzung: `kalender-agenda-view` (Agenda + FAB auf Mobile), `kalender-modus-toggle`. Dieser Change räumt sie auf.
- `GET /api/games` kannte kein Zeitfenster und kappte bei 200 (`httpx.Paging`).

## 2. Entscheidung: Zeitraster wie in Outlook

Abgestimmt über Mockups (2026-10-18): erst Tagesliste bzw. offene Spalten, dann gleich große Kästchen im heutigen Aussehen, schließlich **Zeitraster**: Größe und Position sollen den Zeiten entsprechen, mit Mindestgröße.

| Größe | Desktop | Handy (< 640px) |
|---|---|---|
| Pixel je Stunde | 56 | 52 |
| Mindesthöhe einer Kachel | 56 px | 52 px |
| Zeitachse | 40 px | 28 px |
| Gleichzeitige Termine | nebeneinander, gleich breite Spuren | versetzt übereinander (8 px je Spur, aufgeklappt 28 px), Abgesagtes hinten |
| Tippen/Klicken | öffnet sofort | 1. Tipp klappt den Tag auf (Breite ×4) und holt den Termin nach vorne; Tipp auf verdeckten holt vor; Tipp auf vorderen öffnet |

- **Dauer:** Training hat immer Beginn und Ende. Spiel: `end_time`, sonst **2 h** ab Anwurf (`defaultDurMin`).
- **Stundenbereich** (`hourRange`): mindestens 16–21 Uhr, erweitert auf frühesten Beginn bzw. Treffzeit und spätestes Ende der Woche. Ein einzelnes Vormittagstraining zieht das Raster nach oben; das ist gewollt (nichts verschwindet), kostet aber Höhe.
- **Treffzeit:** Vorlauf (hell, gestrichelt) von `meet_time` bis Anwurf, gleiche Spur wie das Spiel; zählt für Überschneidungen mit. Treffen am Vortag (`meetingIsPreviousDay`) passt nicht in die Tagesspalte und steht deshalb in der Kachel.
- **Überschneidung** (`layoutDay`): Spannen inkl. Vorlauf und Mindesthöhe; Gruppen überlappender Spannen teilen sich ihre Spuren; bei gleichem Beginn der längere links; freie Spuren werden wiederverwendet.
- **Ganztagsband:** mehrtägige Events (`end_date ≠ date`) und Abwesenheiten. Abwesenheiten zeigen „Urlaub“/„Verletzung“, Namen nur im Tooltip und Dialog (bestehende Spec „Personendetails nur per Tooltip und Click“).
- **Kachelinhalt** über Container-Queries der Tagesspalte (`@tile-sm` 80 px, `@tile-md` 120 px, wie bisher): schmal Symbol, Mannschaft (eigene Zeile), Uhrzeit, Dienst-/Notiz-Symbole; breiter zusätzlich Gegner und Zu-/Absagen.
- **Deckende Kacheln:** weiße Basis + Typfarbe als Ebene, sonst schienen übereinanderliegende Kacheln auf dem Handy durch.
- **Jetzt-Linie** in der heutigen Spalte, minütlich aktualisiert.
- **Kurze Termine** (kürzer als die Mindesthöhe): Dauerbalken in Typfarbe am linken Rand, genau so hoch wie die echte Dauer, mit Kerbe am Ende; Zeit immer als Beginn–Ende, in schmalen Spalten zweizeilig. Abgewogen gegen eine Endlinie quer durch die Kachel: bei 15 min läge sie nach ~12 px und striche den Namen durch.
- **Aufklappen auf dem Handy** ersetzt ein reines „nach vorne holen“: in 47-px-Spalten ist auch der vordere Termin kaum lesbar; aufgeklappt (~130 px) zeigt die Kachel Gegner und Zu-/Absagen, und vom verdeckten Termin schaut ein 28-px-Streifen zum Antippen heraus. Die Tagesköpfe stehen auf dem Handy zweizeilig (Wochentag über Datum), damit schmale Spalten lesbar bleiben.

## 3. Symbolik

| Bedeutung | Symbol | Farbe |
|---|---|---|
| Heim / Auswärts / Sonstiges / Training | `Home` / `Plane` / `Calendar` / `Dumbbell` | wie bisher (`getEventColors`) |
| Treffzeit | `Flag` (Vorlauf; auf dem Handy nur Uhrzeit) | `brand-text-muted` |
| Dienste offen | `ClipboardList` + Anzahl offener Plätze | `brand-danger` |
| Dienste besetzt | `ClipboardCheck` | `brand-text-subtle` |
| Notiz | `StickyNote` (app-weit, `EventNoteIndicator`) | `brand-text-muted` |
| Zu-/Absagen | `Check` / `X` | `brand-green` / `brand-danger` |

## 4. Navigation, URL, Laden

- `?date=` → Woche, die das Datum enthält (`weekFromParam`); Wochenwechsel schreibt den Montag per Replace.
- Wischen über das Raster wie bisher beim Monat (Pointer-Handler, Schwelle 50 px).
- `GET /api/games?from&to` (Woche), Trainings und Abwesenheiten ebenso. Der Initial-Load lädt die Startwoche; ein Ref verhindert, dass der Wochen-Effekt sie ein zweites Mal lädt.
- Kalender-Sprung (`?focus=`): öffnet den Dialog wie bisher und holt die Kachel per `scrollIntoView` in Sicht.
- Dienst-CSV-Export: vorbelegt mit dem Monat der angezeigten Woche.

## 5. Was entfällt

- Monatsüberblick (dafür `/termine`), Abwesenheitsbalken über Zellen (jetzt Band je Tag), Hover-Plus je Zelle (jetzt Plus im Tageskopf am Desktop; auf dem Handy über die Kopfzeile).

## 6. Folge-Change

- Eigene Rückmeldung und „ich habe hier Dienst“ auf der Kachel (braucht Felder in `ListGames`).

## 7. Test-Anforderungen

| Bereich | Test | Erwartung |
|---|---|---|
| `GET /api/games?from&to` | `TestListGames_Wochenfenster` | 200, nur Spiele im Fenster, inkl. mehrtägigem Event am Rand |
| | `TestListGames_Wochenfenster_OhneKappung` | 210 Spiele einer Woche vollständig |
| | `TestListGames_UngueltigesDatum` | 400 `invalid_date` (kaputt, halb, to < from) |
| | `TestListGames_Wochenfenster_Sichtbarkeit` | Spieler sieht nur eigene Spiele |
| Wochenrechnung | `week.test.ts` | Montag, Zeitumstellung, KW 53/1, Label |
| Anordnung | `weekLayout.test.ts` | Spuren, Treffzeit, Mindestdauer, Bereich |
| Raster | `KalenderWochenRaster.test.tsx` | Symbole, Position/Höhe, Vorlauf, Vortag, nebeneinander/versetzt, Abgesagt, Ganztagsband, Aufklappen/Vorholen/Öffnen, Tageskopf, Desktop-Klick, Dauerbalken |
| Notiz-Symbol | `EventNoteIndicator.test.tsx` | `StickyNote`, kein Warndreieck |
| Live | Playwright-Probe (lokal, Desktop + Handy) | Laden je Woche, Positionen, Mindesthöhe, Symbole, Navigation/URL, Wischen, Fokus-Sprung, Tipp-Ablauf mit Touch, Dauerbalken |
