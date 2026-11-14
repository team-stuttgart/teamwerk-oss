# Proposal: Nutzerkonto schließen

## Why

Verlässt jemand den Verein oder braucht keinen Zugang mehr, gibt es heute nur das harte Löschen (`DELETE /api/users/{id}`). Das scheitert, sobald am Konto Inhalte hängen (Termine, Dateien, Berichte → 409), und wo es gelingt, verschwinden Chat-Verläufe samt Kontext. Der Verein braucht einen Weg, ein Konto endgültig stillzulegen, ohne Vereinsgeschichte zu zerstören. Auf Wunsch sollen die persönlichen Daten dabei so weit entfernt werden, dass vom Konto nur noch ein „ehemaliges Mitglied“ übrig bleibt (Datenschutz, Art. 17 DSGVO).

## What Changes

- **Konto schließen** (`POST /api/users/{id}/close`): Das Konto kann sich nie wieder anmelden. Alle Sitzungen, Push-Abos, Kalender-Feeds und offenen Tokens werden widerrufen, künftige Dienst-Zuteilungen freigegeben. Das Konto fällt aus Auswahllisten, Empfängermengen und dem Mailversand heraus. Alle Daten bleiben erhalten. Das Schließen ist **nicht umkehrbar**; wer zurückkommt, bekommt ein neues Konto (die E-Mail-Adresse wird dafür frei).
- **Optionale Datenreduktion** beim Schließen oder später an einem geschlossenen Konto, immer nur in Richtung „stärker“ (`keine` → `pseudonym` → `anonym`):
  - **Pseudonymisieren:** Kontaktdaten, E-Mail, Login-Name, Wiederherstellungs-E-Mail, Telefonnummern, Adresse, Geburtsdatum, Foto, Passwort und Passwort-Historie werden gelöscht. Der Name wird zu „Ehemaliges Mitglied #XXXX“ (stabiles, zufälliges Kürzel). Chat-Texte, Umfrage-Texte und Chat-Bilder des Kontos werden entfernt; die Nachricht bleibt als Ereignis mit Absender, Zeitpunkt, Konversation, Reaktionen und Lesestand bestehen und erscheint wie eine gelöschte Nachricht. Die Verknüpfung zum Mitgliedsdatensatz bleibt, sodass die Mitgliederverwaltung das Konto weiterhin zuordnen kann.
  - **Anonymisieren:** wie Pseudonymisieren. Zusätzlich heißt das Konto nur „Ehemaliges Mitglied“ (ohne Kürzel), und die Verknüpfung zum Mitgliedsdatensatz sowie Eltern-Verknüpfungen werden getrennt.
- **Neuer Rechte-Block `konten_schliessen`** (Schalter, nicht mannschaftsfähig, sensibel: nur die System-Rolle `admin` vergibt oder entzieht ihn). Die Migration gibt ihn jeder vereinsweiten Funktion, die heute `nutzer: write` trägt und damit bereits hart löschen darf.
- **Nutzerverwaltung (Frontend):** Aktion „Konto schließen…“ mit Dialog (Stufe wählen, Bestätigung durch Eintippen des Namens), Kennzeichnung geschlossener Konten, Filter „geschlossen“ und die Aktion „Daten reduzieren…“ an geschlossenen Konten.
- Der verknüpfte Mitgliedsdatensatz (`members`, Beitrags- und Bankdaten, Kader) bleibt **unberührt**. Austritt und Aufbewahrungsfristen regelt weiterhin die Mitgliederverwaltung.
- Das harte Löschen bleibt unverändert bestehen.

## Capabilities

### New Capabilities
- `nutzerkonto-schliessen`: Konto endgültig schließen, Wirkung auf Anmeldung, Sitzungen, Empfängermengen und Auswahllisten sowie die Stufen Pseudonymisieren/Anonymisieren inklusive Chat-Inhalten.

### Modified Capabilities
- `funktionsrechte`: Der statische Katalog bekommt den Block `konten_schliessen` (ohne Lesestufe, ohne Mannschaftsbezug), dazu die Seed-Migration.

## Impact

- **DB:** Migration `095`: `users.closed_at`, `users.closed_by`, `users.anonymization` (`none|pseudonym|anonym`), `users.pseudonym`. Seed-Zeilen in `club_function_permissions`.
- **Backend:** `internal/auth` (neue Handler, Login/Refresh/Reset/Einladung/Aktivierung sperren geschlossene Konten), `internal/rights/catalog.go`, `internal/policy` (Capability `close_users`), `internal/notify` (zentraler Ausschluss geschlossener Konten), `internal/chat` (Darstellung entfernter Nachrichten), Picker- und Empfänger-Abfragen, `internal/scheduler` (Mail-Erinnerungen), `internal/app/router.go`, Objektrechte- und Tier-Matrix, Broadcast `users`.
- **Frontend:** Nutzerverwaltung (`UsersPage` o. ä.), Typen, Fehlertexte in `lib/errors.ts`, Chat-Darstellung unverändert (gelöschte Nachricht), Vereinsfunktionen-Seite zeigt den neuen Block automatisch über den Katalog.
- **Berechtigungsmodell:** reine Block-Prüfung (`auth.RequireClubPermission(rights.KontenSchliessen, rights.Write)`), keine Funktionsnamen.
- **Ressourcen:** keine neuen Dienste oder Bibliotheken; Anonymisierung läuft in einer Transaktion, Dateilöschung (Foto, Chat-Bilder) danach.
