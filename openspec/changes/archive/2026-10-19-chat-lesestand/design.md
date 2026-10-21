# Design: chat-lesestand

## 1. Ausgangslage

- `message_reads(message_id, user_id, read_at)`, PK `(message_id, user_id)`, dazu `idx_message_reads_message_id` (redundant zum PK-Präfix) und `idx_message_reads_user`.
- **Einziger Schreibpfad** ist `MarkRead`: `INSERT OR IGNORE … SELECT m.id … WHERE conversation_id = ? AND sender_id != ?` — markiert **immer alle** fremden Nachrichten der Konversation. Außerdem schreiben die E2E-Seeds.
- Leser: `ListConversations`/`GetConversation` (`unreadCount`), `ComputeUnreadForUser` (Badge im Push), `ListMessages` (`readCount`), `newlyReadPerSender` (SSE-Fan-out), `MessageReads` (Leserliste mit `readAt`), `DeleteUser`.
- Gemessen (Review 10/2026, 200k Nachrichten, 8 Mio. Lese-Zeilen): 584 MB Lesestatus, 60 ms Badge je Empfänger, 2,5 s je gesendeter Nachricht (40er-Gruppe), Mark-Read 20 ms bei 5k Nachrichten.

## 2. Entscheidung: Wasserstand + Lese-Marken

**Gleichwertigkeit:** Weil `MarkRead` stets alle fremden Nachrichten markiert und IDs monoton steigen, ist die gelesene Menge eines Mitglieds immer ein lückenloser Anfang „alle fremden Nachrichten mit `id ≤ X`“. Ein Wasserstand `X` je Mitglied und Konversation beschreibt sie verlustfrei.

| Neu | Zweck |
|---|---|
| `conversation_members.last_read_message_id INTEGER NOT NULL DEFAULT 0` | Wasserstand: alles bis zu dieser ID gelesen |
| `message_read_marks(conversation_id → conversations ON DELETE CASCADE, user_id, up_to_message_id, read_at INTEGER)`, PK `(conversation_id, user_id, up_to_message_id)`, `WITHOUT ROWID` | eine Zeile je Öffnen, das den Wasserstand vorrückt — nur für die Lesezeit in der Leserliste |
| Index `messages(conversation_id, id)` | Ungelesen als Bereichsabfrage |

**Abfragen:**

| Stelle | Vorher | Nachher |
|---|---|---|
| `unreadCount` / `ComputeUnreadForUser` | `NOT EXISTS message_reads` je Nachricht | `COUNT(*) … m.conversation_id = c AND m.id > cm.last_read_message_id AND m.sender_id != me` |
| `readCount` je Nachricht | `COUNT message_reads` | `COUNT conversation_members WHERE last_read_message_id >= m.id AND user_id != sender` |
| `newlyReadPerSender` | `NOT EXISTS` | `m.id > Wasserstand`, gruppiert nach Absender |
| `MarkRead` | INSERT über alle Nachrichten | `MAX(id)` der Konversation; Compare-and-Set `UPDATE … WHERE last_read_message_id = <gelesen>`; nur wenn das greift und Fremdes neu ist: Marke verlängern (≤ 2 min alt) oder neu |
| Leserliste (`readAt`) | `read_at` der Zeile | `MAX(MIN(read_at) der Marken mit up_to >= Nachricht, sent_at)` |

`readCount` zählt wie bisher auch Mitglieder, die gelesen und die Konversation danach verlassen haben (ihre `conversation_members`-Zeile bleibt mit `left_at`). Nebenläufige `MarkRead` sind unkritisch: das Compare-and-Set rückt nur vor; wer verliert, vergleicht mit dem neuen Stand erneut.

**Lesezeit auf zwei Minuten genau (Messbefund).** Wer den Chat offen hat, ruft `MarkRead` bei jeder eintreffenden Nachricht. Eine exakte Lesezeit je Nachricht hieße dann wieder eine Zeile je Nachricht und Leser — die erste Migration auf der Review-Datenbank erzeugte 7,99 Mio. Marken aus 7,99 Mio. Zeilen. Deshalb: eine höchstens zwei Minuten alte Marke wird verlängert. Die dadurch abgedeckten Nachrichten kamen nach dem Markenbeginn an; als Lesezeit gilt `MAX(Markenbeginn, Sendezeit)`. Fehler: höchstens zwei Minuten zu früh, nie vor dem Senden. Die Anzeige (HH:MM) trägt das.

**Kompakt auch im ungünstigsten Fall.** Liest jemand jede Nachricht einzeln mit mehr als zwei Minuten Abstand (die synthetischen Review-Daten tun genau das), bleibt es bei einer Marke je Nachricht. Die Tabelle ist deshalb `WITHOUT ROWID` mit dem Zugriffspfad als Primärschlüssel (keine zweite Indexkopie) und `read_at` in Unix-Sekunden; `user_id` hat weder Index noch Fremdschlüssel (die FK-Prüfung beim Löschen eines Nutzers bräuchte einen Index), `DeleteUser` löscht über den Primärschlüssel.

**Wachstum:** statt Nachrichten × Leser höchstens Öffnungen-mit-Neuem × Leser, bei Live-Lesen eine Marke je zwei Minuten.

**ID-Wiederverwendung.** `messages.id` ist kein `AUTOINCREMENT`. Löscht `DeleteUser` die höchste Nachricht der Tabelle, bekäme die nächste dieselbe ID und läge unter fremden Wasserständen. `DeleteUser` zieht deshalb Wasserstände und Marken der betroffenen Konversationen auf die höchste verbliebene Nachricht zurück (gleiche gelesene Menge). `AUTOINCREMENT` hieße, `messages` mit allen eingehenden Fremdschlüsseln (Reaktionen, Umfragen, Alben, Antworten) neu aufzubauen — für den einzigen harten Löschpfad zu viel Risiko. Stattdessen hält ein Architektur-Test (`message_delete_test.go`) jedes `DELETE FROM messages` sichtbar.

