# Kinderschutz-Nachweise

> Nicht per `@` importiert — lesen, bevor du hier arbeitest: `internal/childprotection`, `/kinderschutz`, `club_functions.child_protection_required`, Migrationen `096`, `097`.

## Gotchas

**Pflicht ist eine Eigenschaft der Funktion, kein Name:** Nachweispflichtig ist, wer nicht ausgetreten ist (`members.status <> 'ausgetreten'`) und eine nicht archivierte Funktion mit `club_functions.child_protection_required = 1` trägt. Die einzige Abfrage dafür ist `requiredSQL` in `internal/childprotection/store.go` (Übersicht, Profil und Löschjob teilen sie). Sie liest `member_club_functions`, nicht `kader_staff`: mannschaftsgebundene Funktionen stehen immer auch dort. Die Eigenschaft ändert wie alle Eigenschaften nur die System-Rolle `admin` (Regel E6, `errProperties`). Migration `096` setzt sie für `trainer`; weitere Funktionen schaltet der Verein selbst zu. Jede pflichtige Funktion verlangt alle vier Arten.

**Vom Führungszeugnis nie eine Kopie:** Gespeichert werden nur die Tatsache der Einsichtnahme, das Ausstellungsdatum (`issued_on`, nur Monat) und `no_relevant_entry = 1` (§ 72a Abs. 5 SGB VIII); ein `CHECK` erzwingt das für `kind = 'fuehrungszeugnis'`. Ein Datum der Einsichtnahme gibt es nicht: `done_on` ist nur wegen `NOT NULL` gefüllt (= `issued_on`) und wird nie angezeigt. Es gibt keinen Upload und kein Freitextfeld. Wer hier eine Datei- oder Notizspalte ergänzen will, verstößt gegen § 72a SGB VIII.

**Datensparsame Datumsangaben (`NewRecord.normalize`):** Ehrenkodex und Selbstverpflichtung werden nur als „vorgelegt“ vermerkt (`done_on` = Erfassungstag, die API nimmt kein Datum an). Schulung und Führungszeugnis speichern nur den Monat als Monatsersten (`YYYY-MM-01`; die API akzeptiert `YYYY-MM` oder `YYYY-MM-DD`, ein Zukunftsmonat → 400). Die Gültigkeit läuft deshalb vom Monatsersten, ein Nachweis läuft bis zu einen Monat früher ab als bei tagesgenauem Datum (bewusst konservativ).

**Status wird bei jeder Abfrage berechnet:** `Compute` in `status.go` nimmt je Art den Eintrag mit dem jüngsten Bezugsdatum (Führungszeugnis: Ausstellung, sonst `done_on`) und die Gültigkeit aus `system_settings` (`kinderschutz_gueltigkeit_<art>`, Monate, 0 = unbefristet). Ablaufdatum und Status (`missing`/`valid`/`expiring` ≤ 56 Tage/`expired`) werden nie gespeichert, damit eine geänderte Frist sofort für alle Einträge gilt. Tests stellen die Uhr mit `SetClockForTest`.

**Löschfrist nur für das Führungszeugnis:** `child_protection_presence.last_required_on` hält fest, wann jemand zuletzt pflichtig war. Der tägliche Job (`SchedulerJob`, über `Scheduler.AddJob`, Tagesmarker `kinderschutz_loeschlauf` in `system_settings`) löscht Führungszeugnis-Einträge drei Monate nach der letzten Pflicht (`RetentionMonths = 3`, gesetzliches Maximum nach § 72a Abs. 5 SGB VIII, bewusst nicht einstellbar); ohne Presence beginnt die Frist mit dem ersten Lauf. Ehrenkodex, Selbstverpflichtung und Schulung bleiben. Der Cron-Prozess hat keinen Hub, die Übersicht sieht die Löschung beim nächsten Laden.

**Lesen nur mit Block oder als die Person selbst:** `kinderschutz` ist ab `read` sensibel. `GET /api/members/{id}/child-protection` liegt im Authenticated-Tier und antwortet ohne `kinderschutz: read` mit 404 (auch der Person selbst); den eigenen Stand liefert nur `GET /api/me/child-protection`, ohne Verlauf und ohne Namen der Erfassenden.
