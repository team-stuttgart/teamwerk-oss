## Context

Der Chat (`internal/chat`, Specs `chat-*`) speichert Nachrichten im Klartext. Der Server liest die Inhalte an mehreren Stellen aktiv: Volltextsuche (`search.go`), Preview-Kürzung (`previewBody`), Push-Text (`pushWithBadges`), Bildvermessung (`media.Backfill`). Mitgliedschaften pflegt er teilweise selbst (Team-Gruppen, `alle_trainer`, Gruppen-Abgleich).

Vorbild für clientseitige Verschlüsselung ist Modell B (`domains/finanzen.md`): Envelope aus zufälligem DEK, verpackt mit einem öffentlichen Schlüssel, privater Schlüssel nur im Browser. Modell B kennt bewusst **kein** Recovery und sichert sich organisatorisch ab (Passphrase bei mindestens zwei Personen). Das trägt für eine Handvoll Funktionsträger, nicht für alle Mitglieder.

## Goals / Non-Goals

**Goals**
- Chat-Inhalte sind für Server, Hoster, Backups und Admins unlesbar.
- Ein vergessenes Login-Passwort kostet keinen Chatverlauf.
- Geräteverlust kostet im Normalfall keinen Chatverlauf.

**Non-Goals**
- Schutz gegen einen aktiv bösartigen Server. Er liefert das JavaScript aus, das verschlüsselt; eine Web-App kann das nicht verhindern (gleiche Grenze wie Modell B).
- Schutz von Metadaten (wer mit wem, wann).
- Forward Secrecy je Nachricht (Double Ratchet, MLS).
- Umschlüsselung des Bestands.

## Decisions

### D1 — Bedrohungsmodell (OFFEN, entscheidet über alles Weitere)

| Schutz gegen | Passendes Mittel | Aufwand |
|---|---|---|
| Geleaktes Backup, Disk-Snapshot, Hoster | Verschlüsselung der Backups bzw. der DB im Ruhezustand (V1) | gering, alle Funktionen bleiben |
| Lesende Admins/Vorstand | E2EE (V2 oder V3) | hoch |
| Bösartiger Server | mit einer Web-App nicht erreichbar | – |

### D2 — Umfang (OFFEN)

| Variante | Inhalt | Bewertung |
|---|---|---|
| **V1** | Keine E2EE; Backups/DB verschlüsselt | Deckt nur Backup-/Hoster-Szenario. |
| **V2** | E2EE nur für **Direktnachrichten** | Empfohlen, falls E2EE. Kein Konflikt mit serverseitig gepflegten Gruppen, keine teuren Mitteilungen, Verlustfall verschmerzbar. |
| **V3** | E2EE für alle Konversationen | Gruppen-Sync, Team-Gruppen und neue Mitglieder brauchen einen online Client eines Bestandsmitglieds, der Schlüssel neu verpackt; bis dahin ist die Gruppe für Neue stumm. Mitteilungen an Hunderte Empfänger je einzeln verpackt. |

### D3 — Wiederherstellung bei Passwort- oder Geräteverlust

**Grundregel:** Der Chat-Schlüssel wird **nie** aus dem Login-Passwort abgeleitet. Sonst zerstört jeder Passwort-Reset den Verlauf. Der Login bleibt beim bisherigen Mail-Reset. Kritisch ist nur der **Geräteverlust**. Was der Server wiederherstellen kann, kann er auch lesen.

| Stufe | Weg | Vorteil | Nachteil |
|---|---|---|---|
| 1 | **Passkey mit PRF**: Schlüssel-Backup auf dem Server, verpackt mit dem PRF-Wert eines synchronisierten Passkeys | Übersteht Geräteverlust ohne Merkaufwand | PRF nicht bei allen Passkey-Anbietern und Browsern (zum Zeitpunkt der Umsetzung neu prüfen) |
| 2 | **Recovery-Code**: einmal angezeigt, entsperrt dasselbe Backup | funktioniert überall | wird oft verlegt |
| 3 | **Geräte-Kopplung** per QR von einem angemeldeten Gerät | kein zusätzliches Geheimnis | hilft nicht, wenn das einzige Gerät weg ist |
| 4 | **Verlust hinnehmen**: neuer Schlüssel, alter Verlauf unlesbar | einfach | andere Clients müssen Konversationsschlüssel umverpacken; Gegenseite sieht „Schlüssel geändert“ |
| – | **Vereins-Treuhand** (Nutzerschlüssel zusätzlich für den Vereinstresor verpackt) | fast kein Verlust | hebt die Vertraulichkeit gegenüber dem Vorstand auf, also genau den Grund für E2EE. Nur als bewusste, offen kommunizierte Entscheidung |

