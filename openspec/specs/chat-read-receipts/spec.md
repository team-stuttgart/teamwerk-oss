# chat-read-receipts Specification

## Purpose

Absender von Chat-Nachrichten sehen einen WhatsApp-artigen Lese-Zustand pro
eigener Nachricht (gesendet/gelesen; in Gruppen ein `N/M gelesen`-Aggregat mit
on-demand-Detail). Diese Capability deckt die **Absender-Sicht** ab (die
Empfänger-/Unread-Sicht liegt in `chat-konversationen` bzw.
`chat-unread-app-badge`). Die Lesebestätigung für Mitteilungen (Broadcasts) ist
eine eigene Capability, `mitteilung-lesebestaetigung` — mit eingefrorenem
Nenner statt live gezählter Mitglieder und ohne Häkchen-Zustand.

## Requirements

### Requirement: Absender sieht Lese-Zustand seiner eigenen Nachrichten

Das System SHALL Absendern eines Chat-Beitrags pro Nachricht anzeigen, ob
mindestens ein Empfänger die Nachricht gelesen hat (Direct-Konversation:
zwei-Zustands-Anzeige gesendet/gelesen; Gruppen: Aggregat `N/M gelesen`
plus on-demand-Detail). Fremde Nachrichten tragen KEIN Read-Rendering — der
Zustand ist ausschließlich für den eigenen Absender-View sichtbar.

Die Route `GET /api/chat/messages/{id}/reads` liefert die Reader-Liste
`[{userId, name, readAt}]` sortiert nach `readAt` aufsteigend. Nur der
Absender der Nachricht (`m.sender_id = claims.UserID`) darf die Route
aufrufen; andere Nutzer bekommen HTTP 403. Für nicht existierende oder
gelöschte Nachrichten liefert die Route 404.

Der `MarkRead`-Handler (`POST /api/chat/conversations/{id}/read`) MUST nach
dem Vorrücken des Lesestands pro Absender der neu gelesenen Nachrichten ein
SSE-Event `chat:read-receipt` an `sender.user_id` senden. Bulk-Reads werden
dabei pro Absender zu einem Event mit der höchsten neu gelesenen `message_id`
als `upToMessageId` zusammengefasst, damit ein Bulk-Read mit N Nachrichten
NICHT N Events auslöst.

Die Ausgabe von `GET /api/chat/conversations/{id}/messages` MUST pro
Nachricht `readCount` (Anzahl Reader außer Sender) und `readTotal` (Anzahl
aktive Konversations-Mitglieder außer Sender) enthalten. Für
Direct-Konversationen kollabiert das auf `read: bool` (`readCount >= 1`).

#### Scenario: 1:1 — Empfänger liest, Absender sieht Zustandswechsel live

- **WHEN** Bob eine Nachricht an Anna sendet und Anna die Konversation öffnet
- **THEN** empfängt Bobs Client per SSE `chat:read-receipt` mit
  `readerUserId=Anna` und `upToMessageId=<Bobs Nachricht>`
- **THEN** wechselt die Nachricht in Bobs UI von gesendet auf gelesen

#### Scenario: Gruppe — Aggregat-Anzeige und Detail-Ansicht

- **WHEN** Bob in eine 8-Personen-Gruppe schreibt und drei Personen die
  Konversation öffnen
- **THEN** zeigt Bobs Nachricht `3/7 gelesen`
- **WHEN** Bob auf die eigene Nachrichten-Bubble tippt
- **THEN** lädt der Client `GET /api/chat/messages/{id}/reads` und rendert
  eine Liste mit den drei Readern samt `readAt`

#### Scenario: Detail-Route — Absender-only

- **WHEN** ein anderer Konversations-Teilnehmer als der Sender
  `GET /api/chat/messages/{id}/reads` aufruft
- **THEN** antwortet der Server mit HTTP 403 und leerem Body

#### Scenario: Detail-Route — gelöschte Nachricht

- **WHEN** eine Nachricht per Message-Delete entfernt wurde und der frühere
  Sender `GET /api/chat/messages/{id}/reads` aufruft
- **THEN** antwortet der Server mit HTTP 404

#### Scenario: Bulk-Read löst genau ein SSE-Event pro Absender aus

