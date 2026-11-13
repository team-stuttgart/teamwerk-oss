# Design: Nutzerkonto schließen

## Context

- `users.can_login` ist bereits vergeben: `0` heißt „Kinder- bzw. Stellvertreterkonto, noch nicht aktiviert“. `ResetPassword` (`storePassword(…, "can_login=1")`) und `UpdateUser` setzen es wieder auf `1`. Als Merker für „geschlossen“ taugt es deshalb allein nicht.
- Die Eindeutigkeit von E-Mail und Login-Name gilt nur für `can_login = 1` (Partial-Indizes `users_email_login_unique`, `users_login_name_unique`).
- Anzeigenamen werden an rund 30 Stellen per `first_name || ' ' || last_name` aus `users` gebildet (Chat, Dienste, Spielberichte, Picker).
- Chat-Nachrichten kennen ein Soft-Delete (`messages.deleted_at`). Lese-Routen liefern dann `''` als Text, Zitate „[Nachricht gelöscht]“, die Suche filtert `deleted_at IS NULL`. Der Text bleibt aber in der Tabelle. `CHECK ((length(body) > 0 OR media_id IS NOT NULL) …)` verbietet einen leeren Text ohne Bild.
- Die Bilder einer Nachricht stehen in `message_media` (Album, `media_id` ohne CASCADE) bzw. im Altfeld `messages.media_id`. Umfragen stehen in `chat_polls`/`chat_poll_options` (`label` 1–100 Zeichen).
- Push und Event-Log laufen zentral über `notify.Send`. Mails an Nutzer verschicken dagegen der Scheduler (Dienst-Erinnerungen) und `internal/auth` (Kontofluss).
- `DeleteUser`/`deleteUserRows` (`internal/auth/handler.go`) zeigen, welche Konto-Tabellen es gibt und wie man Lesestände sauber hält.

## Goals / Non-Goals

**Goals:**
- Ein Merker, den alle Zugangs- und Empfängerpfade billig prüfen können.
- Die Datenreduktion verändert nur Schreibpfade. Die rund 30 Lesestellen für Namen bleiben unangetastet.
- Alles in einer Transaktion; Dateien werden erst nach dem Commit gelöscht.

**Non-Goals:**
- Kein Wiedereröffnen, keine Selbstbedienung, kein zeitgesteuertes automatisches Anonymisieren.
- Keine Änderung am Mitgliedsdatensatz (`members`) und an vereinsbezogenen Inhalten (Mitteilungen, Spielberichte, Dateien, Videos, Ordner, Terminserien).
- Kein Umhängen von `sender_id` auf ein gemeinsames Platzhalterkonto.

## Decisions

### D1 — Eigene Spalten statt `can_login`
Migration `094_users_closed`: `closed_at DATETIME NULL`, `closed_by INTEGER NULL REFERENCES users(id) ON DELETE SET NULL`, `anonymization TEXT NOT NULL DEFAULT 'none' CHECK (anonymization IN ('none','pseudonym','anonym'))`, `pseudonym TEXT NULL` mit Partial-Unique-Index `WHERE pseudonym IS NOT NULL`. Alles per `ALTER TABLE ADD COLUMN`, kein Tabellen-Neubau. Das Vorgänger-Binary ignoriert die Spalten.

Beim Schließen setzt das System **zusätzlich** `can_login = 0`. Damit greifen sofort alle bestehenden Login-Abfragen (`… AND can_login = 1`), und E-Mail und Login-Name werden über die Partial-Indizes frei. Die Pfade, die `can_login` wieder auf `1` setzen (Passwort-Reset, Aktivierung in `UpdateUser`, Kinder-Konto-Aktivierung), bekommen zusätzlich `AND closed_at IS NULL` bzw. weisen ab. Alternative „nur `closed_at`“: dann müssten alle Login- und Unique-Pfade einzeln angepasst werden, und es bliebe ein Index-Neubau.

### D2 — Sitzungen und Zubehör beim Schließen
In derselben Transaktion löscht das System `refresh_tokens`, `password_reset_tokens`, `email_change_tokens`, offene `invitation_tokens` der Adresse, `push_subscriptions`, `calendar_tokens` und künftige `duty_assignments` (Slot-Datum ≥ heute). Der Access-Token (≤ 15 min) läuft aus. Zusätzlich sendet das System `permissions-changed` an den Nutzer (`BroadcastToUsers`), damit ein offener Client sofort refresht und dabei 401 bekommt. Eine DB-Prüfung bei jedem Request wäre teurer und anders als alle übrigen Rechte-Prüfungen, die am Token hängen.

