## Why

Chat-Nachrichten, Umfragen und Chat-Bilder liegen heute im Klartext in der SQLite-Datei und in jedem Backup. Wer Server, Backup oder Admin-Zugang hat, kann sie lesen. Für Bank-/SEPA-Daten gibt es mit Modell B bereits eine clientseitige Verschlüsselung (`domains/finanzen.md`); für den Chat nicht.

Vor einer Umsetzung muss geklärt sein, **wogegen** geschützt werden soll. Davon hängt ab, ob Ende-zu-Ende-Verschlüsselung (E2EE) überhaupt das passende Mittel ist (siehe `design.md`, Entscheidung D1).

**Dieser Proposal wird vorerst NICHT umgesetzt** (Analyse vom 24.10.2026, nur abgelegt).

## What Changes

Abhängig von der Entscheidung D1/D2 im Design. Die tragfähigste Variante (V2) umfasst:

- **Geräte-Schlüssel je Nutzer:** ECDH-Schlüsselpaar im Browser, privater Schlüssel nicht exportierbar in IndexedDB, öffentlicher Schlüssel auf dem Server.
- **Konversations-Schlüssel:** AES-GCM-Schlüssel je Konversation, für jedes Mitglied mit dessen öffentlichem Schlüssel verpackt (Envelope-Muster aus Modell B); Rotation bei Austritt.
- **Verschlüsselt:** `messages.body`, Umfrage-Frage und -Optionen, Chat-Bilder. Metadaten (wer, wann, in welcher Konversation, Reaktionen, Lesestand) bleiben serverseitig lesbar.
- **Schlüssel-Wiederherstellung:** Passkey mit PRF als Standard, Recovery-Code als Rückfall, Geräte-Kopplung per QR, Verlust hinnehmen als letzte Stufe (Design D3).
- **Schlüssel-Prüfung:** Sicherheitsnummer/QR-Abgleich und Warnung bei Schlüsselwechsel des Gegenübers.
- **BREAKING (Verhalten):** Serverseitige Volltextsuche, Text in Chat-Pushes und Admin-Einsicht in Inhalte entfallen für verschlüsselte Konversationen.

## Capabilities

### New Capabilities
- `chat-e2ee`: Schlüsselverwaltung, Verschlüsselung von Nachrichten/Umfragen/Bildern, Wiederherstellung, Schlüssel-Prüfung.

### Modified Capabilities (je nach Variante)
- `chat-message-search`: Suche nur noch im Client über lokal entschlüsselte Nachrichten.
- `chat-push-notifications`: Push ohne Nachrichtentext („Neue Nachricht von X“) oder Entschlüsselung im Service Worker.
- `chat-konversationen`: Preview/Kürzung im Client; neue Mitglieder sehen Verlauf vor Beitritt nur, wenn ein Bestandsmitglied die Schlüssel neu verpackt.
- `chat-umfragen`: Frage und Optionen verschlüsselt, Auszählung über Options-IDs bleibt serverseitig.
- `chat-gruppe-aktualisieren`, `chat-team-groups`: serverseitig gepflegte Mitgliedschaft kollidiert mit E2EE (nur V3).
- `chat-broadcasts`: bleiben unverschlüsselt (V2) oder werden je Empfänger verpackt (V3).

## Impact

- **Backend (`internal/chat`):** `search.go` (`m.body LIKE ?`), `previewBody` in `handler.go`, `pushWithBadges` (Text im Push), `group_sync.go`/`team_groups.go` (automatische Aufnahme), `polls.go`; neue Tabellen für öffentliche Schlüssel und Schlüssel-Envelopes je Konversation und Mitglied (Migration).
- **Backend (`internal/media`):** Bildmaße kommen vom Client, `media.Backfill` kann verschlüsselte Bilder nicht vermessen.
- **Frontend:** `lib/crypto.ts`, neuer Schlüsselspeicher analog `lib/vaultKeyStore.ts`, `ChatPage.tsx`, `AuthImage`, `ChatImageGrid`, `web/src/sw.ts` (Push), neue Einrichtungs- und Wiederherstellungs-Oberfläche.
- **Bestand:** bleibt Klartext oder wird gelöscht; eine serverseitige Umschlüsselung ist ausgeschlossen.
- **Betrieb/Organisation:** Admins und Vorstand verlieren die Einsicht in Inhalte; Moderation nur noch über Melden durch Teilnehmende (Kinderschutz, Design D4).
- **RAM:** unkritisch, die Kryptografie läuft im Browser.
- **Aufwand (Schätzung):** mehrere Wochen, überwiegend Folgearbeiten (Suche, Push, Gruppen-Sync, Mehrgeräte, Wiederherstellung), nicht die Kryptografie selbst.

## Test-Anforderungen

Werden festgelegt, sobald D1/D2 entschieden sind und der Proposal nach `openspec/changes/` umzieht. Mindestens zu garantierende Invarianten:

| Invariante | Prüfung |
|---|---|
| Der Server speichert für verschlüsselte Konversationen keinen Klartext-`body` | Go-Test: Schreib-Route lehnt Klartext mit 400 ab (analog Bankdaten) |
| Ausgetretene Mitglieder können nach Rotation neue Nachrichten nicht entschlüsseln | Vitest: Envelope-Satz nach Austritt ohne ausgetretenes Mitglied |
| Login-Passwort-Reset lässt den Chat-Schlüssel unberührt | Vitest/E2E: Reset, danach Verlauf weiterhin lesbar |
| Push enthält keinen Nachrichtentext für verschlüsselte Konversationen | Go-Test auf die Push-Payload |
