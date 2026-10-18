# kalender-wochensicht Specification

## Purpose
TBD - created by archiving change kalender-wochensicht. Update Purpose after archive.

## Requirements

### Requirement: Kalender zeigt genau eine Woche als Zeitraster
Die KalenderPage SHALL genau eine Woche von Montag bis Sonntag (ISO 8601) zeigen, im heutigen Kalender-Aussehen, aber als Zeitraster: links eine Zeitachse, je Tag eine Spalte. Eine Monatsansicht gibt es nicht. Das gilt auf Handy und Desktop.

#### Scenario: Aktuelle Woche beim Öffnen
- **WHEN** ein Nutzer `/kalender` am Mittwoch, 21.10.2026 öffnet
- **THEN** zeigt der Kalender Montag 19.10. bis Sonntag 25.10.2026
- **AND** die Kopfzeile nennt „KW 43“ und den Zeitraum

### Requirement: Position und Höhe nach Uhrzeit
Jeder eintägige Termin SHALL auf Höhe seines Beginns stehen und so hoch sein wie seine Dauer. Eine Mindesthöhe (Desktop 56 px, Handy 52 px) SHALL nie unterschritten werden. Ein Spiel ohne eingetragenes Ende gilt als 2 Stunden lang.

#### Scenario: Training 19:00–20:30
- **WHEN** ein Training von 19:00 bis 20:30 dauert
- **THEN** beginnt die Kachel auf Höhe 19:00 und ist anderthalb Stunden hoch

#### Scenario: Sehr kurzer Termin
- **WHEN** ein Termin nur 15 Minuten dauert
- **THEN** ist seine Kachel genau so hoch wie die Mindesthöhe

#### Scenario: Spiel ohne Ende
- **WHEN** ein Spiel um 18:00 ohne Endzeit angesetzt ist
- **THEN** reicht seine Kachel bis 20:00

### Requirement: Sichtbarer Stundenbereich
Das Raster SHALL mindestens 16 bis 21 Uhr zeigen und sich auf den frühesten Beginn (inklusive Treffzeit) bzw. das späteste Ende der Termine der Woche erweitern.

#### Scenario: Vormittagstraining
- **WHEN** in der Woche ein Training um 10:00 beginnt
- **THEN** beginnt das Raster um 10 Uhr

### Requirement: Treffzeit als Vorlauf
Hat ein Spiel eine Treffzeit am Spieltag, SHALL über der Spielkachel ein heller, gestrichelter Vorlauf von der Treffzeit bis zum Anwurf stehen, beschriftet mit der Treffzeit. Treffzeit und -datum SHALL aus der API-Antwort stammen (`meet_time`, `meet_date`). Liegt das Treffen am Vortag, SHALL die Kachel selbst die Treffzeit mit „(Vortag)“ zeigen.

#### Scenario: Treffen eine Stunde vor Anwurf
- **WHEN** ein Spiel um 18:00 die Treffzeit 17:00 hat
- **THEN** steht über der Kachel ein Vorlauf von 17:00 bis 18:00 mit „17:00“

#### Scenario: Treffen am Vortag
- **WHEN** `meet_date` vor dem Spieldatum liegt
- **THEN** zeigt die Kachel die Treffzeit mit „(Vortag)“ und es gibt keinen Vorlauf

### Requirement: Gleichzeitige Termine
Überlappen sich Termine (einschließlich Vorlauf und Mindesthöhe), SHALL der Kalender sie am Desktop nebeneinander in gleich breiten Spuren zeigen, bei gleichem Beginn den längeren links. Auf dem Handy (< 640px) SHALL er sie versetzt übereinanderlegen; abgesagte Termine liegen dabei hinten.

#### Scenario: Zwei Trainings zur selben Zeit am Desktop
- **WHEN** zwei Trainings am selben Tag von 19:00 bis 20:30 stattfinden
- **THEN** ist jede Kachel halb so breit wie die Spalte

#### Scenario: Zwei Trainings zur selben Zeit auf dem Handy
- **WHEN** dieselbe Woche auf einem Viewport < 640px gezeigt wird
- **THEN** liegen die Kacheln versetzt übereinander

### Requirement: Aufklappen und Nach-vorne-Holen auf dem Handy
Auf dem Handy SHALL der erste Tipp auf einen Termin dessen Tag aufklappen (die Spalte wird deutlich breiter, die übrigen schmaler) und den Termin nach vorne holen, ohne ihn zu öffnen. Im aufgeklappten Tag SHALL ein Tipp auf einen verdeckten Termin diesen nach vorne holen und ein Tipp auf den vorderen oder einen unverdeckten Termin ihn öffnen; vom verdeckten Termin SHALL dort genug zum Antippen herausschauen.

#### Scenario: Erster Tipp
- **WHEN** der Nutzer auf dem Handy einen Termin in einem zugeklappten Tag antippt
- **THEN** wird die Spalte des Tages breiter und der Termin liegt vorne
- **AND** der Termin-Dialog öffnet sich nicht

#### Scenario: Verdeckten Termin vorholen
- **WHEN** im aufgeklappten Tag zwei Termine übereinanderliegen und der Nutzer den sichtbaren Rand des hinteren antippt
- **THEN** liegt dieser Termin vorne und der Dialog öffnet sich nicht

