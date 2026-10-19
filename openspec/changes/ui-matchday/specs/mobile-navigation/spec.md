## ADDED Requirements

### Requirement: Tab-Leiste unten in der Variante Matchday
Unter `<html data-ui="matchday">` SHALL die App auf Viewports unter 640 px eine fest stehende Tab-Leiste am unteren Rand zeigen, mit genau fünf Einträgen: Start, Kalender, Dienste, Chat, Mehr. Der Eintrag des Bereichs, zu dem die aktuelle Route gehört, MUSS hervorgehoben sein, auch auf Unterseiten. „Mehr“ MUSS die vollständige Navigation öffnen, die heute hinter dem Hamburger liegt; der Hamburger entfällt in dieser Variante. Der Chat-Eintrag MUSS die Zahl ungelesener Nachrichten zeigen. Der Hauptbereich MUSS unten so viel Platz lassen, dass die Leiste keinen Inhalt verdeckt (inklusive sicherer Bereich des Geräts). Ohne Variante und ab 640 px bleibt die bisherige Navigation unverändert.

#### Scenario: Tab-Leiste auf dem Handy
- **WHEN** ein Nutzer unter `data-ui="matchday"` bei 375 px Breite `/termine/spiel/42` öffnet
- **THEN** ist unten die Tab-Leiste sichtbar und „Kalender“ hervorgehoben

#### Scenario: Mehr öffnet die volle Navigation
- **WHEN** der Nutzer in der Tab-Leiste „Mehr“ antippt
- **THEN** öffnet sich die Navigation mit allen Einträgen, die ihm nach Rechten zustehen

#### Scenario: Klassisch keine Tab-Leiste
- **WHEN** die App ohne `data-ui` bei 375 px Breite gerendert wird
- **THEN** gibt es keine Tab-Leiste und der Hamburger öffnet die Navigation wie bisher
