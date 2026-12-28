# Spec Delta

## Purpose

Private Unterhaltungen sind nur auf den Geräten der Beteiligten lesbar, nicht auf dem Server oder in Backups.

## ADDED Requirements

### Requirement: Nachrichten sind Ende-zu-Ende-verschlüsselt

Bei `CHAT_E2EE=on` SHALL das Gerät Text, Zitate, Bilder und Umfragetexte von Direkt- und Gruppenchats vor dem Senden verschlüsseln. Der Server MUST Klartext ablehnen. Kann das Gerät nicht verschlüsseln, MUST es das Senden verweigern.

#### Scenario: Einzelchat
- **WHEN** Max Erika eine Nachricht schreibt
- **THEN** liest Erika sie auf ihrem Gerät und die Datenbank enthält ihren Text nicht

#### Scenario: Klartext an den Server
- **WHEN** ein veralteter Client eine Nachricht im Klartext sendet
- **THEN** antwortet der Server mit 400 `encryption_required` und speichert nichts

### Requirement: Schlüsselaustausch ist hybrid quantensicher

Das System SHALL Chat-Schlüssel mit X-Wing (X25519 + ML-KEM-768) für jedes Mitglied einzeln verpacken.

#### Scenario: Verpackter Schlüssel
- **WHEN** ein Gerät einen neuen Chat-Schlüssel verteilt
- **THEN** kann ihn nur der Konto-Schlüssel des jeweiligen Mitglieds öffnen

### Requirement: Mitgliederwechsel erneuert den Chat-Schlüssel

Ändern sich die Mitglieder oder der Konto-Schlüssel eines Mitglieds, MUST der Server Nachrichten mit dem alten Chat-Schlüssel ablehnen, bis ein neuer verteilt ist.

#### Scenario: Austritt
- **WHEN** Uwe aus der Gruppe entfernt wird und danach jemand schreibt
- **THEN** erhält Uwe den neuen Schlüssel nicht

#### Scenario: Beitritt
- **WHEN** Udo in die Gruppe kommt
- **THEN** sieht Udo nur Nachrichten ab dem Beitritt

#### Scenario: Mitglied ohne Schlüssel
- **WHEN** Uta erst nach einer Nachricht ihren Schlüssel einrichtet
- **THEN** reicht das Gerät eines anderen Mitglieds den Chat-Schlüssel nach

### Requirement: Wiederherstellung nur mit Code

Das System SHALL den Konto-Schlüssel mit einem zufälligen Code verschlüsselt sichern. Der Code MUST den Browser nie verlassen.

#### Scenario: Neues Gerät
- **WHEN** Uta auf einem neuen Gerät ihren Code eingibt
- **THEN** ist ihr verschlüsselter Verlauf lesbar

#### Scenario: Falscher Code
- **WHEN** der Code nicht stimmt
- **THEN** bleibt der Verlauf verschlossen und das Gerät sendet nichts

### Requirement: Wiederherstellungscode erneuern

Auf einem Gerät mit Schlüssel SHALL die Person einen neuen Code erstellen können, ohne dass sich ihr Konto-Schlüssel ändert. Der Server MUST eine neue Sicherung nur mit gültiger Unterschrift des Konto-Schlüssels annehmen.

#### Scenario: Code verlegt
- **WHEN** Uta auf ihrem Gerät einen neuen Code erstellt und bestätigt
- **THEN** bleibt ihr Verlauf lesbar, und neue Geräte öffnet nur noch der neue Code

#### Scenario: Gestohlene Sitzung
- **WHEN** jemand ohne den Konto-Schlüssel eine neue Sicherung hochlädt
- **THEN** antwortet der Server mit 403 und behält die alte

### Requirement: Schlüsselwechsel ist sichtbar

Hat eine Person mit geprüfter Sicherheitsnummer einen neuen Schlüssel, MUST das Gerät das Senden bis zur Bestätigung sperren. Bei anderen Personen SHALL es einen Hinweis zeigen.

#### Scenario: Geprüfte Person
- **WHEN** Uwe nach Verlust des Codes einen neuen Schlüssel anlegt
- **THEN** kann ein Gerät, das Uwe geprüft hatte, erst nach Bestätigung wieder senden

### Requirement: Personen lassen sich per QR-Code prüfen

Das Gerät SHALL je Mitglied einen QR-Code mit der Sicherheitsnummer zeigen und den Code des Gegenübers mit der Kamera lesen können. Nur bei Übereinstimmung MUST es die Person als geprüft markieren; eine Abweichung MUST eine Warnung zeigen und darf den gemerkten Schlüssel nicht ändern. Der Vergleich der Ziffern SHALL ohne Kamera möglich bleiben. Die Prüfung ist freiwillig. Der Chat-Kopf SHALL zeigen, ob die Mitglieder mit ihrem aktuellen Schlüssel geprüft sind.

#### Scenario: Code stimmt
- **WHEN** Max den Code auf Erikas Gerät im gemeinsamen Chat scannt und die Schlüssel stimmen
- **THEN** gilt Erika auf dem Gerät von Max als geprüft, und der Chat-Kopf zeigt „Geprüft"

#### Scenario: Untergeschobener Schlüssel
- **WHEN** der Server Max einen falschen Schlüssel für Erika geliefert hat und Max ihren Code scannt
- **THEN** warnt das Gerät und markiert Erika nicht als geprüft

#### Scenario: Code eines anderen Chats
- **WHEN** Max einen Code scannt, der zu einem anderen Personenpaar gehört
- **THEN** erklärt das Gerät das und ändert nichts

### Requirement: Das Gerät vertraut dem Server nicht

Das Gerät MUST nur mit Chat-Schlüsseln verschlüsseln, die ein ihm bekannter Schlüssel eines Mitglieds unterschrieben hat, und Chat-Schlüssel nur an Mitglieder weitergeben. Nachrichten mit unbekanntem Schlüssel und Klartext nach Beginn der Verschlüsselung SHALL es kennzeichnen.

#### Scenario: Untergeschobener Chat-Schlüssel
- **WHEN** der Server einen selbst erzeugten Chat-Schlüssel unter dem Namen eines Mitglieds liefert
- **THEN** verteilt das Gerät vor dem Senden einen neuen

#### Scenario: Dritte Person im Einzelchat
- **WHEN** der Server in einem Einzelchat eine weitere Person meldet
- **THEN** sendet das Gerät nicht

### Requirement: Meldung an die Zuständigen

Mitglieder SHALL fremde Nachrichten Ende-zu-Ende-verschlüsselt an Personen mit dem Block `kinderschutz` melden können. Die gemeldete Person MUST davon nichts erfahren, auch wenn sie selbst zuständig ist.

#### Scenario: Meldung lesen
- **WHEN** eine zuständige Person die Meldung öffnet
- **THEN** sieht sie den Text und ob seine Unterschrift gültig ist

#### Scenario: Aufbewahrung
- **WHEN** eine Meldung seit 12 Monaten abgeschlossen ist
- **THEN** wird sie gelöscht
