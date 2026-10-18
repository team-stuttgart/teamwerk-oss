# api-routes Specification

## Purpose

Diese Spezifikation beschreibt die Capability `api-routes`. (Automatisch normalisiert; Purpose bei Bedarf verfeinern.)

## Requirements

### Requirement: Teams-Endpoint ist rollenabhängig

`GET /api/teams` SHALL die Mannschaften liefern, die der aufrufende Nutzer im
Mannschafts-Filter auswählen können muss. Die Antwort ist die **Vereinigung** aller Wege, auf
denen er an einer Mannschaft hängt — nie die Menge eines einzelnen Wegs:

- `admin` oder Vereinsfunktion `vorstand`: alle Teams inklusive inaktiver, ohne
  Kader-Filterung.
- Vereinsfunktion `sportliche_leitung`: alle Teams mit aktivem Kader.
- Alle übrigen Nutzer: alle Teams mit aktivem Kader, an denen sie über **mindestens einen**
  der folgenden Wege hängen — eigener Stammkader, eigener Trainer-Eintrag, eigener
  erweiterter Kader, Stammkader eines Kindes (`family_links`), erweiterter Kader eines
  Kindes. Das ist die Menge des Views `user_accessible_teams`.

Eine Vereinsfunktion SHALL die Zugehörigkeiten eines Nutzers **erweitern, nie ersetzen**: wer
Trainer ist und zugleich Elternteil, erhält sein Trainer-Team **und** die Mannschaften seiner
Kinder.

Der Query-Parameter `?scope` engt die Antwort für bestimmte Aufrufer ein:

- `?scope=duties` (Dienstbörse): Stammkader und erweiterter Kader von Nutzer und Kindern,
  vereinigt mit den Trainer-Teams des Nutzers — die Menge, aus der die Dienstbörse ihre
  Gruppen bildet. Der erweiterte Kader belegt dort Dienste als Aushilfe; für ihn gilt der
  Statusfilter `members.status <> 'ausgetreten'`.
- `?scope=attendance-stats` und `?scope=diary-stats`: nur die eigenen Trainer-Teams, für
  Nutzer ohne `admin`/`sportliche_leitung` (bei `diary-stats` zusätzlich ohne `vorstand`).
  Diese beiden Scopes speisen eine **Navigation** statt einer Filterung: die Statistikseiten
  springen auf das erste zurückgegebene Team, dessen Abruf danach gegen
  `attendance.canSeeTeamStats` bzw. `trainingdiary.canSeeTeamDiary` läuft. Eine weitere
  Menge führte dort zu einem Selektor, dessen Auswahl mit HTTP 403 endet.

#### Scenario: Vorstand ruft Teams ab

- **WHEN** ein User mit Vereinsfunktion `vorstand` `GET /api/teams` aufruft
- **THEN** liefert der Endpoint alle Teams inklusive inaktiver zurück

#### Scenario: Trainer ruft Teams ab

- **WHEN** ein User mit Vereinsfunktion `trainer` ohne weitere Zugehörigkeiten
  `GET /api/teams` aufruft
- **THEN** liefert der Endpoint nur Teams zurück, in deren Kader der aktiven Saison er als
  Trainer eingetragen ist

#### Scenario: Trainer, der zugleich Elternteil ist

- **WHEN** ein User mit Vereinsfunktion `trainer` eine Mannschaft trainiert und über
  `family_links` Kinder im Stammkader einer zweiten und im erweiterten Kader einer dritten
  Mannschaft hat und `GET /api/teams` aufruft
- **THEN** enthält die Antwort alle drei Mannschaften

#### Scenario: Derselbe Nutzer ruft den Dienst-Filter ab

- **WHEN** derselbe User `GET /api/teams?scope=duties` aufruft
- **THEN** enthält die Antwort seine Trainer-Mannschaft, die Stammkader-Mannschaft seines
  Kindes und die Mannschaft, in der das Kind im erweiterten Kader steht

#### Scenario: Spieler ruft Teams ab

- **WHEN** ein User ohne Vereinsfunktion `GET /api/teams` aufruft
- **THEN** liefert der Endpoint die Teams mit aktivem Kader, an denen er oder eines seiner
  Kinder über Stamm- oder erweiterten Kader hängt

#### Scenario: Teamselektor der Anwesenheitsstatistik

- **WHEN** ein User mit Vereinsfunktion `trainer`, der zugleich Elternteil ist,
  `GET /api/teams?scope=attendance-stats` aufruft
- **THEN** liefert der Endpoint nur seine Trainer-Teams

#### Scenario: Ausgetretenes Mitglied im erweiterten Kader

- **WHEN** ein User, dessen Mitglied mit `status = 'ausgetreten'` nur im erweiterten Kader
  einer Mannschaft steht, `GET /api/teams?scope=duties` aufruft
- **THEN** enthält die Antwort diese Mannschaft nicht

### Requirement: Keine /admin-Präfix-Routen

Die API SHALL keine Routen unter `/api/` mehr exponieren. Alle bisherigen `/api/*`-Routen MÜSSEN unter ihrem kanonischen Ressource-Pfad `/api/{ressource}` erreichbar sein. Zugriffskontrolle erfolgt ausschließlich über Middleware-Gruppen.

