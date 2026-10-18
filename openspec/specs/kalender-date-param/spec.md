# kalender-date-param Specification

## Purpose

Diese Spezifikation beschreibt die Capability `kalender-date-param`. (Automatisch normalisiert; Purpose bei Bedarf verfeinern.)

## Requirements

### Requirement: URL-Param-Navigation
KalenderPage SHALL einen optionalen Query-Parameter `?date=YYYY-MM-DD` akzeptieren. Wenn gesetzt, zeigt die Page die Woche (Montag bis Sonntag), die dieses Datum enthält. Jeder Wochenwechsel SHALL `date` per History-Replace auf den Montag der angezeigten Woche setzen.

#### Scenario: Gültiger date-Param
- **WHEN** die KalenderPage mit `?date=2026-10-21` (Mittwoch) aufgerufen wird
- **THEN** zeigt der Kalender die Woche vom 19. bis 25. Oktober 2026

#### Scenario: Ungültiger date-Param
- **WHEN** die KalenderPage mit `?date=foobar` aufgerufen wird
- **THEN** fällt die Page auf die aktuelle Woche zurück (kein Fehler)

#### Scenario: Kein date-Param
- **WHEN** die KalenderPage ohne Query-Param aufgerufen wird
- **THEN** zeigt der Kalender die aktuelle Woche

#### Scenario: Wochenwechsel schreibt die URL
- **WHEN** der Nutzer in der Woche ab 19.10.2026 auf „Nächste Woche“ tippt
- **THEN** enthält die URL `date=2026-10-26`
- **AND** ein Neuladen zeigt dieselbe Woche

### Requirement: Dashboard-Links zu Events
In DashboardPage SHALL Links in der „Nächste Events"-Sektion zu `/kalender?date=YYYY-MM-DD` (Datum des jeweiligen Events) navigieren, nicht zum bisherigen `g.link`-Wert.

#### Scenario: Klick auf Event im Dashboard
- **WHEN** der Nutzer auf ein Event in „Nächste Events" klickt
- **THEN** öffnet sich der Kalender mit der Woche des Events

### Requirement: Fokus-Parameter öffnet einen Termin
Die KalenderPage SHALL zusätzlich zu `?date=` einen optionalen Query-Parameter `focus=<type>-<id>` mit `type ∈ {game, training}` und numerischer `id` akzeptieren. Bei gültigem `focus` MUSS die Seite nach dem Laden:

1. die Woche aus `date` zeigen (bestehendes Verhalten des `date`-Parameters),
2. die Karte des Termins unterhalb der fixierten Kopfzeile in Sicht scrollen, sofern sie in der Woche sichtbar ist,
3. den Termin-Dialog des fokussierten Termins öffnen — mit denselben Inhalten und Aktionen wie beim Klick auf die Karte,
4. die Karte kurz (ca. 2 Sekunden) visuell hervorheben, sofern sie sichtbar ist,
5. `focus` danach aus der URL entfernen (History-Replace), sodass Neuladen oder Zurück-Navigation den Dialog nicht erneut öffnen; `date` bleibt erhalten.

Der Dialog SHALL auch dann öffnen, wenn der Termin durch einen aktiven Kalender-Filter (Typ, Mannschaft, Textfilter) ausgeblendet ist oder nicht in den geladenen Termindaten der Woche steht, solange der Nutzer ihn über die bestehenden Lese-Routen sehen darf.

#### Scenario: Deep-Link auf ein Spiel
- **WHEN** ein Nutzer `/kalender?date=2026-10-11&focus=game-17` öffnet
- **THEN** zeigt der Kalender die Woche vom 5. bis 11. Oktober 2026
- **THEN** ist der Termin-Dialog für Spiel 17 geöffnet
- **THEN** enthält die URL danach `date=2026-10-11`, aber kein `focus`

#### Scenario: Deep-Link auf ein Training
- **WHEN** ein Nutzer `/kalender?date=2026-10-14&focus=training-42` öffnet
- **THEN** ist der Termin-Dialog für Training 42 geöffnet

#### Scenario: Dialog schließen
- **WHEN** der per `focus` geöffnete Dialog geschlossen wird
- **THEN** bleibt der Kalender in der Woche des Termins
- **THEN** öffnet ein Neuladen der Seite den Dialog nicht erneut

#### Scenario: Termin nicht verfügbar
- **WHEN** ein Nutzer `/kalender?date=2026-10-11&focus=game-99999` öffnet und das Spiel existiert nicht oder ist für ihn nicht sichtbar
- **THEN** zeigt die Seite den Hinweis „Dieser Termin ist nicht verfügbar“
- **THEN** zeigt sie ansonsten die Woche vom 5. bis 11. Oktober 2026 normal, ohne Dialog

#### Scenario: Ungültiges Fokus-Format
- **WHEN** ein Nutzer `/kalender?date=2026-10-11&focus=foobar` öffnet
- **THEN** wird `focus` ignoriert und die Woche des 11. Oktober 2026 normal angezeigt
