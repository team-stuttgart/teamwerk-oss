# Design: Kinderschutz-Nachweise

## Context

- Vereinsfunktionen sind Daten (`club_functions` mit Eigenschaften wie `is_player`, `leadership_group`). Zuweisungen stehen in `member_club_functions`, mannschaftsgebundene zusätzlich in `kader_staff`. Eigenschaften darf nach Regel E6 (`internal/clubfunctions/rules.go`, `errProperties`) nur die System-Rolle `admin` ändern.
- Rechte sind Blöcke im Katalog (`internal/rights/catalog.go`, aktuell 18). `SensitiveFrom` macht einen Block admin-only. Capabilities und Nav-Einträge leitet `internal/policy/rules.go` ab.
- Vereinsweite Einstellungen liegen ohne Cache als Schlüssel in `system_settings` (Vorbild `internal/settings/bewirtung.go`).
- Scheduler-Jobs mit Tagesabstand laufen über `runHourly`. Domänen-Jobs hängt `main.go` per `AddJob` ein, synchron und mit `flock` (Muster `gamestats/job.go`).
- Ein Nutzer ist über `members.user_id` mit seinem Mitglied verknüpft.

## Goals / Non-Goals

**Goals:**
- Pflicht, Status und Ablauf sind aus Daten berechnet, ohne Funktionsnamen im Code.
- Vom Führungszeugnis existiert in TeamWERK nie eine Kopie, und seine Angaben verschwinden fristgerecht von selbst.
- Ein eigenes Domänen-Package, keine Querimporte.

**Non-Goals:** Erinnerungen per Push/Mail, Bestätigung durch die Person selbst, Export, Uploads, Nachweise für Personen ohne Mitgliedsdatensatz, je Funktion verschiedene Nachweisarten (eine pflichtige Funktion verlangt immer alle vier).

## Decisions

### D1 — Datenmodell (Migration `096_kinderschutz`)
- `ALTER TABLE club_functions ADD COLUMN child_protection_required INTEGER NOT NULL DEFAULT 0 CHECK (child_protection_required IN (0,1))`, danach `UPDATE … SET child_protection_required = 1 WHERE key = 'trainer'`. Das Literal steht in der Migration (SQL), nicht in Go; `TestNoClubFunctionNamesInCode` prüft nur Go-Code unter `internal/`/`cmd/`.
- `child_protection_records(id INTEGER PRIMARY KEY AUTOINCREMENT, member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE, kind TEXT NOT NULL CHECK (kind IN ('ehrenkodex','selbstverpflichtung','fuehrungszeugnis','schulung')), done_on TEXT NOT NULL, issued_on TEXT NULL, no_relevant_entry INTEGER NOT NULL DEFAULT 0, recorded_by INTEGER NULL REFERENCES users(id) ON DELETE SET NULL, recorded_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, CHECK (kind <> 'fuehrungszeugnis' OR (issued_on IS NOT NULL AND no_relevant_entry = 1)))`, Index `(member_id, kind)`. Datumsfelder als `"2006-01-02"`-Text, gemäß Gotcha „SQLite DATE-Felder“.
- `child_protection_presence(member_id INTEGER PRIMARY KEY REFERENCES members(id) ON DELETE CASCADE, last_required_on TEXT NOT NULL)` für die Löschfrist.
- `system_settings`-Schlüssel `kinderschutz_gueltigkeit_<kind>` mit den Vorgaben 0/0/60/48 (`INSERT OR IGNORE`).
- Seed: `kinderschutz: write` für vereinsweite Funktionen mit `mitglieder: write` (Muster `080`/`095`).

Alternative „Gültigkeit als Spalte am Eintrag gespeichert“: eine geänderte Frist würde dann nicht rückwirkend gelten. Verworfen, weil die Spec das sofortige Wirken verlangt. Alternative „Pflicht je Funktion und Nachweisart“: mehr Flexibilität, als heute gebraucht wird; erweiterbar, ohne das Datenmodell der Einträge zu ändern.

### D2 — Wer ist pflichtig (eine SQL-Stelle)
`requiredMembersSQL` in `internal/childprotection` liefert Mitglied plus Funktionsbezeichnungen:
```sql
SELECT m.id, … , group_concat(cf.label, ', ')
FROM members m
JOIN member_club_functions mcf ON mcf.member_id = m.id
JOIN club_functions cf ON cf.key = mcf.function
WHERE cf.child_protection_required = 1 AND cf.archived_at IS NULL
  AND m.status <> 'ausgetreten'
GROUP BY m.id
```
Diese Abfrage nutzen Übersicht, Profil und Job gleichermaßen. Gefiltert wird nach Status `<> 'ausgetreten'`, gemäß Gotcha „Statusfilter auf Mitglieder“.

### D3 — Status in Go berechnet
`status.go`: `Compute(records []Record, months map[Kind]int, today time.Time) map[Kind]Status`. Je Art gilt der Eintrag mit dem jüngsten Bezugsdatum (Führungszeugnis: `issued_on`, sonst `done_on`). Ablauf ist `AddDate(0, months, 0)`, `expiring` gilt bei ≤ 56 Tagen. Reine Funktion mit Tabellen-Tests, mit fester Uhr (`clock`-Variable wie `SetFeedClockForTest`).

