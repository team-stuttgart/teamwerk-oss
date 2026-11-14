# nutzerkonto-schliessen Specification

## Purpose
TBD - created by archiving change nutzerkonto-schliessen. Update Purpose after archive.

## Requirements

### Requirement: Konto schließen
Das System SHALL über `POST /api/users/{id}/close` mit dem Body `{"anonymization": "none" | "pseudonym" | "anonym"}` ein Nutzerkonto endgültig schließen. Die Route SHALL vereinsweit `konten_schliessen: write` verlangen. Das Schließen SHALL Zeitpunkt und schließenden Nutzer festhalten und SHALL NOT umkehrbar sein; es gibt keine Route zum Wiedereröffnen. Die Daten des Kontos SHALL erhalten bleiben, soweit nicht eine Stufe der Datenreduktion gewählt ist. Der verknüpfte Mitgliedsdatensatz (Stammdaten, Status, Beitrags- und Bankdaten, Kader) SHALL unverändert bleiben, abgesehen von der Trennung beim Anonymisieren. Nach Erfolg SHALL der Server `users` broadcasten und mit 204 antworten.

#### Scenario: Konto ohne Datenreduktion schließen
- **WHEN** ein Nutzer mit `konten_schliessen: write` ein offenes Konto mit `anonymization: "none"` schließt
- **THEN** antwortet der Server mit 204, das Konto ist als geschlossen markiert und Name, E-Mail und Chat-Texte bleiben unverändert

#### Scenario: Ohne Recht
- **WHEN** ein Nutzer ohne `konten_schliessen: write` ein Konto schließen will
- **THEN** antwortet der Server mit 403 und das Konto bleibt offen

#### Scenario: Unbekanntes Konto
- **WHEN** das Konto mit der ID nicht existiert
- **THEN** antwortet der Server mit 404

#### Scenario: Bereits geschlossen
- **WHEN** das Konto schon geschlossen ist
- **THEN** antwortet der Server mit 409 `account_closed` und ändert nichts

#### Scenario: Ungültige Stufe
- **WHEN** der Body eine andere Stufe als `none`, `pseudonym` oder `anonym` nennt
- **THEN** antwortet der Server mit 400 und das Konto bleibt offen

#### Scenario: Eigenes Konto
- **WHEN** ein Nutzer sein eigenes Konto schließen will
- **THEN** antwortet der Server mit 400 und das Konto bleibt offen

#### Scenario: Admin-Konto durch Nicht-Admin
- **WHEN** ein Nutzer ohne System-Rolle `admin` ein Konto mit System-Rolle `admin` schließen will
- **THEN** antwortet der Server mit 403

#### Scenario: Mitgliedsdatensatz bleibt
- **WHEN** ein Konto mit verknüpftem Mitglied geschlossen wird
- **THEN** sind Status, Stammdaten und Kader-Zuordnungen des Mitglieds unverändert

### Requirement: Geschlossenes Konto hat keinen Zugang
Ein geschlossenes Konto SHALL sich weder per E-Mail noch per Login-Name anmelden, kein Token erneuern, kein Passwort zurücksetzen und nicht über Einladung oder Aktivierung wieder anmeldefähig werden. Beim Schließen SHALL das System alle Refresh-Tokens, Passwort-Reset- und E-Mail-Änderungs-Tokens, Push-Abos und den Kalender-Feed des Kontos widerrufen. Ein noch gültiger Access-Token SHALL spätestens mit seinem Ablauf wirkungslos werden. Die E-Mail-Adresse und der Login-Name SHALL nach dem Schließen für ein neues Konto frei sein.

#### Scenario: Anmeldung nach dem Schließen
- **WHEN** sich jemand mit E-Mail und richtigem Passwort eines geschlossenen Kontos anmeldet
- **THEN** antwortet der Server wie bei falschen Zugangsdaten mit 401

#### Scenario: Token-Refresh nach dem Schließen
- **WHEN** ein Client nach dem Schließen mit einem vorher ausgestellten Refresh-Cookie einen neuen Access-Token anfordert
- **THEN** antwortet der Server mit 401

#### Scenario: Passwort-Reset
- **WHEN** für die E-Mail eines geschlossenen Kontos ein Passwort-Reset angefordert wird
- **THEN** wird keine Mail versandt und die Antwort unterscheidet sich nicht von der für eine unbekannte Adresse

#### Scenario: Kalender-Feed
- **WHEN** der iCal-Feed eines geschlossenen Kontos abgerufen wird
- **THEN** antwortet der Server mit 404

#### Scenario: Neues Konto mit derselben E-Mail
- **WHEN** nach dem Schließen ein neues Konto mit der E-Mail des geschlossenen angelegt wird
- **THEN** gelingt das, und das geschlossene Konto bleibt geschlossen

