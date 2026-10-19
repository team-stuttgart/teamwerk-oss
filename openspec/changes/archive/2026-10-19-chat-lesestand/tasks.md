# Tasks

## 1. Datenmodell

- [x] 1.1 Migration 089: `conversation_members.last_read_message_id`, `message_read_marks`, Index `messages(conversation_id, id)`; Bestand übertragen; `message_reads` entfernen. Down baut `message_reads` aus den Marken auf. Test `TestMigration089_Wasserstand` (vorher = nachher, Down).

## 2. Backend

- [x] 2.1 `internal/chat`: `unreadCount` (Liste, Einzelkonversation), `ComputeUnreadForUser`, `readCount`, `newlyReadPerSender`, `MarkRead` (bedingtes Vorrücken + eine Marke), Leserliste aus Marken (2-Minuten-Fenster). Tests: Wasserstand rückt vor, Öffnen ohne Neues schreibt nichts, Lesezeit aus erster Marke, Objekt-Gate.
- [x] 2.2 Senden: Badge im Hintergrund-Job; `broadcast_reads` einer Mitteilung in einer Transaktion.
- [x] 2.3 `internal/auth` DeleteUser: Marken statt `message_reads`. E2E-Seed: Wasserstand + Marken statt Lese-Zeilen.

## 3. Frontend

- [x] 3.1 `AuthImage`: Laden in Sichtnähe, Freigeben fern ab — nur bei bekannter Box-Geometrie. Vitest.

## 4. Doku und Verifikation

- [x] 4.1 `docs/agent/domains/chat.md` (Read-Receipts), `04-api-db.md` falls nötig.
- [x] 4.2 Gates, Messung vorher/nachher auf der großen Testdatenbank, E2E-Chat-Specs.
