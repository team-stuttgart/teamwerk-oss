# Spec Delta

## ADDED Requirements

### Requirement: Analyse am Video ablegen
Das System SHALL je Video höchstens eine Analyse aus SpielWERK speichern. Hochladen SHALL nur, wer für dieses Video hochladen darf (Trainer des Teams, vereinsweites `videos: write` oder eine Zuweisung auf einen Video-Dienst des Spiels). Eine erneut hochgeladene Analyse SHALL die vorhandene vollständig ersetzen.

#### Scenario: Trainer lädt eine Analyse hoch
- **WHEN** ein Trainer des Teams für ein fertig verarbeitetes Video ein gültiges Analyse-Archiv hochlädt
- **THEN** speichert der Server das Archiv und antwortet mit 201 und den Metadaten
- **AND** Liste und Detail des Videos zeigen „Analyse vorhanden“ mit dem Zeitpunkt

#### Scenario: Erneutes Hochladen ersetzt
- **WHEN** für ein Video mit Analyse ein neues gültiges Archiv hochgeladen wird
- **THEN** liegt danach nur noch das neue Archiv auf dem Server

#### Scenario: Ohne Upload-Recht
- **WHEN** ein Spieler oder Elternteil des Teams eine Analyse hochladen will
- **THEN** antwortet der Server mit 403 und speichert nichts

#### Scenario: Video noch nicht fertig
- **WHEN** für ein Video, das nicht den Status `ready` hat, eine Analyse hochgeladen wird
- **THEN** antwortet der Server mit 409

### Requirement: Archiv wird am Inhalt geprüft
Der Server SHALL nur ZIP-Archive annehmen, deren Einträge sämtlich in der festen Namensliste stehen, die höchstens 100 MB groß sind und entpackt höchstens 400 MB ergeben, die ein `manifest.json` mit unterstützter `format_version` enthalten und deren Videolänge zum Video passt. Die Aufstellung in `match.json` SHALL keine Namen und keine Mitglieds-IDs enthalten.

#### Scenario: Fremde Datei im Archiv
- **WHEN** das Archiv einen Eintrag außerhalb der Namensliste, ein Verzeichnis, einen Pfad mit `..` oder einen absoluten Pfad enthält
- **THEN** antwortet der Server mit 400 und speichert nichts

#### Scenario: Kein ZIP
- **WHEN** der Body kein ZIP-Archiv ist, gleich welcher `Content-Type` behauptet wird
- **THEN** antwortet der Server mit 400 `invalid_archive`

#### Scenario: Zu groß
- **WHEN** das Archiv größer als 100 MB ist oder entpackt mehr als 400 MB ergibt
- **THEN** antwortet der Server mit 413 bzw. 400 und speichert nichts

#### Scenario: Falsches Video
- **WHEN** die im Manifest angegebene Videolänge um mehr als 2 s von der Länge des Videos abweicht
- **THEN** antwortet der Server mit 400 `video_mismatch`

#### Scenario: Namen in der Aufstellung
- **WHEN** `match.json` in der Aufstellung Namen oder Mitglieds-IDs enthält
- **THEN** antwortet der Server mit 400 `names_not_allowed`

### Requirement: Analyse sichtbar wie das Video
Metadaten und Archiv einer Analyse SHALL genau die Nutzer abrufen können, die das zugehörige Video öffnen dürfen. Für alle anderen SHALL der Server 404 antworten.

#### Scenario: Spieler des Teams lädt die Analyse
- **WHEN** ein aktiver Spieler des Teams das Analyse-Archiv abruft
- **THEN** liefert der Server das Archiv als `application/zip` mit `Content-Disposition: attachment`

#### Scenario: Fremder Nutzer
- **WHEN** ein Nutzer, der das Video nicht sehen darf, Metadaten oder Archiv abruft
- **THEN** antwortet der Server mit 404

#### Scenario: Keine Analyse vorhanden
- **WHEN** für ein sichtbares Video keine Analyse existiert
- **THEN** antwortet der Server mit 404 `not_found`

### Requirement: Analyse löschen und Lebensdauer
Eine Analyse SHALL löschen dürfen, wer die Videos des Teams verwalten darf oder wer sie hochgeladen hat. Wird das Video gelöscht, SHALL die Analyse mit Zeile und Datei mit gelöscht werden.

#### Scenario: Hochladender löscht
- **WHEN** der Nutzer, der die Analyse hochgeladen hat, sie löscht
- **THEN** antwortet der Server mit 204 und Zeile und Datei sind entfernt

#### Scenario: Video wird gelöscht
- **WHEN** ein Video mit Analyse gelöscht wird
- **THEN** existieren danach weder die Analyse-Zeile noch das Archiv