### D3 — Empfänger zentral ausschließen
`notify.Send` filtert die Empfänger-IDs als ersten Schritt gegen `users.closed_at IS NULL`, noch vor dem Event-Log. Damit sind alle Push-Anlässe mit einem Eingriff abgedeckt; die Audience-Helfer (`TeamAudience`, `ClubAudience`, `rights.UsersWith`) bekommen den Filter zusätzlich, damit Zähler stimmen. Die Mail-Pfade im Scheduler filtern selbst; dazu prüft ein Test, dass kein geschlossenes Konto eine Erinnerung bekommt. Picker (`UsersPicker`, Chat-Kontakte, Dienst-Zuteilung, Mitteilungs-Empfänger) bekommen `AND u.closed_at IS NULL`. Die Lesebestätigungen zählen geschlossene Mitglieder einer Konversation nicht als Empfänger. Ihre Zeile in `conversation_members` bleibt, damit Lesestände und Lese-Marken (Wasserstand) unverändert bleiben.

### D4 — Name als Daten, nicht als Lese-Logik
Die Datenreduktion überschreibt `first_name`/`last_name`: Pseudonym `first_name = 'Ehemaliges Mitglied'`, `last_name = '#' || pseudonym`; Anonym `first_name = 'Ehemaliges'`, `last_name = 'Mitglied'`. So zeigen alle bestehenden Lesestellen den neuen Namen, ohne angefasst zu werden. Das Kürzel besteht aus vier Zeichen eines Alphabets ohne verwechselbare Zeichen (`crypto/rand`, z. B. `23456789ABCDEFGHJKMNPQRSTUVWXYZ`, ≈ 920 000 Werte). Bei einer Kollision mit dem Unique-Index wird neu gewürfelt. Alternative „Hash der ID“: das ließe sich durch Durchprobieren auf das Konto zurückführen.

### D5 — Was die Reduktion löscht
Am Nutzer werden `email`, `login_name`, `recovery_email`, `street`/`zip`/`city`, `date_of_birth`, `photo_path` auf NULL gesetzt, `password` auf `''`. Gelöscht werden `password_history`, `user_phones`, `user_visibility`, `vehicle_info`, `notification_preferences` und `user_events`. Die Fotodatei wird nach dem Commit gelöscht (`background.Go`, Fehler nur geloggt). Bei `anonym` zusätzlich `pseudonym = NULL`, `members.user_id = NULL` für das verknüpfte Mitglied und `DELETE FROM family_links WHERE parent_user_id = ?`.

Liegen am Konto bereits verknüpfte Datensätze, die über die Konto-ID Personen nennen (z. B. `member_change_drafts`), entfernt die Reduktion diese ebenfalls, weil sie an dem Konto nicht mehr bearbeitet werden. Einträge, die nur die Konto-ID als Bearbeiter tragen (`game_lineup.added_by`, `game_responses.responded_by`, Ersteller-Spalten), bleiben stehen: Mit dem reduzierten Namen sind sie Metadaten ohne Personenbezug.

### D6 — Chat: vorhandenes Soft-Delete nutzen
Für alle Nachrichten mit `sender_id = ?`:
1. Zuerst die Medien-IDs aus `message_media` und `messages.media_id` sammeln.
2. `UPDATE messages SET body = '-', media_id = NULL, deleted_at = COALESCE(deleted_at, CURRENT_TIMESTAMP), edited_at = NULL WHERE sender_id = ?`. Der Platzhalter `'-'` erfüllt den CHECK. Die Lese-Routen geben bei `deleted_at` ohnehin `''` aus, die Suche filtert diese Nachrichten bereits.
3. `DELETE FROM message_media WHERE message_id IN (…)`, danach die `media`-Zeilen und nach dem Commit die Dateien (Original und Vorschaubilder).
4. `UPDATE chat_poll_options SET label = '-' WHERE message_id IN (SELECT id FROM messages WHERE sender_id = ?)`. Die Stimmen bleiben.

Die Nachrichten-IDs ändern sich nicht. Deshalb bleiben Wasserstände, Lese-Marken, `message_reads`, Reaktionen und `reply_to_id` gültig, und `clampReadState` wird nicht gebraucht. Das Nachrichten-Lösch-Gate ist nicht betroffen, weil kein `DELETE FROM messages` vorkommt. Alternative „neue Spalte `redacted_at` + eigene Darstellung“: das brauchte Änderungen an allen Lese-Routen und am Frontend und brächte keinen Gewinn.