### Requirement: Geschlossenes Konto ist kein Empfänger
Ein geschlossenes Konto SHALL keine Push-Nachrichten, keine Mails und keine Einträge im Event-Log mehr erhalten. Es SHALL in keiner Auswahlliste für Personen (Nutzer-Picker, Chat-Kontakte, Dienst-Zuteilung, Empfänger von Mitteilungen) erscheinen und nicht als Empfänger einer Lesebestätigung zählen. Künftige Dienst-Zuteilungen des Kontos SHALL beim Schließen freigegeben werden; vergangene bleiben erhalten. Neue Direktnachrichten an ein geschlossenes Konto SHALL mit 409 `account_closed` abgelehnt werden.

#### Scenario: Mannschaftstermin geändert
- **WHEN** ein Termin einer Mannschaft geändert wird, in der ein geschlossenes Konto Spieler oder Elternteil war
- **THEN** erhält das geschlossene Konto weder Push noch Event-Log-Eintrag

#### Scenario: Mail-Erinnerung an Dienste
- **WHEN** der Scheduler Mail-Erinnerungen an offene Dienste versendet
- **THEN** geht an die Adresse eines geschlossenen Kontos keine Mail

#### Scenario: Künftiger Dienst
- **WHEN** ein Konto mit einer Dienst-Zuteilung für nächste Woche und einer von letzter Woche geschlossen wird
- **THEN** ist der künftige Dienst wieder offen und der vergangene weiter dem Konto zugeordnet

#### Scenario: Picker
- **WHEN** ein Nutzer die Personenauswahl einer Mitteilung oder eines Chats öffnet
- **THEN** fehlt das geschlossene Konto in der Liste

#### Scenario: Direktnachricht
- **WHEN** jemand in einer Direktkonversation mit einem geschlossenen Konto eine Nachricht senden will
- **THEN** antwortet der Server mit 409 `account_closed`

### Requirement: Datenreduktion in Stufen
Die Datenreduktion SHALL die Stufen `none`, `pseudonym` und `anonym` kennen, in dieser Reihenfolge zunehmend. Über `POST /api/users/{id}/anonymize` mit `{"anonymization": "pseudonym" | "anonym"}` SHALL ein bereits geschlossenes Konto nachträglich reduziert werden können; die Route SHALL vereinsweit `konten_schliessen: write` verlangen, `users` broadcasten und mit 204 antworten. Eine Stufe SHALL nur erhöht, nie gesenkt oder wiederholt werden. Die Datenreduktion SHALL NOT umkehrbar sein.

#### Scenario: Nachträglich pseudonymisieren
- **WHEN** ein geschlossenes Konto der Stufe `none` mit `pseudonym` reduziert wird
- **THEN** antwortet der Server mit 204 und das Konto trägt die Stufe `pseudonym`

#### Scenario: Von Pseudonym zu Anonym
- **WHEN** ein Konto der Stufe `pseudonym` mit `anonym` reduziert wird
- **THEN** antwortet der Server mit 204 und das Konto trägt die Stufe `anonym`

#### Scenario: Stufe senken
- **WHEN** ein Konto der Stufe `anonym` mit `pseudonym` reduziert werden soll
- **THEN** antwortet der Server mit 409 und das Konto bleibt unverändert

#### Scenario: Offenes Konto
- **WHEN** ein noch offenes Konto über `/anonymize` reduziert werden soll
- **THEN** antwortet der Server mit 409 `account_not_closed`

#### Scenario: Ohne Recht
- **WHEN** ein Nutzer ohne `konten_schliessen: write` ein geschlossenes Konto reduzieren will
- **THEN** antwortet der Server mit 403

### Requirement: Pseudonymisieren entfernt persönliche Daten
Bei der Stufe `pseudonym` SHALL das System am Konto E-Mail, Login-Name, Wiederherstellungs-E-Mail, Passwort und Passwort-Historie, Telefonnummern, Adresse, Geburtsdatum, Foto (samt Datei), Sichtbarkeits- und Fahrzeugangaben, Benachrichtigungs-Einstellungen und den persönlichen Event-Log löschen. Der Anzeigename SHALL „Ehemaliges Mitglied #XXXX“ lauten, wobei XXXX ein zufälliges, je Konto eindeutiges und dauerhaft gleiches Kürzel aus vier Zeichen ist, das keinen Rückschluss auf Person oder Konto-ID zulässt. Die Verknüpfung zum Mitgliedsdatensatz SHALL bestehen bleiben, sodass nur wer Mitglieder lesen darf das Konto einer Person zuordnen kann.

#### Scenario: Anzeigename
- **WHEN** ein Konto pseudonymisiert wurde
- **THEN** erscheint es in Chat, Dienstlisten und Spielberichten als „Ehemaliges Mitglied #“ gefolgt von seinem Kürzel, und zwei pseudonymisierte Konten tragen verschiedene Kürzel

#### Scenario: Kontaktdaten weg
- **WHEN** ein Konto pseudonymisiert wurde
- **THEN** liefern Kontakt-, Profil- und Nutzerlisten-Routen für dieses Konto weder E-Mail noch Telefon, Adresse, Geburtsdatum oder Foto, und die Fotodatei ist gelöscht