#### Scenario: Zweiter Tipp öffnet
- **WHEN** der Nutzer im aufgeklappten Tag den vorderen Termin antippt
- **THEN** öffnet sich der Termin-Dialog

### Requirement: Tageskopf und Desktop-Klick
Auf dem Handy SHALL ein Tipp auf den Tageskopf den Tag auf- bzw. zuklappen, und ein Wochenwechsel klappt zu. Am Desktop SHALL der erste Klick auf einen Termin ihn öffnen.

#### Scenario: Tageskopf
- **WHEN** der Nutzer auf dem Handy den Kopf eines aufgeklappten Tages antippt
- **THEN** klappt der Tag zu

#### Scenario: Desktop
- **WHEN** der Nutzer am Desktop einen Termin anklickt
- **THEN** öffnet sich der Termin-Dialog sofort

### Requirement: Echtes Ende kurzer Termine
Ist ein Termin kürzer, als die Mindesthöhe darstellt, SHALL ein Dauerbalken in Typfarbe am linken Rand der Kachel genau seine echte Dauer zeigen und mit einer Kerbe enden. Die Kachel SHALL Beginn und Ende als Zeit zeigen; in schmalen Spalten untereinander.

#### Scenario: 15-Minuten-Training
- **WHEN** ein Training von 17:30 bis 17:45 dauert
- **THEN** ist die Kachel so hoch wie die Mindesthöhe
- **AND** der Dauerbalken ist eine Viertelstunde hoch
- **AND** die Kachel zeigt „17:30“ und „17:45“

### Requirement: Kachelinhalt
Eine Kachel SHALL zeigen, soweit die Spaltenbreite es erlaubt: Typ-Symbol, Mannschaft (auf dem Handy unter dem Symbol), Uhrzeit, bei Spielen den Gegner, Dienststatus, Notiz-Symbol sowie Zu- und Absagen. Ein abgesagtes Training SHALL gedämpft und durchgestrichen erscheinen. Der vollständige Text steht im `title` und im Termin-Dialog, den ein Klick öffnet.

#### Scenario: Antippen
- **WHEN** der Nutzer eine Kachel antippt
- **THEN** öffnet sich der bestehende Termin-Dialog

### Requirement: Dienststatus und Notiz mit eigenen Symbolen
Offene Dienste, besetzte Dienste und Notiz SHALL je ein eigenes Symbol haben; ein gemeinsames Warndreieck ist nicht zulässig. Offene Dienste: `ClipboardList` mit Anzahl offener Plätze (`total_count − filled_count`) in `brand-danger`. Alle besetzt: `ClipboardCheck` gedämpft. Notiz: `StickyNote` gedämpft.

#### Scenario: Offene Dienste und Notiz zugleich
- **WHEN** ein Spiel 2 offene Dienstplätze und eine Notiz hat
- **THEN** zeigt die Kachel `ClipboardList` mit „2“ und `StickyNote`
- **AND** kein `AlertTriangle`

#### Scenario: Spiel ohne Dienste
- **WHEN** ein Spiel `slot_count = 0` hat
- **THEN** zeigt die Kachel kein Dienst-Symbol

### Requirement: Ganztagsband
Mehrtägige Termine und Abwesenheiten SHALL in einem Band oberhalb des Zeitrasters stehen, an jedem Tag, den sie abdecken. Abwesenheiten zeigen auf der Fläche die Art (Urlaub, Verletzung), den Namen nur im Tooltip und im Dialog; ihre Farbe richtet sich nach der Herkunft.

#### Scenario: Turnier über zwei Tage
- **WHEN** ein Event vom 24. bis 25.10.2026 dauert
- **THEN** steht es am Samstag und Sonntag im Ganztagsband und nicht im Zeitraster

### Requirement: Wochen-Navigation
Die fixierte Kopfzeile SHALL „Vorherige Woche“, „Nächste Woche“, „Heute“ (deaktiviert in der aktuellen Woche) und die Kalenderwoche mit Zeitraum zeigen. Horizontales Wischen über das Raster SHALL die Woche wechseln. In der aktuellen Woche SHALL eine Linie die aktuelle Uhrzeit am heutigen Tag markieren.

#### Scenario: Wischen
- **WHEN** der Nutzer auf dem Handy über das Raster nach rechts wischt
- **THEN** zeigt der Kalender die vorige Woche

### Requirement: Laden je Woche
Der Kalender SHALL Spiele, Trainings und Abwesenheiten nur für die angezeigte Woche laden (`from`/`to`) und bei Live-Ereignissen nur diese Woche neu laden. Je Datenquelle SHALL nur die jüngste Anfrage gelten: eine überholte wird abgebrochen, ihre Antwort verworfen.

#### Scenario: Schneller Wochenwechsel
- **WHEN** der Nutzer zweimal schnell weiterschaltet und die Antwort der Zwischenwoche erst danach eintrifft
- **THEN** zeigt der Kalender die Termine der angezeigten Woche
- **AND** die Anfrage der Zwischenwoche ist abgebrochen

#### Scenario: Wochenwechsel lädt neu
- **WHEN** der Nutzer zur nächsten Woche wechselt
- **THEN** ruft der Kalender `GET /api/games` mit `from`/`to` der neuen Woche auf