Empfehlung: Stufen 1–4 gestaffelt, keine Treuhand.

### D4 — Moderation und Kinderschutz (OFFEN)

Mit E2EE sehen Admins keine Inhalte mehr, auch nicht per Impersonation. Moderation ginge nur noch über eine Melden-Funktion, bei der Teilnehmende einzelne Nachrichten im Klartext weitergeben. Bei Chats mit Minderjährigen muss der Verein vorab entscheiden, ob das reicht.

### D5 — Kryptografie

| Option | Bewertung |
|---|---|
| **WebCrypto ECDH P-256 + AES-GCM, Schlüssel je Konversation** | Gewählt. Passt zu `lib/crypto.ts`, keine neue Abhängigkeit, überschaubar. Keine Forward Secrecy. |
| MLS (RFC 9420), z. B. OpenMLS als WASM oder `ts-mls` | Sauberer Gruppenstandard mit Forward Secrecy; für eine Vereins-App zu schwer. |
| libsignal | Kein offiziell unterstützter Web-Build. |
| Eigenes Protokoll | Ausgeschlossen. |

Schlüssel-Prüfung über Sicherheitsnummer/QR, sonst kann der Server unbemerkt einen öffentlichen Schlüssel austauschen.

## Was am heutigen Chat bricht

| Stelle | Heute | Mit E2EE |
|---|---|---|
| `internal/chat/search.go` | `m.body LIKE ?` auf dem Server | Suche nur im Client, nur über lokal vorhandene Nachrichten |
| `previewBody` (`handler.go`) | Server kürzt auf 280 Zeichen | Client kürzt; Liste liefert Ciphertext |
| `pushWithBadges` | Nachrichtentext im Push | Generischer Text oder Entschlüsselung im Service Worker (SW hat IndexedDB-Zugriff) |
| `group_sync.go`, `team_groups.go`, `alle_trainer` | Server nimmt Mitglieder automatisch auf | Server kann keinen Schlüssel verpacken (nur V3 betroffen) |
| Neue Mitglieder | sehen den Verlauf nach Regeln | alter Verlauf nur nach Umverpacken durch ein Bestandsmitglied |
| Umfragen (`polls.go`) | Frage im `body` | Frage/Optionen verschlüsselt, Auszählung über IDs bleibt |
| Mitteilungen (`broadcasts`) | vereinsweit | V2: unverschlüsselt; V3: je Empfänger verpackt |
| `internal/media` | Server vermisst Bilder | Maße kommen vom Client |
| Impersonation, Aktivitätsprotokoll | Admin sieht Inhalte | Admin sieht nichts |
| Bestand | Klartext | bleibt Klartext oder wird gelöscht |

## Risks / Trade-offs

- **Bedienung:** Eltern und Jugendliche verlieren Geräte. Ohne Stufe 1/2 aus D3 gehen Verläufe verloren; mit ihnen braucht jede Person Passkey oder Code.
- **iOS-PWA:** Homescreen-PWA und Safari haben getrennten Speicher; der Schlüssel muss in beiden eingerichtet werden (Kopplung oder Wiederherstellung).
- **Scheinsicherheit:** Gegen einen bösartigen Server schützt E2EE in einer Web-App nicht. Das muss in der Kommunikation an die Mitglieder ehrlich stehen.
- **Funktionsverlust:** Serverseitige Suche und Push-Text entfallen, was Nutzer als Verschlechterung wahrnehmen.

## Open Questions

1. D1: Gegen wen genau soll geschützt werden?
2. D2: V1, V2 oder V3?
3. D3: Ist Treuhand durch den Vorstand ausgeschlossen?
4. D4: Reicht eine Melden-Funktion als Moderation bei Chats mit Minderjährigen?
5. Was passiert mit dem Klartext-Bestand: behalten oder nach Frist löschen?