#### Scenario: Zuordnung über Mitgliedschaft
- **WHEN** ein Nutzer mit `mitglieder: read` das Mitglied eines pseudonymisierten Kontos öffnet
- **THEN** sieht er weiterhin die Verknüpfung zum Konto

### Requirement: Anonymisieren trennt die Zuordnung
Die Stufe `anonym` SHALL alles der Stufe `pseudonym` umfassen. Zusätzlich SHALL der Anzeigename „Ehemaliges Mitglied“ ohne Kürzel lauten, das Kürzel SHALL gelöscht werden, und die Verknüpfungen des Kontos zum Mitgliedsdatensatz und als Elternteil zu Kindern SHALL getrennt werden. Der Mitgliedsdatensatz selbst SHALL dabei unverändert bleiben.

#### Scenario: Anzeigename ohne Kürzel
- **WHEN** zwei Konten anonymisiert wurden
- **THEN** erscheinen beide als „Ehemaliges Mitglied“ und sind in der Anzeige nicht unterscheidbar

#### Scenario: Mitglied ohne Konto
- **WHEN** ein Konto mit verknüpftem Mitglied anonymisiert wird
- **THEN** hat das Mitglied danach kein verknüpftes Konto mehr, seine Stammdaten sind unverändert

#### Scenario: Eltern-Verknüpfung
- **WHEN** ein Elternkonto anonymisiert wird
- **THEN** ist es keinem Kind mehr als Elternteil zugeordnet, und die Kinder bleiben unverändert

### Requirement: Chat-Inhalte werden bei Datenreduktion entfernt
Bei den Stufen `pseudonym` und `anonym` SHALL das System von allen Chat-Nachrichten des Kontos den Text, angehängte Bilder (Dateien und Medienzeilen) sowie Frage und Antworttexte eigener Umfragen entfernen. Die Nachricht selbst SHALL als Ereignis mit Absender, Zeitpunkt, Konversation, Antwortbezug, Reaktionen, Umfrage-Stimmen und Lesestand erhalten bleiben und in jeder Konversation wie eine gelöschte Nachricht („Nachricht gelöscht“) erscheinen. Die Suche SHALL entfernte Texte nicht mehr finden. Mitteilungen (Broadcasts), Spielberichte, Dateien und Videos des Kontos SHALL unverändert bleiben.

#### Scenario: Nachricht im Verlauf
- **WHEN** ein Mitglied eine Konversation öffnet, in der ein inzwischen pseudonymisiertes Konto geschrieben hat
- **THEN** stehen dessen Nachrichten an ihrer Stelle im Verlauf mit Zeitpunkt und Absender „Ehemaliges Mitglied #XXXX“, ohne Text und Bild, als „Nachricht gelöscht“

#### Scenario: Text nicht mehr in der Datenbank
- **WHEN** ein Konto pseudonymisiert wurde
- **THEN** enthält keine Nachricht dieses Kontos mehr ihren ursprünglichen Text, auch nicht eine vorher schon gelöschte

#### Scenario: Antwort eines anderen
- **WHEN** ein anderes Mitglied auf eine Nachricht des Kontos geantwortet hatte
- **THEN** bleibt die Antwort mit ihrem Text erhalten, das Zitat zeigt den Hinweis auf eine gelöschte Nachricht

#### Scenario: Lesestand bleibt
- **WHEN** ein Konto pseudonymisiert wird
- **THEN** ändern sich die ungelesen-Zähler der anderen Mitglieder der betroffenen Konversationen nicht

#### Scenario: Suche
- **WHEN** jemand nach einem Wort sucht, das nur in einer Nachricht des pseudonymisierten Kontos stand
- **THEN** liefert die Suche keinen Treffer

#### Scenario: Ohne Datenreduktion
- **WHEN** ein Konto mit `anonymization: "none"` geschlossen wird
- **THEN** bleiben seine Chat-Nachrichten mit Text und Bild sichtbar

### Requirement: Nutzerverwaltung zeigt geschlossene Konten
`GET /api/users` SHALL je Konto `closed_at` und die Stufe `anonymization` liefern und SHALL über `?status=open|closed|all` filtern; ohne Angabe SHALL es nur offene Konten liefern. Die Nutzerverwaltung SHALL Konten schließen und reduzieren nur anbieten, wenn der Nutzer die Capability `close_users` hat, und das Schließen erst nach Eintippen des Kontonamens ausführen.

#### Scenario: Standardliste
- **WHEN** ein Nutzer mit `nutzer: write` die Nutzerliste ohne Filter abruft
- **THEN** enthält sie keine geschlossenen Konten

#### Scenario: Filter geschlossen
- **WHEN** er `?status=closed` abruft
- **THEN** enthält die Liste nur geschlossene Konten mit Zeitpunkt und Stufe

#### Scenario: Aktion ohne Capability
- **WHEN** ein Nutzer mit `nutzer: write`, aber ohne `konten_schliessen: write` die Nutzerverwaltung öffnet
- **THEN** sieht er keine Aktion „Konto schließen“
