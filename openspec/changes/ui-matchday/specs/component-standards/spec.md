## ADDED Requirements

### Requirement: Zentrale UI-Komponenten
Das Frontend SHALL für jedes Bedienelement eine zentrale Komponente unter `web/src/components/ui/` bereitstellen: `Button`, `HeaderButton`, `Chip`/`ChipGroup`, `Tabs`, `Field`, `Card`, `Stamp`, `ListRow`, `Sheet`, `PageHeader`, `BottomNav`. Die Komponenten SHALL ihre Klassen ausschließlich aus `lib/buttonStyles.ts` und `lib/typography.ts` beziehen und keine eigenen Farb-, Größen- oder Formklassen definieren. Seiten, die im Rahmen von `ui-matchday` überarbeitet werden, SHALL diese Komponenten statt roher Elemente mit Klassen-Strings verwenden.

#### Scenario: Komponente nutzt die Konstante
- **WHEN** `<Button variant="primary">` gerendert wird
- **THEN** trägt das Element genau die Klassen von `BTN_PRIMARY` plus vom Aufrufer übergebene Layout-Klassen

#### Scenario: Chip ist zugänglich
- **WHEN** ein `Chip` als Filter umgeschaltet wird
- **THEN** spiegelt `aria-pressed` den Zustand

### Requirement: Marker-Klassen an den Klassen-Konstanten
Jede exportierte Konstante für Bedienelemente und Typografie-Rollen SHALL mindestens eine Marker-Klasse mit Präfix `ui-` tragen (Grundform plus Ausprägung, z. B. `ui-btn ui-btn-primary`), über die eine Oberflächen-Variante ihr Aussehen ändert. Ohne Variante SHALL zu keinem Marker eine CSS-Regel greifen. Ein automatischer Test SHALL prüfen, dass jede Konstante ihren Marker trägt.

#### Scenario: Neue Konstante ohne Marker
- **WHEN** jemand in `buttonStyles.ts` eine neue Button-Konstante ohne `ui-`-Marker ergänzt
- **THEN** schlägt `matchday.gate.test.ts` fehl

### Requirement: Aussehen unter der Variante Matchday
Unter `<html data-ui="matchday">` SHALL die Oberfläche dem abgestimmten Entwurf folgen: Seitenkopf als gelbe Fläche (`brand-accent`) mit Spielfeldlinien in `brand-ink` und schräger Unterkante; Titel, Zahlen, Buttons, Tabs und Chips in Barlow Condensed Italic; Buttons, Chips und Stempel um −8° geschert; keine Rundungen außer Avataren und keine Schatten; Hauptaktion in `brand-ink`, Nebenaktion weiß mit Ink-Rahmen. Text auf `brand-accent` MUSS `brand-ink` sein. Grün SHALL Training (Fläche) und Zusage (Status) bedeuten und trägt immer `brand-ink` (Capability `matchday-gestaltungsregeln`); Rot SHALL nur Absage und Fehler bedeuten. Alle Farben MÜSSEN aus `brand-*`-Tokens kommen, damit `theme.css` einer Instanz sie ersetzt.

#### Scenario: Vereinsfarben greifen
- **WHEN** eine Instanz mit `theme.css` `--color-brand-accent: #fde400` und `UI_VARIANT=matchday` eine Seite ausliefert
- **THEN** ist der Seitenkopf `#fde400` und die Schrift darauf in `brand-ink`

#### Scenario: Klassisch unverändert
- **WHEN** dieselbe Seite ohne `data-ui` gerendert wird
- **THEN** sieht sie aus wie vor diesem Change