#### Scenario: Vorstand ruft Vereinskonfiguration ab
- **WHEN** ein User mit Vereinsfunktion `vorstand` `GET /api/club` aufruft
- **THEN** liefert der Endpoint die Vereinskonfiguration zurück (bisher: `GET /api/club`)

#### Scenario: Unautorisierter Zugriff auf privilegierte Route
- **WHEN** ein User ohne ausreichende Berechtigung eine privilegierte Route aufruft (z.B. `GET /api/club`)
- **THEN** antwortet der Server mit HTTP 403

### Requirement: Teams für die Rückmelde-Matrix
`GET /api/teams?scope=rsvp-matrix` SHALL genau die Mannschaften mit Kader der aktiven Saison liefern, deren Rückmelde-Matrix der Aufrufer lesen darf: mit vereinsweitem `training: read` alle, sonst die Mannschaften aus `user_accessible_teams` der aktiven Saison.

#### Scenario: Funktion mit Spielbetrieb ohne Training
- **WHEN** ein Nutzer mit vereinsweitem `spielbetrieb: read`, ohne `training` und ohne eigene Mannschaft `GET /api/teams?scope=rsvp-matrix` aufruft
- **THEN** ist die Liste leer, während `GET /api/teams` alle Mannschaften liefert

#### Scenario: Vorstand
- **WHEN** ein Nutzer mit der Funktion `vorstand` (`training: read`) `GET /api/teams?scope=rsvp-matrix` aufruft
- **THEN** enthält die Liste alle Mannschaften mit Kader der aktiven Saison

#### Scenario: Elternteil
- **WHEN** ein Elternteil ohne Vereinsfunktion, dessen Kind im Kader von Team A steht, `GET /api/teams?scope=rsvp-matrix` aufruft
- **THEN** enthält die Liste genau Team A

### Requirement: Spieleliste nach Zeitfenster
`GET /api/games` SHALL die optionalen Query-Parameter `from` und `to` (`YYYY-MM-DD`, inklusiv) annehmen. Sind beide gesetzt, liefert die Route alle für den Aufrufer sichtbaren Spiele, deren Zeitraum (`date` bis `end_date`, ohne `end_date` nur `date`) das Fenster berührt, ohne die Seitenbegrenzung von `httpx.Paging`; `total` ist dann die Zahl der gelieferten Spiele. Das Fenster SHALL höchstens 62 Tage umfassen. Die Sichtbarkeit ist dieselbe wie ohne Fenster. Ohne die Parameter bleibt das Verhalten unverändert.

#### Scenario: Wochenfenster
- **WHEN** `GET /api/games?from=2026-10-19&to=2026-10-25` aufgerufen wird
- **THEN** antwortet die Route mit 200 und genau den sichtbaren Spielen dieser Woche
- **AND** auch bei mehr als 200 Spielen in der Saison fehlt keines aus dem Fenster

#### Scenario: Mehrtägiges Event ragt ins Fenster
- **WHEN** ein Event vom 17.10. bis 20.10.2026 existiert und das Fenster am 19.10. beginnt
- **THEN** ist das Event in der Antwort enthalten

#### Scenario: Ungültiges Datum
- **WHEN** `GET /api/games?from=foobar&to=2026-10-25` aufgerufen wird
- **THEN** antwortet die Route mit 400 und `{"error":"invalid_date"}`

#### Scenario: Fenster zu groß
- **WHEN** `GET /api/games?from=2000-01-01&to=2100-12-31` aufgerufen wird
- **THEN** antwortet die Route mit 400 und `{"error":"date_range_too_large"}`

#### Scenario: Nur ein Parameter
- **WHEN** nur `from` oder nur `to` gesetzt ist
- **THEN** antwortet die Route mit 400 und `{"error":"invalid_date"}`

### Requirement: Meine Spiele nach Zeitfenster
`GET /api/games/my` SHALL ein Zeitfenster `from`/`to` (`YYYY-MM-DD`, inklusiv) verwenden. Fehlt eine Grenze, gilt heute − 365 Tage bzw. heute + 365 Tage. Das Fenster SHALL höchstens 1500 Tage umfassen; ein ungültiges Datum oder `to` vor `from` ergibt 400 `invalid_date`, ein zu großes Fenster 400 `date_range_too_large`. Die Grenze schützt vor Abfragen über Jahrzehnte (gemessen ohne Grenze: 1,7 s und 2,7 MB je Aufruf); das Fenster von `/termine` (`terminLoadWindow`, auch bei veralteter aktiver Saison) liegt darunter.

#### Scenario: Ohne Fenster
- **WHEN** `GET /api/games/my` ohne Parameter aufgerufen wird
- **THEN** enthält die Antwort die sichtbaren Spiele von heute − 365 bis heute + 365 Tage, ältere nicht

#### Scenario: Fenster zu groß
- **WHEN** `GET /api/games/my?from=2000-01-01&to=2100-12-31` aufgerufen wird
- **THEN** antwortet die Route mit 400 und `{"error":"date_range_too_large"}`

#### Scenario: Fenster von /termine bei veralteter Saison
- **WHEN** `GET /api/games/my?from=2025-07-01&to=2027-10-18` (839 Tage) aufgerufen wird
- **THEN** antwortet die Route mit 200