### D7 — Routen, Recht und Fehlercodes
- `POST /api/users/{id}/close` und `POST /api/users/{id}/anonymize` in einer eigenen Router-Gruppe mit `auth.RequireClubPermission(rights.KontenSchliessen, rights.Write)`.
- Neuer Block `KontenSchliessen Block = "konten_schliessen"`, Katalog `{KontenSchliessen, "Konten schließen", false, false, Write}`. `SensitiveFrom: Write` macht ihn nach E6 zu einem Block, den nur ein Admin vergibt.
- Capability `close_users` in `internal/policy/rules.go`. Das Frontend prüft nur diese.
- Reihenfolge der Prüfung (Objekt vor Validierung): ID parsen → Konto laden (404) → eigenes Konto (400) → Ziel ist `admin` und Aufrufer nicht (403) → Body/Stufe (400) → Zustand (409 `account_closed` / `account_not_closed` / `anonymization_not_higher`).
- Fehlerantworten über `httpx.WriteError`. Die neuen Domänen-Codes kommen in `web/src/lib/errors.ts`.
- Beide Handler broadcasten `users` (bestehender Helfer `broadcastFinance(ctx, "users")`). Bei Reduktion zusätzlich `chat`-Events an die betroffenen Konversationen über den Chat-Hub, damit offene Verläufe neu laden. Nachvollziehbar bleibt der Schritt über `users.closed_by`/`closed_at` und das Aktivitätsprotokoll (`internal/audit` erfasst die Mutation mit Routen-Muster und Ziel-ID). Zusätzlich schreibt der Handler eine `slog.Warn`-Zeile mit Ausführendem, Ziel-ID und Stufe, ohne Namen.

### D8 — Gemeinsamer Kern
`closeUser(ctx, tx, targetID, actorID)` und `reduceUser(ctx, tx, targetID, level) (files []string, convs []int, err error)` liegen in `internal/auth/close.go`. `close` ruft bei Stufe ≠ `none` direkt `reduceUser` in derselben Transaktion auf. Die Chat-Schritte greifen auf Chat-Tabellen zu; das tut `deleteUserRows` heute schon aus `internal/auth`, also kein neuer Package-Import (Arch-Test).

### D9 — Frontend
In der Nutzerverwaltung bekommt jede Zeile im `ActionMenu` den Eintrag „Konto schließen…“ (`MENU_ITEM_DANGER`, nur mit `close_users`). Das Modal (`MODAL`, `MODAL_TITLE`) erklärt die Wirkung, bietet die drei Stufen als Radio und aktiviert `BTN_DANGER` erst, wenn der eingetippte Name stimmt. Geschlossene Konten zeigen ein Badge „geschlossen“ bzw. „pseudonymisiert“/„anonymisiert“ und als einzige Aktion „Daten reduzieren…“, und zwar nur mit Stufen über der aktuellen. In der Kopfzeile kommt ein Filter-Chip offen/geschlossen/alle dazu (`HEADER_CTRL`). Das Live-Update läuft über den bestehenden `useLiveUpdates`-Handler für `users`.

## Risks / Trade-offs

- [Access-Token bleibt bis zu 15 min gültig] → `permissions-changed` erzwingt bei offenem Client einen Refresh, der an `refresh_tokens` scheitert. Verbleibendes Restrisiko: Ein manipulierter Client nutzt den Token bis zum Ablauf. Das ist dasselbe Modell wie beim Entzug einer Funktion.
- [Anonym ist innerhalb der DB nicht vollständig unverknüpfbar] Nachrichten tragen weiter dieselbe `sender_id`, Zeitstempel bleiben → Wer DB-Zugriff hat, kann über Zeitmuster theoretisch Rückschlüsse ziehen. Die Bedingung des Nutzers („Ereignis mit Metadaten bleibt“) verlangt genau das. Im UI ist das Konto nicht unterscheidbar.
- [Neue Mail- oder Picker-Pfade vergessen den Filter] → Test im Scheduler, Test je Picker. Kein generisches Gate: Der zentrale Filter in `notify.Send` deckt Push und Event-Log ab, nur Mails laufen separat.
- [Fotodatei- oder Medienlöschung scheitert nach Commit] → loggen. Die Datei ist dann verwaist, aber nicht mehr verlinkt und damit über die App nicht erreichbar. Geprüft wird das per Test über die Medien-Route (404).
- [Backups enthalten weiter Klartext] → bekannte Grenze: Die Server-Backups rotieren nach 14 Tagen. Das kommt in die Betreiber-Doku (`docs/agent/10-deployment.md`, Abschnitt Backup).
- [Ein Konto mit `admin`-Rolle wird geschlossen] → Nur ein Admin darf das, und das eigene Konto ist ausgeschlossen. Damit bleibt mindestens der Ausführende als Admin übrig.

## Migration Plan

1. Migration `094`: Spalten, Index, Seed `konten_schliessen: write` für vereinsweite Funktionen mit `nutzer: write` (Muster `080`). Die Down-Migration entfernt Seed-Zeilen, Index und Spalten (`ALTER TABLE DROP COLUMN`, SQLite ≥ 3.35 in modernc vorhanden).
2. Ein Rollback des Binarys ohne Down-Migration ist unkritisch: Das Vorgänger-Binary ignoriert die Spalten und den unbekannten Block. Geschlossene Konten bleiben über `can_login = 0` gesperrt, wären dort aber über Passwort-Reset reaktivierbar. Das gehört in die Release-Notiz.