## 3. Migration 089

1. Spalte + Tabelle + Indizes anlegen.
2. Wasserstand: `UPDATE conversation_members SET last_read_message_id = (SELECT MAX(mr.message_id) FROM message_reads mr JOIN messages m ON m.id = mr.message_id WHERE m.conversation_id = conversation_members.conversation_id AND mr.user_id = conversation_members.user_id)` (0, wenn nichts gelesen).
3. Marken: je `(conversation_id, user_id, 2-Minuten-Fenster von read_at)` die höchste `message_id` mit der frühesten Lesezeit — dieselbe Zusammenfassung wie im Betrieb.
4. `DROP TABLE message_reads` (samt Indizes).

**Down:** `message_reads` neu anlegen und je Mitglied alle fremden Nachrichten unter dem Wasserstand eintragen, Lesezeit wie in der Leserliste; Marken/Spalte/Index entfernen.

**Gemessen** (Kopie der Review-Datenbank, 685 MB, 200 000 Nachrichten, 8 Mio. Lese-Zeilen): Migration 68 s; Lesestatus 584 → 137 MB, Datei nach `VACUUM` 209 MB; Badge 0,91 → 0,01 s; Öffnen 0,27 → 0,01 s; `readCount` über 100 Nachrichten identisch.

Seeds, die bisher partiell `message_reads` schrieben (E2E: „28 Nachrichten, 3 ungelesen“), setzen den Wasserstand auf die zuletzt gelesene Nachricht und eine Marke.

## 4. Senden

- **Badge im Hintergrund:** `broadcastNewMessage`/`SendBroadcast` rechnen `ComputeUnreadForUser` im `background.Go`-Job des Pushes statt vor der Antwort. Mit dem Wasserstand ist die Berechnung ohnehin eine Bereichsabfrage je Konversation.
- **Mitteilungen:** die `broadcast_reads`-Zeilen aller Empfänger in einer Transaktion (vorher N Autocommits = N fsyncs).

## 5. Bilder im Chat (`AuthImage`)

- **Laden in Sichtnähe:** `IntersectionObserver` mit großzügigem Rand (≈ 1,5 Bildschirmhöhen); erst dann `GET /api/media/{id}` und Dekodieren.
- **Freigeben fern ab:** verlässt das Bild einen deutlich größeren Rand (≈ 4 Bildschirmhöhen), wird die Object-URL freigegeben und `src` geleert; beim Zurückkommen lädt es neu (dank ETag/304 aus Welle 1 ohne erneuten Download).
- **Nur ohne Layoutsprung:** beides nur, wenn die Box nicht vom Bild abhängt — Server-Maße (`naturalWidth/Height`) oder `fill` (Album-Kachel). Bilder ohne bekannte Maße laden wie bisher sofort und bleiben geladen (sonst spränge die Box beim Messen).
- Ohne `IntersectionObserver` (jsdom, alte Browser): sofort laden wie bisher.

## 6. Bewusst nicht

- **Nachrichten aus dem DOM entfernen:** die Chat-Scroll-Logik (Öffnen beim ersten Ungelesenen, Anker beim Nachladen älterer Seiten, iOS-Long-Press-Overlay) ist empfindlich und durch E2E-Tests abgesichert; das Entladen der Bilder trägt den größten Speicheranteil ohne Eingriff dort. Eigener Change, falls nötig.
- **Leichter Badge-Endpunkt** statt kompletter Konversationsliste im AppShell: mit dem Wasserstand wird die Liste deutlich günstiger; der Endpunkt würde die Spec `chat-unread-badge-pfad` umbauen. Folge-Change.

## 7. Test-Anforderungen

| Bereich | Test | Erwartung |
|---|---|---|
| Migration 089 | `TestMigration089_Wasserstand` | Bestand: Wasserstand = höchste gelesene ID, Marken je Lese-Stapel, `unreadCount`/`readCount`/`readAt` vorher = nachher; Down baut `message_reads` wieder auf |
| `POST …/read` | bestehende Tests + `TestMarkRead_RueckWasserstandVor` | Wasserstand = höchste ID, genau eine Marke, zweites Öffnen ohne Neues schreibt keine Marke |
| Nicht-Mitglied | Objekt-Gate-Test | 403, Wasserstand unverändert, keine Marke |
| Ungelesen | `unread_test.go` | Zähler aus Wasserstand, eigene Nachrichten zählen nicht |
| Leserliste | `TestMessageReads_LesezeitAusMarke`, `TestMarkRead_LiveLesenFasstMarkenZusammen` | `readAt` = erste abdeckende Marke, frühestens Sendezeit; Marke im 2-Minuten-Fenster verlängert; Absender-only, 404 gelöscht |
| SSE | bestehender Bulk-Read-Test | ein Event je Absender mit höchster neu gelesener ID |
| Konto löschen | `deleteuser_chat_test.go` | Marken des Nutzers weg; Wasserstand/Marke anderer auf höchste verbliebene Nachricht, neue Nachricht ungelesen |
| Senden | bestehende Push-/Badge-Tests | Badge stimmt, Antwort wartet nicht |
| `AuthImage` | Vitest | lädt erst bei Sichtnähe, gibt fern ab frei, ohne Maße sofort und dauerhaft |
| E2E | `chat-scroll`, `chat-search`, `chat-send` | weiterhin grün (Scroll-Anker mit nachgeladenen Bildern) |
