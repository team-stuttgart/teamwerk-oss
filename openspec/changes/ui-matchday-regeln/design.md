# Design: ui-matchday-regeln

## Context

Die Variante `matchday` hängt ihr Aussehen an `ui-*`-Marker (`web/src/matchday.css`, ungeschichtet unter `[data-ui='matchday']`); Struktur weicht nur über `useUiVariant()` ab. Der Gegenvorschlag wurde als `proposal.css` gegen die laufende App erprobt (66 Aufnahmen in sechs Größen, DOM-Audit; Board „TeamWERK matchday – Designkonzept & Review“, Rahmen 3b, 4, 9b). Gemessen: Textstellen unter AA 179 → 60, Weiß auf Grün 111 → 0, Schrift < 12 px 163 → 12, Rundungsklassen 74 → 0, Touch-Ziele < 44 px Tablet 400 → 295. Die Regeln selbst stehen in `specs/`.

Randbedingungen aus dem Code:
- `AppShell` entscheidet die Handy-Shell über `useMediaQuery('(max-width: 639px)')` (`AppShell.tsx:129`), die Sichtbarkeit von App-Leiste und Seitenleiste aber zusätzlich über Tailwind `sm:hidden` / `hidden sm:flex`.
- Rückmelde-Symbole: `TerminMatrix.tsx:58–69` (ThumbsUp/ThumbsDown/HelpCircle/Circle/Minus), `TermineDetailPage.tsx:96–98` (Check/X/HelpCircle, keine Ausgabe bei „keine Rückmeldung“), `TerminePage.tsx:850–852` (RsvpButton mit Check/HelpCircle/X).
- Datumsblöcke: `TerminePage` (`ui-termin-day` + Typ), `StaffelnPage.tsx:690` (`SpielTag`, `ui-spiel-day`), `components/DayBlock.tsx` (`ui-rday`, Spielberichte).
- Typstreifen: `matchday.css:1108–1117` leitet `--md-type` aus `border-brand-*`-Klassen ab; jede `.kachel` mit Akzentrahmen bekommt dadurch einen Heim-Streifen.
- `.ui-seg` ist doppelt belegt: Container in `AdminKaderPage.tsx:571`, Einzelknopf in `MitfahrgelegenheitenPage.tsx:345/352`.

## Goals / Non-Goals

**Goals:**
- Regeln an einer Stelle: allgemeine Abschnitte in `matchday.css` statt weiterer Seiten-Overrides.
- Die Teile, die CSS nicht sauber leisten kann (Icons, leere Box, Shell-Bedingung, Benennung), als kleine, variantengebundene Code-Änderungen.
- Mechanische Absicherung der zwei Regeln, die am ehesten wieder brechen (Rundung, Weiß auf Grün).

**Non-Goals:**
- Seiten-Overrides insgesamt in Bausteine überführen (V12), Kopf einklappen (V10), Kalender-Endzeiten im Wochenraster, Danger-Regel.
- Änderungen am klassischen Aussehen; neue Routen, APIs oder Rechte.

## Decisions

### 1. Regeln als Abschnitte in `matchday.css`, nicht als zweite Datei
`proposal.css` wird nicht eingebunden, sondern in die bestehenden Abschnitte von `matchday.css` überführt (Farbe, Felder, Fokus, Kopf, Typ-Farben). Verworfen: eine zusätzliche `matchday-regeln.css` – zwei Dateien mit Spezifitäts-Wettlauf (`html[data-ui]` gegen `[data-ui]`) wären genau die Drift, die der Change beseitigt.

### 2. Rückmeldung als Komponente `RsvpMark`
Neue Komponente in `components/ui/` (`state: 'yes' | 'no' | 'maybe' | 'none'`, `label`), die unter matchday eine Box mit Haken, Kreuz, „?“ oder leer rendert (Marker `ui-rsvp-mark ui-rsvp-mark-<state>`), klassisch das bisherige Symbol. `TerminMatrix` und `TermineDetailPage` verwenden sie; der RsvpButton der Terminliste bekommt unter matchday dasselbe „?“-Symbol. Das „?“ ist eine kleine SVG-Komponente (lucide hat kein freistehendes Fragezeichen; Unicode im JSX verbietet das Design-Token-Gate). Verworfen: Symbole per CSS-Hintergrund in fremde `<svg>` legen (in der Erprobung genutzt) – funktioniert, versteckt aber die Semantik im CSS und bricht bei Icon-Updates still.

