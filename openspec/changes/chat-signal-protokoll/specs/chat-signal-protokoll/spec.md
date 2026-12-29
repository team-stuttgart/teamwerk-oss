# Spec Delta

## Purpose

Private Unterhaltungen sind nur auf den Geräten der Beteiligten lesbar, ohne dass jemand etwas dafür tun muss.

## ADDED Requirements

### Requirement: Verschlüsselung ohne Zutun

Bei `CHAT_E2EE=on` SHALL sich jedes Gerät beim Öffnen der App selbst anmelden. Das System MUST NOT eine Einrichtung, einen Code oder eine Bestätigung verlangen, bevor eine Person lesen und schreiben kann.

#### Scenario: Erste Nachricht
- **WHEN** Max sich anmeldet und Erika schreibt
- **THEN** ist die Nachricht verschlüsselt und kein Dialog ist erschienen

#### Scenario: Empfänger war noch nie da
- **WHEN** Uta die App erst nach einer Nachricht zum ersten Mal öffnet
- **THEN** bekommt sie die Nachricht nachgeliefert, sobald das sendende Gerät online ist

### Requirement: Der Server liest nicht mit

Das Gerät SHALL Text, Zitate, Bilder und Umfragetexte mit dem Signal-Protokoll verschlüsseln. Der Server MUST Klartext ablehnen. Kann das Gerät nicht verschlüsseln, MUST es das Senden verweigern.

#### Scenario: Klartext an den Server
- **WHEN** ein veralteter Client im Klartext sendet
- **THEN** antwortet der Server mit 400 `encryption_required` und speichert nichts

#### Scenario: Verschlüsselung plötzlich aus
- **WHEN** der Server die Verschlüsselung abgeschaltet meldet
- **THEN** sendet das Gerät erst nach ausdrücklicher Zustimmung im Klartext

### Requirement: Nur aktuelle Geräte lesen mit

Eine Nachricht MUST genau an die aktuellen Geräte der aktuellen Mitglieder gehen. Fällt ein Gerät weg, MUST die Gruppe einen neuen Schlüssel verwenden.

#### Scenario: Veraltete Geräteliste
- **WHEN** ein Gerät hinzugekommen ist, das der Absender nicht kennt
- **THEN** antwortet der Server mit 409 `devices_stale`, und das Gerät sendet mit der neuen Liste erneut

#### Scenario: Austritt
- **WHEN** Uwe aus der Gruppe entfernt wird und danach jemand schreibt
- **THEN** kann Uwe die Nachricht nicht lesen

#### Scenario: Beitritt
- **WHEN** Udo in die Gruppe kommt
- **THEN** sieht Udo nur Nachrichten ab dem Beitritt

### Requirement: Eigene Geräte

Ein neues Gerät SHALL alles ab seiner Anmeldung zeigen und für Früheres einen einzigen Hinweis. Die Person SHALL den Verlauf per QR-Code zwischen eigenen Geräten übertragen und Geräte abmelden können. Ein abgemeldetes Gerät MUST seinen Verlauf löschen und sich nicht selbst wieder anmelden.

#### Scenario: Neues Handy
- **WHEN** Uta den Code ihres bisherigen Geräts scannt
- **THEN** haben beide Geräte denselben Verlauf, und der Server kennt ihn nicht

#### Scenario: Fremdes Gerät
- **WHEN** Uta auf „Warst du das?" mit „Nein, abmelden" antwortet
- **THEN** empfängt das Gerät nichts mehr

### Requirement: Prüfung ist freiwillig

Mitglieder SHALL einander per QR-Code oder Ziffern prüfen können. Das System MUST NOT dazu auffordern. Ein neues Gerät eines Gegenübers SHALL einen Hinweis zeigen und MUST NOT das Senden sperren.

#### Scenario: Gegenüber hat ein neues Handy
- **WHEN** Uwe ein neues Gerät nutzt
- **THEN** sieht Max einen Hinweis, und die Nachricht geht raus

#### Scenario: Code stimmt nicht
- **WHEN** Max einen Code scannt, der nicht zu Erikas Geräten passt
- **THEN** warnt das Gerät und markiert Erika nicht als geprüft

### Requirement: Das Gerät vertraut dem Server nicht

Das Gerät MUST gefälschte, verschobene, wiederholte oder umadressierte Nachrichten erkennen und einen ausgetauschten Schlüssel eines bekannten Geräts ablehnen.

#### Scenario: Ausgetauschter Schlüssel
- **WHEN** der Server für ein bekanntes Gerät einen anderen Schlüssel liefert
- **THEN** sendet das Gerät nicht

#### Scenario: Dritte Person im Einzelchat
- **WHEN** der Server in einem Einzelchat eine weitere Person meldet
- **THEN** sendet das Gerät nicht

### Requirement: Meldung an die Zuständigen

Mitglieder SHALL fremde Nachrichten Ende-zu-Ende-verschlüsselt an Personen mit dem Block `kinderschutz` melden können. Die gemeldete Person MUST davon nichts erfahren, auch wenn sie selbst zuständig ist.

#### Scenario: Meldung lesen
- **WHEN** eine zuständige Person die Meldung öffnet
- **THEN** sieht sie den Text und ob seine Echtheit belegt ist

#### Scenario: Aufbewahrung
- **WHEN** eine Meldung seit 12 Monaten abgeschlossen ist
- **THEN** wird sie gelöscht