- **WHEN** Anna eine Konversation mit 30 ungelesenen Nachrichten von Bob
  öffnet (POST `/chat/conversations/{id}/read`)
- **THEN** empfängt Bob genau ein SSE-Event `chat:read-receipt` mit
  `upToMessageId=<höchste neu gelesene message_id>`, nicht 30 einzelne

#### Scenario: Fremde Nachrichten tragen kein Read-Rendering

- **WHEN** Anna in der Konversationsansicht auf Bobs Nachricht tippt
- **THEN** öffnet sich KEIN Read-Detail-Modal, und Bobs Nachricht zeigt
  keine Tick-Icons für Anna

#### Scenario: Broadcast-Nachrichten sind ausgeschlossen

- **WHEN** der Vorstand einen Broadcast an alle Eltern schickt
- **THEN** trägt die Broadcast-Nachricht KEINEN Read-Tick und der Sender
  bekommt KEINEN `chat:read-receipt`-Event bei Empfänger-Reads

### Requirement: Lesestand als Wasserstand mit Lese-Marken

Der Lesestand eines Mitglieds in einer Konversation SHALL als Wasserstand
`conversation_members.last_read_message_id` gespeichert werden: alle fremden
Nachrichten mit `id ≤` Wasserstand gelten als gelesen. `MarkRead` SHALL ihn
auf die höchste Nachrichten-ID vorrücken (nie zurück) und nur dann eine
Lese-Marke (`message_read_marks`) schreiben. Eine Zeile je Nachricht und
Leser SHALL NICHT entstehen.

#### Scenario: Öffnen ohne Neues schreibt nichts

- **WHEN** Anna eine Konversation öffnet, in der es seit ihrem letzten Öffnen
  keine neue Nachricht gibt
- **THEN** bleiben Wasserstand und Lese-Marken unverändert

#### Scenario: Öffnen mit 30 neuen Nachrichten

- **WHEN** Anna eine Konversation mit 30 neuen Nachrichten öffnet
- **THEN** steht ihr Wasserstand auf der höchsten Nachrichten-ID
- **AND** es entsteht genau eine Lese-Marke

### Requirement: Lesezeit aus Lese-Marken, auf zwei Minuten genau

Die Lesezeit (`readAt`) einer Nachricht für einen Leser SHALL die `read_at`
der frühesten Lese-Marke des Lesers sein, die die Nachricht abdeckt, frühestens
aber die Sendezeit. Ist die jüngste Marke des Lesers höchstens zwei Minuten
alt, SHALL `MarkRead` sie verlängern statt eine neue anzulegen. Die angezeigte
Lesezeit liegt damit höchstens zwei Minuten vor der tatsächlichen, nie vor dem
Senden.

#### Scenario: Zwei Öffnungen

- **WHEN** Anna um 10:00 bis Nachricht 5 liest und um 12:00 bis Nachricht 9
- **THEN** zeigt die Leserliste von Nachricht 4 für Anna 10:00 und die von
  Nachricht 7 für Anna 12:00

#### Scenario: Live mitlesen

- **WHEN** Anna den Chat offen hat und eine Minute nach ihrer letzten Marke
  eine neue Nachricht eintrifft und gelesen wird
- **THEN** entsteht keine neue Marke, die bestehende deckt die Nachricht ab
- **AND** die Leserliste zeigt als Lesezeit die Sendezeit der Nachricht

### Requirement: Bestand wird verlustfrei übernommen

Die Migration SHALL den bestehenden Lesestand übernehmen: Wasserstand = höchste
bisher gelesene Nachricht je Mitglied und Konversation, Lese-Marken = je
Zwei-Minuten-Fenster der bisherigen Lesezeiten die höchste Nachricht.
Ungelesen-Zähler und `readCount` SHALL vor und nach der Migration
übereinstimmen, Lesezeiten bis auf zwei Minuten. Die Down-Migration SHALL
`message_reads` aus den Marken wiederherstellen.

#### Scenario: Zähler unverändert

- **WHEN** die Migration auf einer Datenbank mit Lesebestätigungen läuft
- **THEN** liefern Konversationsliste und Nachrichtenseite dieselben
  `unreadCount`- und `readCount`-Werte wie vorher