### 3. Touch-Shell über eine zweite Bedingung, sichtbar als `data-shell`
`AppShell` rechnet `touchShell = matchday && matchMedia('(max-width: 1023px) and (pointer: coarse)')` und behandelt `isMobile || touchShell` als Handy-Shell (Overlay-Seitenleiste, BottomNav, App-Leiste). Weil App-Leiste und Seitenleiste zusätzlich an `sm:`-Klassen hängen, setzt die Shell `data-shell="touch"` am Wurzel-Element; `matchday.css` schaltet darunter ab 640 px die `sm:`-Weichen um (App-Leiste zeigen, Seitenleisten-Spalte ausblenden, Kopf-Controls 40 px). Verworfen: `sm:`-Klassen durch eine eigene Breakpoint-Logik ersetzen – würde das klassische DOM ändern.

### 4. Typfarbe aus `data-type`
Termin-, Dienst- und Mitfahrt-Karten setzen `data-type="heim|auswaerts|training|generisch"`; `matchday.css` leitet `--md-type` nur daraus ab. Die Ableitung aus `border-brand-*` und der Streifen an allen `.kachel` entfallen. Das Attribut ändert das klassische DOM nur um ein Datenattribut (Invariante der Proposal).

### 5. Ein Datumsblock über `DayBlock`
`DayBlock` bekommt ein optionales `type` und rendert dieselbe Struktur wie der Termin-Block (`ui-termin-day[-<type>]`, `<small>` + `<span>`); `StaffelnPage` nutzt `DayBlock` statt `SpielTag`. Die Regeln `.ui-spiel-day`/`.ui-rday` und die 60-px-Rasterspalten entfallen. Staffel-Begegnungen fremder Vereine haben keinen Typ → Ink.

### 6. Segment: Container und Segment trennen
Mitfahrt-Knöpfe tragen `ui-seg-item` (+ `ui-seg-item-on`), `.ui-seg` bleibt der Container (gerade, Lücke, Kinder geschert). Damit verschwindet die doppelte Regel.

### 7. Gates auf `matchday.css`
`matchday.gate.test.ts` bekommt zwei Prüfungen: (a) `border-radius` mit Wert ≠ 0 nur an einer Allowlist (Avatare); eine zentrale Reset-Regel setzt unter matchday alle Rundungen in `main`, Seitenleiste, Tab-Leiste und Sheets auf 0 (außer `.ui-avatar`, `img`, `.animate-spin`). (b) Keine Regel setzt Grün als Fläche (`background`/`--_bg` = `brand-green`) zusammen mit Weiß als Schrift (`color`/`--_fg` = `brand-white`). Beide mit Poison-Test und Verwaist-Check wie die übrigen Gates. Verworfen: Gate auf `rounded-*` in `pages/` – die klassische Oberfläche nutzt diese Klassen bewusst (447 Stellen).

### 8. Specs des laufenden Changes angleichen
`ui-matchday` ist noch nicht archiviert; seine Deltas sagen „Grün SHALL nur Zusage …“ und „fünf Einträge: Start, Kalender, …“ (unter 640 px). Diese Sätze werden im Change `ui-matchday` auf die neuen Regeln verwiesen bzw. angepasst, damit beim Archivieren (zuerst `ui-matchday`, dann dieser) keine widersprüchlichen Anforderungen entstehen.

## Risks / Trade-offs

- [Reset der Rundungen trifft unerwartete Elemente, z. B. Fortschrittsbalken oder Lade-Spinner] → Ausnahmen `.animate-spin`, `img`, `.ui-avatar`; Bildvergleich `make ui-vergleich` über alle Routen vor dem Commit.
- [Fokusring innen hat gegen Weiß nur 1,29:1] → bewusste Abwägung des Vereins (kein Doppelring); im Seitenkopf sichtbar durch den Ink-Rahmen. Hebel bei Bedarf: 4 px.
- [`pointer: coarse` erkennt Hybridgeräte (Touch-Laptop) als Touch] → solche Geräte haben meist ≥ 1024 px und fallen damit nicht in die Touch-Shell.
- [Grün ist Typfarbe Training und Status Zusage] → Unterscheidung über die Form (großer Datumsblock gegen kleines Kästchen mit Haken); vom Verein so entschieden.
- [Seiten-Overrides in `matchday.css` überschreiben neue allgemeine Regeln] → neue Regeln dort, wo nötig, mit gleicher Spezifität nach den Seitenabschnitten; Bildvergleich je Task.

## Migration Plan

Keine Datenmigration. Ausrollen über `main` wie bisher; wirksam nur, wo `UI_VARIANT=matchday` gesetzt ist (Beta). Rückweg: Revert der Commits; Prod ist nie betroffen.
