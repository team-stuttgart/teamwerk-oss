# Bekannte Gotchas

Hier stehen nur die **domänenübergreifenden** Fallen; sie gelten überall. Die
domänenspezifischen Gotchas liegen unter `docs/agent/domains/` und sind **nicht**
importiert. **Bevor du Code in einem der Bereiche aus dem Index unten änderst, lies die
zugehörige Datei.** Gotcha-Titel sind dort unverändert, ein Verweis wie „Gotcha
‚Video-Download'" findet sich per `grep -r` über `docs/agent/`.

## Index der Domänen-Gotchas

| Datei | Lesen, wenn du anfasst … | Gotchas |
|---|---|---|
| `domains/dienste.md` | `internal/games/regen.go`, Massenlauf, Ausrichter, `internal/duties`, `internal/dutyfairness`, Diensttypen/Vorlagen | Auto-Duty-Regen (`is_custom`, `template_id IS NULL`), Dienst-Zeitmodus, Dienst-Ablösung, Massen-Dienstregeneration, Bewirtungs-Rotation, Heimspieltag-Ausrichter, Dienst-Bilanz, Dienst-Anleitungen |
| `domains/termine.md` | Spiel-Treffzeit, Kalender-Deep-Links, H4A-Import | Spiel-Treffzeit (`timez.MeetTime`), Kalender-Sprung (Spieleliste auf 200 gekappt), H4A-Spielimport (fremde Zugangsdaten, Betriebsvorbehalte) |
| `domains/benachrichtigungen.md` | `internal/notify`, `internal/eventlog`, neue Push-Anlässe, Lösch-Routen mit Grund | Event-Log (`user_events`), Empfängermenge `notify.TeamAudience`, Absage-Benachrichtigungen (`reason`/`silent`), Trainer-Meldung bei Umentscheidung |
| `domains/bwhv.md` | `internal/bwhv`, `internal/gamestats`, `/staffeln` | BWHV-Spielberichte (Abruf, PDF-Parser, Spieler-Identität), Staffel-Statistiken (Halbzeitgrenze, Spielmatrix, Rote Karte), Betrieb |
| `domains/video.md` | `internal/videos`, `tools/video-encoder`, Video-Wiedergabe/Cast | Video-Streaming (AirPlay/Chromecast/CSP), Encodier-Profil (H.265/fMP4), Video-Upload (Desktop-Tool), Video-Sichtbarkeit (drei Stellen deckungsgleich), Upload-Berechtigung über Dienst, Video-Download |
| `domains/chat.md` | `internal/chat`, `ChatPage.tsx`, Chat-Bilder | Chat-Bild-Platzhalter (shrink-to-fit), Chat-Alben (`message_media`), Long-Press-Overlay iOS, Read-Receipts, Umfragen, Gruppen-Herkunft, App-Icon-Badge |
| `domains/finanzen.md` | SEPA, Beitragslauf, Bankdaten, Tresor | SEPA-XML-Schema (DK-TVS), SEPA-Beitragslauf (Halbierung), Zero-Knowledge-Betrieb |
| `domains/dokumente.md` | `internal/files`, `policy.FolderAccess` | Ordner-Rechte (Eigentümer-Vorrang, Team-Principals) |
| `domains/trainingstagebuch.md` | `internal/trainingdiary` | Saison-Zuordnung, Nachweis-Retention (410), Lese-/Schreibrechte |

## Datum und Zeit

**SQLite DATE-Felder:** Die API liefert Datumsfelder als ISO-Timestamp (`"2026-05-30T00:00:00Z"`). Im Frontend für Vergleiche immer `.slice(0, 10)`, für Konstruktionen `date + 'T12:00:00'`. **Das trifft auch Go-Code:** wer `games.date` über ein generisches `SELECT` scannt und den String als Vergleichs- oder Match-Schlüssel weiterreicht (z. B. an `runAutoRegen`), muss auf `date[:10]` kürzen. `regenSingleDay`s `WHERE date=?` matcht sonst nie, und der Lauf tut still nichts. Dasselbe gilt auf der **Schreibseite**: eine DATE-Spalte, die per Gleichheit gesucht wird (`spieltag_ausrichter.date`), muss in der Form `"2006-01-02"` gespeichert werden.

