## MODIFIED Requirements

### Requirement: Anzeige des Hinweises im Frontend

Das System SHALL einen vorhandenen Hinweistext (`note.trim() !== ""`) an
jeder Stelle, an der der Termin gerendert wird, mit einem
`<StickyNote>`-Icon (`lucide-react`) in `text-brand-text-muted` markieren.
Der Hinweis ist eine Information, kein Alarm: Rot (`brand-danger`) bleibt
offenen Diensten und Absagen vorbehalten. Die Anzeigeform SHALL sich am
verfügbaren Platz orientieren:

- **Kompakt** (Dashboard-Termin-Row, schmale Kalender-Spalte): nur Icon,
  voller Text über `title`-Attribut als Browser-Tooltip.
- **Breit** (`EventInfoModal`, Termin-Card in `/termine`, Detailseite
  `/termine/:id`, Kalender-Karte mit ausreichender Breite): Icon plus
  Hinweistext in `text-brand-text`; auf Kalender-Karten nur die erste
  Zeile, abgeschnitten.

Berechtigte SHALL im `EventInfoModal` und auf der Detailseite einen
**Inline-Editor** (Textarea + 200-Zeichen-Counter + Speichern-Button)
zum Anlegen/Ändern des Hinweises erhalten.

#### Scenario: Kalender-Tile zeigt Icon ohne Text

- **WHEN** ein Termin in einer schmalen Kalender-Spalte gerendert wird und
  einen nicht-leeren Hinweis hat
- **THEN** rendert die Karte ein `<StickyNote>`-Icon
- **AND** die Karte trägt den Hinweis im `title`
- **AND** der Hinweistext selbst wird **nicht** als sichtbarer Text
  gerendert

#### Scenario: Termin-Card in /termine zeigt Icon plus vollen Text

- **WHEN** eine Termin-Card in `/termine` gerendert wird und einen
  nicht-leeren Hinweis hat
- **THEN** rendert die Card unter dem `MapsLink` eine eigene Zeile mit
  `<StickyNote>`-Icon und dem vollständigen Hinweistext

#### Scenario: Kein Warndreieck für Hinweise

- **WHEN** ein Termin mit Hinweis irgendwo in der Anwendung gerendert wird
- **THEN** erscheint für den Hinweis kein `<AlertTriangle>`-Icon

#### Scenario: Berechtigter Trainer sieht Inline-Editor im EventInfoModal

- **WHEN** ein Trainer eines beteiligten Teams das `EventInfoModal` für
  ein Training öffnet
- **THEN** ist eine Textarea + Speichern-Button sichtbar, mit dem 200-
  Zeichen-Counter
- **AND** Speichern ruft `PUT /api/trainings/{id}/note`

#### Scenario: Standard-User sieht im EventInfoModal nur die Anzeige

- **WHEN** ein Standard-User ohne Schreibrecht das `EventInfoModal` öffnet
- **THEN** ist (bei vorhandenem Hinweis) Icon + Text sichtbar
- **AND** kein Editor und kein Edit-Button sichtbar
