# Proposal: chat-lesestand

## Why

Der Lesestatus im Chat ist eine Zeile pro Nachricht **und** Leser (`message_reads`). Das Performance-Review (10/2026) hat ihn als größten Wachstumstreiber der Anwendung ausgemacht:

- **Speicher:** Bei 200 000 Nachrichten in Gruppen mit ~40 Mitgliedern entstehen 8 Mio. Zeilen, gemessen **584 MB** (Tabelle + drei Indizes) bei 19 MB Nachrichten. Die Datei wächst quadratisch mit Gruppengröße × Verlauf; Backups, `secure_delete` und WAL tragen das mit.
- **Laufzeit:** Jeder Ungelesen-Zähler (Konversationsliste, Badge im Push) prüft je Nachricht per `NOT EXISTS` gegen `message_reads`. Beim Senden wird das vor der Antwort für jeden Push-Empfänger gerechnet — gemessen **2,5 s pro gesendeter Nachricht** in einer 40er-Gruppe mit 20 000 Nachrichten. Jedes Öffnen einer Konversation schreibt per `INSERT OR IGNORE … SELECT` über **alle** ihre Nachrichten.
- **Bilder im Chat** werden alle sofort geladen und dekodiert, auch weit außerhalb des Sichtbereichs — bei langen Verläufen mit Fotos ein Speicherrisiko für die iOS-PWA.

## What Changes

- **Lesestand als Wasserstand:** `conversation_members.last_read_message_id` — ein Mitglied hat alle Nachrichten bis zu dieser ID gelesen. Ungelesen = Nachrichten mit größerer ID, die nicht von ihm sind (Bereichsabfrage über einen neuen Index `messages(conversation_id, id)`).
- **Lese-Marken für die Uhrzeit:** `message_read_marks(conversation_id, user_id, up_to_message_id, read_at)` — eine Zeile je Öffnen, das den Wasserstand vorrückt; eine höchstens zwei Minuten alte Marke wird verlängert (wer live mitliest, ruft `MarkRead` je eintreffender Nachricht). Lesezeit = früheste abdeckende Marke, frühestens die Sendezeit — **auf zwei Minuten genau**, nie vor dem Senden. Häkchen, Aggregat `N/M gelesen` und das coalesced SSE-Event `chat:read-receipt` bleiben exakt. Kompakte Tabelle (`WITHOUT ROWID`, Unix-Sekunden), weil im ungünstigsten Fall (jede Nachricht einzeln mit Abstand gelesen) so viele Marken entstehen wie bisher Zeilen.
- **Migration** überträgt den Bestand (Wasserstand = höchste gelesene ID verlustfrei, Marken = je Zwei-Minuten-Fenster der bisherigen Lesezeiten) und entfernt `message_reads`; die Down-Migration baut sie aus den Marken wieder auf.
- **Senden:** Der Badge pro Push-Empfänger wird im Hintergrund-Job gerechnet, nicht vor der Antwort; Lese-Zeilen einer Mitteilung entstehen in einer Transaktion statt einzeln.
- **Bilder im Chat** (`AuthImage`) laden erst in der Nähe des Sichtbereichs und geben weit entfernte wieder frei — nur, wenn die Kästchengröße nicht vom Bild abhängt (Server-Maße oder feste Kachel), damit nichts springt.

Nicht in diesem Change: alte Nachrichten aus dem DOM entfernen (Windowing im Chat). Die Scroll-Logik des Chats ist empfindlich (Öffnen beim ersten Ungelesenen, Anker beim Nachladen, iOS-Overlay); das Entladen der Bilder nimmt den größten Speicheranteil, ohne sie anzufassen.

## Capabilities

### New Capabilities

<!-- keine -->

### Modified Capabilities

- `chat-read-receipts`: Lesestand als Wasserstand mit Lese-Marken statt Zeile je Nachricht und Leser; Pflichtzeitstempel-Requirement der Tabelle `message_reads` entfällt.
- `chat-konversationen`: Löschen für alle kaskadiert auf `message_read_marks` statt `message_reads`.
- `permissions`: Szenario „Nicht-Mitglied kann keine Lesebestätigung setzen“ prüft den Wasserstand statt `message_reads`.

## Impact

- **Backend:** Migration 089, `internal/chat` (Liste, Einzelkonversation, Nachrichtenseite, `MarkRead`, Leserliste, `ComputeUnreadForUser`, Senden), `internal/auth` (Konto löschen), E2E-Seed.
- **Frontend:** `components/AuthImage.tsx`.
- **API:** unverändert (Felder und Events bleiben gleich).
- **Daten:** `message_reads` entfällt; Lesestand verlustfrei, Lesezeiten auf zwei Minuten genau. Ein Rückweg existiert (Down-Migration).
- **Gemessen** (Review-Datenbank, 200 000 Nachrichten, 8 Mio. Lese-Zeilen, ungünstigster Fall — jede Nachricht einzeln gelesen): Lesestatus 584 MB → 137 MB, Datei 685 → 209 MB; Badge je Empfänger 0,91 s → 0,01 s; Öffnen einer Konversation 0,27 s → 0,01 s; `readCount` identisch.
