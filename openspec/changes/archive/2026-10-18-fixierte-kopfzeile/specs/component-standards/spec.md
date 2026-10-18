## ADDED Requirements

### Requirement: Fixierte Seiten-Kopfzeile
Die Kopfzeile jeder App-Seite der Navigation (`<h1>` samt Filtern, Suche, Auswahlfeldern, Aktionen, Breadcrumb, Monatsnavigation oder Tab-Leiste) SHALL beim Scrollen von `<main>` oben stehen bleiben; nur der Inhalt darunter scrollt. Sie SHALL einen deckenden Grund über die volle Breite von `<main>` haben. Ausgenommen sind das Dashboard (Übersicht ohne Filter, der Titel darf mitscrollen), Seiten mit eigenen Scrollbereichen, deren `<main>` nicht scrollt (Chat), sowie Detailseiten.

#### Scenario: Filter bleiben beim Scrollen sichtbar
- **WHEN** eine Seite der Navigation mit Filtern in der Kopfzeile (z. B. Termine) weit nach unten gescrollt wird
- **THEN** stehen Titel, Filter und Aktionen weiter bündig am oberen Rand von `<main>`
- **AND** der gescrollte Inhalt verschwindet unter der Kopfzeile und scheint weder durch noch seitlich daneben hervor

#### Scenario: Gleiches Verhalten auf Mobile
- **WHEN** dieselbe Seite auf einem Viewport < 640px gescrollt wird
- **THEN** bleibt die (gegebenenfalls umgebrochene) Kopfzeile ebenso unter der App-Kopfleiste stehen

### Requirement: Kopfzeilen-Klassen stammen aus `PAGE_HEADER`
Die Klassen der fixierten Kopfzeile SHALL aus `PAGE_HEADER` in `web/src/lib/buttonStyles.ts` stammen, bei einer Kopfzeile, die mit einer `TAB_BAR` endet, aus `PAGE_HEADER_TABS`. Die Kopfzeile SHALL direktes Kind des Seiten-Wrappers sein und nicht in einem Element mit `overflow`, `transform` oder `max-w-*` liegen.

#### Scenario: Eine Trennlinie bei Tab-Leiste
- **WHEN** eine Kopfzeile mit einer Tab-Leiste endet (z. B. Einstellungen)
- **THEN** steht unter der Kopfzeile genau eine Linie, der Unterstrich der Tab-Leiste

#### Scenario: Schmale Seite
- **WHEN** der Inhalt einer Seite auf eine Spalte (`max-w-*`) begrenzt ist
- **THEN** trägt der Header die Begrenzung innen, sodass sein Grund trotzdem die volle Breite von `<main>` deckt
