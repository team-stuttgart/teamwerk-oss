## Why

Chat-Nachrichten liegen im Klartext in Datenbank und Backups. Wer Zugriff auf den Server hat, kann private Unterhaltungen lesen, auch die von Minderjährigen. Heute mitgeschnittene Daten sollen auch mit künftigen Quantencomputern nicht lesbar werden.

## What Changes

- Direkt- und Gruppenchats (Text, Zitate, Bilder, Umfragetexte) werden auf dem Gerät verschlüsselt. Mitteilungen bleiben Klartext.
- Hybrides Verfahren X-Wing (X25519 + ML-KEM-768), AES-256-GCM, Signaturen mit Ed25519.
- Ein Konto-Schlüssel je Person mit Wiederherstellungscode, Sicherheitsnummern, Hinweis bei Schlüsselwechsel.
- Neuer Chat-Schlüssel bei jeder Änderung der Mitglieder. Neue Mitglieder sehen nur Nachrichten ab ihrem Beitritt.
- Suche auf dem Gerät, Push ohne Inhalt.
- Verschlüsselte Meldung an die für Kinderschutz zuständigen Personen.
- Schalter `CHAT_E2EE` je Instanz (aus, `prepare`, `on`). Ohne Schalter ändert sich nichts.

## Capabilities

### New Capabilities
- `chat-ende-zu-ende`: Schlüssel, verschlüsselte Nachrichten, Mitgliederwechsel, Wiederherstellung, Meldungen.

## Impact

- **DB:** Migration `105_chat_e2ee`.
- **Backend:** `internal/chat`, `internal/media`, `internal/scheduler`, CSP ohne Fremdskripte bei `on` (Matomo und Chromecast entfallen).
- **Frontend:** `web/src/lib/chatE2ee`, `ChatPage`, `KinderschutzPage`; neue Abhängigkeiten `@noble/curves`, `@noble/hashes`, `@noble/post-quantum`, `qr`.

## Test-Anforderungen

| Route | Test | Erwartet |
|---|---|---|
| `POST /api/chat/conversations/{id}/messages`, `/polls` | `TestE2EE_KlartextWirdAbgelehnt` | 400 `encryption_required`, nichts gespeichert |
| `POST /api/chat/e2ee/identity`, `GET …/me` | `TestE2EE_IdentitaetNurEinmalUndNurFuerSichSelbst` | 201, 409, 400 |
| `POST …/epochs`, `…/shares`, `GET …/pending` | `TestE2EE_GruppeWechseltSchluesselBeiMitgliederwechsel` | 201/204, 409 bei veraltetem Stand, 403 für Ausgetretene |
| `GET …/messages`, `/search` | `TestE2EE_NeuesMitgliedSiehtKeinenAltenVerlauf` | kein Verlauf vor dem Beitritt |
| `PUT`/`DELETE /api/chat/messages/{id}`, `GET …/keys`, `/search/encrypted` | `TestE2EE_BearbeitenLoeschenUmfrage` | nie zurück zu Klartext, 403 für Fremde |
| `PUT /api/chat/e2ee/backup` | `TestE2EE_NeuerWiederherstellungscode` | 204; 403 ohne Unterschrift des Schlüssels |
| `…/report`, `/api/chat/reports` | `TestE2EE_MeldungNurAnZustaendigeNieAnGemeldete` | gemeldete Person sieht nichts |

Invariante: Der Klartext einer Nachricht erreicht den Server nie (`web/e2e/e2ee`).