### D4 — Routen und Rechte
| Route | Tier | Objektprüfung |
|---|---|---|
| `GET /api/child-protection` | `RequireClubPermission(kinderschutz, read)` | – |
| `GET /api/members/{id}/child-protection` | Authenticated | `claims.Can(kinderschutz, read)`, sonst 404 |
| `POST /api/members/{id}/child-protection` | `RequireClubPermission(kinderschutz, write)` | Mitglied existiert, sonst 404 |
| `DELETE /api/child-protection/records/{id}` | `RequireClubPermission(kinderschutz, write)` | `RowsAffected`, sonst 404 |
| `GET /api/me/child-protection` | Authenticated | nur eigenes Mitglied über `members.user_id` |
| `GET /api/settings/child-protection` | `RequireClubPermission(kinderschutz, read)` | – |
| `PUT /api/settings/child-protection` | `RequireClubPermission(kinderschutz, write)` | – |

Die Personenroute liegt bewusst im Authenticated-Tier mit Prüfung im Handler: So bekommt ein Fremder 404 statt 403 (Existenz nicht erratbar), wie es die Objektrechte-Matrix verlangt. Der Katalog-Eintrag ist `{Kinderschutz, "Kinderschutz", true, false, Read}`. Capabilities: `child_protection_read`, `child_protection_write`. Den Nav-Eintrag „Kinderschutz“ → `/kinderschutz` gibt es nur mit `Can(kinderschutz, read)`. Alle Fehler gehen über `httpx.WriteError`, Mutationen broadcasten `child-protection`.

### D5 — Löschjob
`childprotection.SchedulerJob(db)` läuft über `AddJob` und darin einmal am Tag (eigener `system_settings`-Marker wie `runHourly`, Datum statt Stunde). In einer Transaktion:
1. `INSERT … ON CONFLICT DO UPDATE SET last_required_on = today` für alle Pflichtigen (D2).
2. `INSERT OR IGNORE` mit `today` für Mitglieder, die Führungszeugnis-Einträge, aber keine Presence-Zeile haben.
3. `DELETE FROM child_protection_records WHERE kind = 'fuehrungszeugnis' AND member_id IN (SELECT member_id FROM child_protection_presence WHERE last_required_on < date(today, '-6 months'))`.

Danach Broadcast über den Hub ist nicht möglich (Cron-Prozess ohne Hub); die Übersicht sieht die Löschung beim nächsten Laden. Gelöscht wird hart, ohne Protokoll des Inhalts; `slog.Info` hält nur die Anzahl fest.

### D6 — Frontend
- `KinderschutzPage.tsx` (lazy, `/kinderschutz`): `PAGE_HEADER` mit Chip „nur offene“. Auf dem Desktop eine Tabelle (Name, Funktionen, vier Status-Spalten mit lucide-Icons `CheckCircle2`/`Clock`/`AlertTriangle`/`Circle` und Ablaufdatum), auf Mobile `MobileCard`. Ein Klick auf eine Person öffnet ein Modal mit Verlauf und Formular (Art, Datum, beim Führungszeugnis Ausstellungsdatum und Checkbox „kein einschlägiger Eintrag“). Liegt das Ausstellungsdatum mehr als drei Monate vor der Einsichtnahme, erscheint ein Hinweis, aber keine Sperre. Eine Einstellungskarte (Gültigkeiten) gibt es nur mit `child_protection_write`. Live-Update über `useLiveUpdates('child-protection')`.
- `ProfilePage.tsx`: Karte „Kinderschutz“, wenn `required` oder Einträge vorhanden, nur lesend.
- `ClubFunctionsPage.tsx`: Checkbox „Kinderschutz-Nachweise nötig“ neben den übrigen Eigenschaften (nur admin editierbar).
- Nur Komponenten aus `components/ui` und Konstanten. Status-Farben über `brand-*`-Tokens (`brand-danger` für abgelaufen/fehlend, `brand-info` für bald ablaufend).

## Risks / Trade-offs

- [Pflicht hängt nur an `member_club_functions`, nicht an `kader_staff`] → Eine mannschaftsgebundene Funktion wird immer auch in `member_club_functions` zugewiesen (Zuweisung vor Kader-Eintragung), daher reicht diese Tabelle. Das sichert ein Test.
- [Löschjob läuft nicht, wenn der Scheduler-Cron ausfällt] → Der Heartbeat des Scheduler-Wrappers meldet das. Die Frist ist eine Obergrenze, ein späterer Lauf holt nach.
- [Sensible Daten in Server-Backups] → wie bei geschlossenen Konten: Backups rotieren nach 14 Tagen, Hinweis in `10-deployment.md` ergänzen.
- [Token wächst mit jedem Block] Der 19. Block brachte die umfangreichste Test-Persona auf 1029 Byte über die Faustregel 1024 in `TestToken_Groesse`. → Grenze auf 1280 angehoben (Token nur im Header/Speicher, Server-Limit 8 KB), Entscheidung des Nutzers; eine kompaktere Kodierung bleibt eine spätere Option.
- [Funktionsbezeichnung statt Schlüssel in der Übersicht] → nur Anzeige, keine Prüfung, damit im Einklang mit „Blöcke statt Namen“.

## Migration Plan

Migration `096` ist additiv. Die Down-Migration entfernt Tabellen, Spalte, Settings-Schlüssel und Seed-Zeilen. Das Vorgänger-Binary ignoriert Spalte und Block. Nach dem Deploy ist das Feature sofort aktiv; Trainer erscheinen mit allen vier Nachweisen auf `missing`, bis der Verein sie nachträgt.