**SQLite DATETIME-Felder im Frontend (Zeitzone):** `CURRENT_TIMESTAMP`-Spalten, roh als String gescannt (`user_events.created_at`, `users.last_login_at`, Chat-`sent_at`), kommen als `"2026-08-16 15:44:12"` an: UTC, aber ohne Zonenkennung. `new Date(...)` liest das als Ortszeit („vor 2 Std." für einen frischen Eintrag). Jede Anzeige eines roh gescannten Zeitstempels läuft deshalb über `parseServerTime()` aus `web/src/lib/relativeTime.ts`.

## Daten und Abfragen

**Teamname: Anzeige vs. Identität:** `teams.name` ist ein Identitätsschlüssel (`kader.ensureTeam`, `TeamNumberFromName`), **kein Anzeigewert**. Er hat keine Saison und trägt bei Mannschaft 1 keine Nummer. Angezeigt wird immer die Langform `appdb.TeamLongName(alias)` bzw. im Frontend `display_long`, für Kader einer gewählten Saison `buildTeamLongName`. Ein neues `SELECT t.name` für eine Ausgabe an Menschen (API, Push, Export, Kalender) ist ein Fehler. `teams.name` umzubenennen ist kein Ausweg, weil `ensureTeam` dann Dubletten anlegt.

**Korrelierte Team-Prädikate über `game_teams`:** Termin-Teams immer **über `game_id` korrelieren**: `EXISTS (SELECT 1 FROM game_teams WHERE game_id = ds.game_id AND team_id IN (…))` trifft den PK. Bei Dienst-Slots erledigt das `appdb.SlotInTeamsSQL`. Ein korreliertes `ds.game_id IN (SELECT game_id FROM game_teams WHERE team_id IN (<korreliert>))` scannt je Zeile die ganze Tabelle (Dienstbörse: 2,9 s). Ein Index auf `game_teams(team_id)` hilft nicht, denn nach `ANALYZE` scannt der Planer wieder. `TestBoardAssigneesPlan_KeinScanAufGameTeams` prüft das.

**Statusfilter auf Mitglieder:** Wer „nicht ausgetretene" Mitglieder meint, filtert mit `members.status <> 'ausgetreten'`, **nicht** mit `= 'aktiv'`. Förderkinder (`status = 'foerderkind'`) und Verletzte fielen sonst unsichtbar heraus, denn die Query liefert weiter Zeilen, nur nicht die gemeinten.

**Aktive Saison:** Spielplan und Dienst-Erstellung setzen eine aktive Saison voraus (`/admin/saisons`). Ohne sie schlagen Game- und Slot-Inserts mit FK-Fehler fehl.

**Übungsgruppen (`kader.kind='practice'`):** Eine Übungsgruppe ist ein Kader **ohne** `teams`-Zwilling. Besitzer eines Trainings ist immer `kader_id`. `training_sessions.team_id IS NULL` ist **kein Datenfehler**, sondern das Gate: Spiele, Dienste, Kasse, Strafen, Videos, Ordner-Principals und die Mannschafts-Anwesenheitsauswertung hängen an `teams.id` und bleiben dadurch strukturell unerreichbar (fail-closed). Deshalb **nie per Backfill füllen**. Eine Fläche wird bewusst hereingeholt, indem sie den Anker auf `kader_id` wechselt **und** einen eigenen Schalter bekommt (Vorbild: iCal, `calendar_tokens.include_practice_groups`). Anwesenheit **erfassen** (`internal/trainings`) ist drin, **auswerten** nur über die eigenen Gruppen-Routen `/api/practice-groups/{id}/attendance-*` (Anker `kader_id`); die Mannschafts-Statistik (`/api/teams/…`) zählt Gruppentrainings nicht. Die **Mitglieds**-Statistik (`/api/members/{id}/attendance-stats`) ankert auf `kader_id` und zählt sie mit, damit ein reines Übungsgruppen-Kind im Profil seine Termine sieht; ihr Trainer-Zweig liest `kader_trainers` (auch Gruppentrainer), nicht die View `trainer_memberships` (nur Mannschaften). Lesen dürfen admin, `sportliche_leitung` und `vorstand` alles (`attendance.seesAllStats`). Einziges anwendungsseitiges Gate: `extended_members_add/_remove` auf `kind='practice'` → HTTP 409.

## Server-Muster

**SSE Live-Updates:** Jede Mutations-Route ruft `h.hub.Broadcast("domain-event")`, das Frontend abonniert mit `useLiveUpdates((event) => { if (event === 'domain-event') reload() })`. Fehlt eine der beiden Seiten, bleibt die Seite nach fremden Änderungen stumm. Handler mit Mutationen brauchen das Feld `hub *hub.EventHub`. Das Broadcast-Gate (`internal/arch/broadcast_test.go`) prüft die Backend-Seite.

**Push Notifications:** Gesendet wird **ausschließlich** über `notify.Send(db, cfg, userIDs, category, title, body, url, opts...)` bzw. `notify.SendAsync(...)` mit denselben Argumenten. **Nie** `push.SendToUsers` direkt (Push-Fan-out-Gate) und **nie** ein nackter `go` (Goroutine-Gate). `notify.Send` schreibt zuerst den Event-Log und filtert erst danach nach Präferenzen. Wer Push von Hand baut, umgeht den Log. Aus einem HTTP-Handler heraus `SendAsync`: der Versand läuft pro Empfänger synchron und ließ sonst Requests hängen (bis 10/2026 taten das 17 Handler); `TestArchitecture_KeinSynchronerNotifyImHandler` meldet jedes `notify.Send` außerhalb von `notify`/`scheduler`. Empfängermenge eines Mannschaftstermins ist `notify.TeamAudience` (Details: `domains/benachrichtigungen.md`). Scheduled Notifications laufen als Job in `internal/scheduler/`, idempotent über `notification_log`. VAPID-Keys erzeugt `go run ./cmd/teamwerk gen-vapid` (`.env`: `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`, `VAPID_EMAIL`). iOS empfängt nur als Homescreen-PWA. HTTP 410 bereinigt die Subscription.

**Fehlerantworten, Hintergrund-Goroutinen, Objektrechte-Matrix (Betriebshärtung Welle 2, 09/2026) — Fehlerantworten (`internal/httpx`):** `httpx.WriteError(w, r, status, code, err)` schreibt `{"error": code}` nach außen und bei 5xx eine `slog.Error`-Zeile mit Pfad, Methode, `user_id` und `err`. `err.Error()` erreicht den Client nie, denn `http.Error(w, err.Error(), …)` leakt SQLite-Spaltennamen. Generische Codes sind Konstanten (`httpx.CodeInternal`, `CodeInvalidID`, `CodeInvalidBody`, `CodeNotFound`, `CodeForbidden`, `CodeConflict`, `CodeValidation`, übersetzt in `web/src/lib/errors.ts`). Domänen-Codes, die das Frontend matcht, bleiben Literale. Listen-Routen deckeln mit `httpx.Paging(r, 50, 200)`. Neue Handler nutzen `httpx` von Anfang an. Für die Zahl der `http.Error`-Aufrufe gilt eine Ratchet-Regel: sie darf nur sinken.

**Aktivitätsprotokoll und Request-ID (`internal/audit`, Change `audit-log`):** Die äußerste Middleware vergibt jedem `/api/`-Request eine Request-ID (`X-Request-ID`, im Context über `httpx.RequestID`, steht in jeder 5xx-Zeile von `httpx.WriteError`) und protokolliert Mutationen sowie Lesezugriffe mit 4xx (außer 401)/5xx in einer **eigenen** SQLite-Datei (`AUDIT_DB_PATH`, 90 Tage). Gespeichert werden nur Routen-Muster und **numerische** Pfadparameter; Body, Query-String, IP und Tokens nie. Wer einen neuen Pfadparameter mit sensiblem numerischem Wert einführt (etwa eine PIN), muss ihn in `numericParams` ausnehmen. Die Datei gehört nicht ins Backup: ein neues Backup- oder Umzugs-Target, das ganz `/var/lib/teamwerk` kopiert, braucht `--exclude 'audit.db*'`. Einsicht: `GET /api/admin/audit-log`, nur System-Rolle `admin`.

**Hintergrundarbeit:** Ein Panic in einer Goroutine außerhalb des HTTP-Pfads beendet den Prozess. Deshalb `background.Go(name, fn)` (Recover, Log, Metrik `teamwerk_background_panics_total`). `background.Go` zählt den Job für `background.Wait()` (Herunterfahren wartet bis 10 s, Tests warten auf asynchronen Versand); eine **dauerhafte Schleife** mit eigenem Context-Ende (Poller, Writer, Verbraucher) startet über `background.GoDaemon`, sonst blockiert `Wait` für immer. Arbeit **nach** der Antwort braucht einen eigenen Context (`context.WithTimeout(context.Background(), …)`), denn `r.Context()` ist dann bereits gecancelt und der Insert scheitert still. **Scheduler-Jobs laufen synchron**, nie über `background.Go`: `scheduler:run` ist ein kurzlebiger Cron-Prozess, ein Hintergrund-Lauf stirbt mit ihm. Domänen-Jobs hängt `main.go` über `Scheduler.AddJob` ein, denn `internal/scheduler` ist Foundation. Überlappende Ticks verhindert eine `flock`-Sperre (Muster: `gamestats/job.go`).

## Rechte und Vereinsfunktionen

**Blöcke statt Namen:** Ein neues Recht ist eine Prüfung auf einen Block des Katalogs (`claims.Can`/`CanAny`/`CanInKader`/`KaderCan`, Router `auth.Require*Permission`), nie ein Vergleich mit einem Funktionsschlüssel, auch nicht in SQL (`mcf.function = 'trainer'`). `TestNoClubFunctionNamesInCode` meldet beides. Passt kein Block, ist das eine Katalog-Entscheidung (neuer Block in `internal/rights/catalog.go`, Seed, Migration, Spec `funktionsrechte`), kein Sonderfall im Handler. Ein Block ohne Prüfung lässt `TestEveryBlockHasCheck` rot werden. Details: `docs/agent/03-go.md`.

**Schlüssel sind unveränderlich:** `club_functions.key` steht in `member_club_functions.function`, `kader_staff`, `duty_types.target_role`/`audiences`, `folder_permissions.principal_ref` und im Token (`fk`, `tf`, `tk`). Umbenannt wird nur die Bezeichnung (`label`); eine nicht mehr gebrauchte Funktion wird archiviert, nicht gelöscht. `spieler` und `trainer` sind Systemfunktionen.

**Zuordnung ist nicht Funktion:** `kader_staff` (und die View `kader_trainers`) hält die Eintragung im Kader. Ob jemand die Funktion noch **trägt**, steht im Token (Router-Gate, `KaderCan`). Zugehörigkeit (Termine sehen, als Stab zählen) hängt an der Eintragung (`appdb.AllStaff`), Rechte mit Datenschutzbezug (Absagegründe) an der getragenen Funktion. Wer eine Funktion abgibt, verliert die Rechte mit dem nächsten Token (≤ 15 min, sofort über `permissions-changed`).

**Personas in Tests:** `testutil.Token(…, []string{"trainer"})` trägt die Seed-Rechte, aber **keine** Kader-Zuordnung. Für alles, was am Kader hängt (`CanInKader`, `KaderCan`), `testutil.DBToken` mit echter Funktion und `AddKaderTrainer`/`AddKaderStaff` verwenden.

## Sicherheit am Objekt

**Upload-Pfad und Objektrechte (Sicherheitswelle 1, 09/2026) — Detail- und Mutationsrouten prüfen am Objekt, nicht nur am Tier.** Fremdes Objekt → **404** (Existenz nicht erratbar) oder 403. Mutationen prüfen Rolle **und** `RowsAffected`. Die Tier-Matrix (`matrix_test.go`) läuft auf leerer DB und beweist nur das Tier. Für das Objekt gibt es die Objektrechte-Matrix (`internal/permissions/object_matrix_test.go`): eine neue `{id}`-Route braucht dort einen Fixture-Erzeuger (Objekt gehört B, Aufruf als A → 403/404), sonst ist der Test rot. Ausnahmen stehen in `openByDesign`, `knownGaps` und `todoFixtures`. Antwortet eine Route mit 400, bevor sie das Objektrecht geprüft hat, ist das ein Befund („Validierung vor Autorisierung"). Der Regressionstest für ein Objekt-Gate gehört ins Domänen-Package.

**Uploads vertrauen nur dem Inhalt** (`internal/upload`, `internal/media`, Muster für jeden neuen Upload-Pfad): Der Inhalt wird immer gesnifft, die Endung kommt aus einer Typ→Endung-Map, der Client-`Content-Type` ist nur informativ. Ausgeliefert wird mit explizitem `Content-Type` aus dem gespeicherten Wert und mit `Content-Disposition: attachment` für alles außer `image/*`. `filepath.Ext(hdr.Filename)` ist ein Review-Blocker: eine `.html` mit behauptetem `image/png` lief sonst als HTML unter dem App-Origin.

**Tresor-Schlüssel und Sessions:** Der entschlüsselte Vereins-Privatschlüssel liegt als nicht exportierbarer `CryptoKey` in IndexedDB (`lib/vaultKeyStore.ts`). Nur Setup und Rotation fordern `extractable: true` an. Impersonation ist auditiert (`impersonated_by` im Token, `slog.Warn`, Event-Log-Kategorie `admin`). `JWT_SECRET` muss mindestens 32 Byte lang sein und darf nicht der Beispielwert sein, sonst startet der Server nicht.

## Frontend-Rendering

**Gelbe Haarlinie unter abgerundetem `border-t-4` (Card/Modal):** Chromium rastert die abgerundete obere Kante bei fraktionalem Zoom bzw. fraktionaler Skalierung in getrennten Compositing-Layern, sichtbar als zweite, ungerundete gelbe Linie. `transform-gpu` steht deshalb fest in `CARD_FRAME` (`lib/buttonStyles.ts`, Basis von `CARD`/`MODAL`) und `transform:translateZ(0)` in der `.card`-Regel von `web/public/benutzerhandbuch.html`.

**Bilder ohne Layout-Sprung:** Bei bekannten Dimensionen tragen Platzhalter **und** `<img>` `width: <naturalWidth>px` + `aspect-ratio`, gedeckelt über `max-width`. Die Layout-Box darf nie vom Ladezustand der Daten abhängen, sonst springt in shrink-to-fit-Containern unter iOS Safari der Inhalt. Hintergrund und Messmethode: `domains/chat.md` (Chat-Bild-Platzhalter).
