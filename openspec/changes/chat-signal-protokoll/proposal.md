## Why

Die erste Fassung der Chat-Verschlüsselung (`chat-ende-zu-ende`) verlangt von jeder Person, einen Schlüssel einzurichten und einen Wiederherstellungscode aufzubewahren, und stellt ungeprüfte Personen in den Vordergrund. Das überfordert viele. Gewünscht ist eine Verschlüsselung wie bei Signal oder WhatsApp: Sie ist einfach da.

## What Changes

- **BREAKING (nur Testinstanzen):** Das eigene Verfahren wird durch das Signal-Protokoll ersetzt (Signals Bibliothek `libsignal` als WebAssembly). Nachrichten der Testfassung sind danach nicht mehr lesbar.
- Jeder Browser ist ein eigenes Gerät und meldet sich beim Öffnen der App selbst an. Keine Einrichtung, kein Wiederherstellungscode.
- Neue Geräte sehen alles ab der Anmeldung. Den früheren Verlauf überträgt die Person per QR-Code von einem eigenen Gerät.
- Eigene Geräte lassen sich ansehen und abmelden; ein neues Gerät im Konto wird gemeldet.
- Die Prüfung von Personen bleibt möglich, ist aber freiwillig und steht hinter dem Schloss-Symbol. Sie sperrt nie das Senden.
- Meldungen an die für Kinderschutz zuständigen Personen und der Schalter `CHAT_E2EE` bleiben.

## Capabilities

### New Capabilities
- `chat-signal-protokoll`: Geräte, Zustellung, Verlaufsübertragung, freiwillige Prüfung, Meldungen. Ersetzt `chat-ende-zu-ende`.

## Impact

- **DB:** Migration `106_chat_signal` (neue Tabellen für Geräte, Warteschlange, Nachlieferung; entfernt die Schlüsseltabellen aus `105`).
- **Backend:** `internal/chat`, `internal/scheduler`, `internal/auth` (Kontoschließung). CSP erlaubt WebAssembly, in Go und in den nginx-Vorlagen: Betreiber müssen nginx neu rendern.
- **Frontend:** `web/src/lib/chatE2ee`, `ChatPage`, `ChatEncryption`; `@noble/curves` und `@noble/post-quantum` entfallen; 830 KB WebAssembly (rund 280 KB komprimiert), nur bei eingeschalteter Verschlüsselung geladen.
- **Werkzeug:** `tools/signal-wasm` (Rust), nur zum Aktualisieren der Bibliothek nötig.

## Test-Anforderungen

| Route | Test | Erwartet |
|---|---|---|
| `POST /api/chat/conversations/{id}/messages`, `/polls` | `TestE2EE_KlartextWirdAbgelehnt` | 400 `encryption_required`, nichts gespeichert |
| `POST /api/chat/e2ee/devices`, `PUT …/keys`, `DELETE …`, `GET …/me` | `TestE2EE_GeraetMeldetSichAnUndAb` | 201/204, fremde Geräte 404 |
| `POST /api/chat/e2ee/bundles` | `TestE2EE_VorschluesselNurEinmalUndNurImGemeinsamenChat` | Einmalschlüssel nur einmal, nichts ohne gemeinsamen Chat |
| `POST …/messages`, `GET …/devices`, `GET /e2ee/queue`, `POST …/ack` | `TestE2EE_NachrichtErreichtGenauDieAktuellenGeraete` | 201; 409 `devices_stale` bei veralteter Geräteliste |
| `POST …/resend-request`, `GET /e2ee/resends`, `POST …/envelopes` | `TestE2EE_NachreichenAchtetAufDenVerlauf` | nichts vor dem Beitritt |
| `PUT`/`DELETE /api/chat/messages/{id}` | `TestE2EE_BearbeitenLoeschenUmfrage` | nie zurück zu Klartext |
| `PUT`/`GET /api/chat/e2ee/transfers/{transfer}` | `TestE2EE_VerlaufNurZwischenEigenenGeraeten` | fremdes Konto 404 |
| `…/report`, `/api/chat/reports` | `TestE2EE_MeldungNurAnZustaendigeNieAnGemeldete` | gemeldete Person sieht nichts |

Invarianten: Der Klartext erreicht den Server nie (`web/e2e/e2ee`). Ein bösartiger Server kann Nachrichten nicht fälschen, verschieben oder umadressieren (`session.test.ts`, gegen die echte Bibliothek). Niemand muss etwas einrichten oder bestätigen, um zu schreiben.
