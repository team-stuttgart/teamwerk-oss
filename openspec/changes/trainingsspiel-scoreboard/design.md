## Context

- Verbandsspiele haben den BWHV-Spielbericht (`SpielberichtPanel` in `TermineDetailPage`, `internal/bwhv`/`internal/gamestats`, Tabelle `bwhv_games`). Trainingsspiele sind heute gewöhnliche `games`-Zeilen (`heim`/`auswärts`) und zählen in jeder Auswertung mit; ein eigener Typ existiert nicht. `event_type = 'generisch'` heißt „Sonstiges“ und ist kein Spiel.
- Das Recht „Video hochladen über Dienst“ hängt an `duty_types.grants_video_upload` und wird in `internal/videos/access.go` (`CanUploadForGameViaDuty`) über `duty_assignments → duty_slots.game_id` geprüft. Dasselbe Muster passt hier.
- Spiele werden in mehreren Packages direkt per SQL gelesen (`attendance`, `dutyfairness`, `dashboard`, `absences`, `calendar`, `matchreports`, `scheduler`, `carpooling`, …). Es gibt keine zentrale Spiele-Abfrage.
- Zeitgrenzen laufen über `internal/timez` (`Berlin()`); SSE über `h.hub.Broadcast`/`useLiveUpdates`.
- Vorschau und Entscheidungen: vboard `b_1faf029863b2d8bc`.

## Goals / Non-Goals

**Goals:**
- Trainingsspiel als Kennzeichen, nicht als neuer Typ; bestehende Spiel-Funktionen bleiben unverändert nutzbar.
- Auswertungen schließen Trainingsspiele zuverlässig aus, und neue Auswertungen können es nicht mehr vergessen.
- Die Tafel ist offline-robust bedienbar (Uhr lokal) und für alle live lesbar.

**Non-Goals:**
- Kein offizieller Spielbericht, keine BWHV-Anbindung, keine Torschützen-Statistik pro Spieler, kein Push/Chat des Stands, kein Zuschauer-Vollbild.
- Keine Mehrfach-Bediener und keine Konfliktauflösung auf Ereignisebene.

## Decisions

**1. `games.is_training INTEGER NOT NULL DEFAULT 0 CHECK (is_training IN (0,1))` statt neuem `event_type`.** Ein neuer Typ würde den CHECK-Rebuild der `games`-Tabelle (Fremdschlüssel-Kette) erzwingen und Heim/Auswärts verlieren. Die Spalte ist ein reines `ALTER TABLE ADD COLUMN`. Das Kennzeichen gilt nur für `heim`/`auswärts`; `generisch` mit Kennzeichen → 400.

**2. Auswertungs-Filter pro Abfrage, abgesichert durch einen Arch-Test.** Ein zentrales View (`games_counted`) würde alle Abfragen umbauen und bricht `appdb`-Helfer. Stattdessen `AND g.is_training = 0` an jeder Auswertung und ein Gate `internal/arch/training_games_test.go` (stdlib, Vorbild Broadcast-Gate): scannt SQL-Literale in einer Liste von Auswertungs-Packages, meldet `FROM games`/`JOIN games` ohne `is_training`. Planende Packages (`calendar`, `carpooling`, `scheduler`, Dienstbörse) stehen mit Begründung in einer Allowlist; verwaiste Einträge lassen den Test fehlschlagen. Die Inventur der Auswertungs-Abfragen ist Task 3.

**Inventur der Spiele-Abfragen (Task 3.1).** *Auswertung* (Filter `is_training = 0`): `attendance` (`loadCounts` = Mannschaftsstatistik, `loadMemberEvents` = Mitgliedsstatistik, `GetTeamOpen` = offene Erfassungen), `scheduler/attendance_reminders` (Erinnerung an die Erfassung), `dutyfairness` (`loadSlots`: Gesamtsumme und Zählung der Dienst-Bilanz). *Planung/Anzeige* (zeigen Trainingsspiele weiter, Allowlist im Arch-Test): `attendance/matrix` (Zusagen-Matrix, keine Statistik), `dashboard` (nächste Termine, meine Dienste, Fahrgemeinschaften), `absences` (Abwesenheit zieht Zusagen ab), `matchreports` (Bericht-Ablauf je Bericht/Dienst), `gamestats` (BWHV-Verknüpfung über `games.external_id`), `calendar`, `carpooling`, `duties` (Dienstbörse, Export), `videos`, `auth/event_visibility`, `scheduler` (Treffzeit-/Notiz-Push). Dienste und Zusagen an Trainingsspielen bleiben also voll nutzbar; nur Zählungen und Bilanzen lassen sie weg.

**3. Recht über `duty_types.grants_scoreboard`, nicht über Rechte-Block.** Wie beim Video-Upload gilt jede Zuweisung mit Status `assigned` oder `fulfilled` am **konkreten Spiel** (`cash_substitute`, also ein durch Geld abgelöster Dienst, nicht; wie bei `matchreports`). Ergänzend `claims.CanInKader(spiele, write, kaderID)` für Trainer und `admin`-Rolle (Notausgang, vereinfacht die Umsetzung). Kein neuer Block im Katalog, daher kein Seed/`TestEveryBlockHasCheck`-Eingriff. Prüfung kapselt `scoreboard.CanOperate(claims, gameID)`.

**4. Neues Package `internal/scoreboard`** (Domäne, in `internal/arch` klassifizieren; importiert keine andere Domäne, liest `games`/`duty_*` per SQL). Routen (englisch, Tier „Authenticated“ plus Objektprüfung):
- `GET /api/games/{id}/scoreboard` (Lesen, alle mit Zugriff aufs Spiel; Zugriff über die vorhandene Spiel-Sichtbarkeit `auth/event_visibility.go`)
- `PUT /api/games/{id}/scoreboard` (Einrichten, Abschnitte, Namen)
- `POST /api/games/{id}/scoreboard/events`, `DELETE /api/games/{id}/scoreboard/events/{eventId}` (Rückgängig)
- `POST /api/games/{id}/scoreboard/claim` (Bedienung übernehmen)
- `POST /api/games/{id}/scoreboard/clock` (Uhr starten/stoppen, Abschnitt weiter)
Das Bedienrecht kommt aus `GET …/scoreboard` (`can_operate`, `can_take_over`), nicht aus dem Spiel-Detail: `games` und `scoreboard` sind getrennte Domänen und importieren sich nicht.
Jede Mutation: Rolle/Dienst **und** `RowsAffected`, Fremd-Objekt 404, `h.hub.Broadcast("scoreboard-changed")`, Objektrechte-Matrix-Fixture.

**5. Schreibsperre als Zeile, nicht als Verbindung.** `game_scoreboards.operator_user_id` + `operator_seen_at`. Schreiben setzt/verlängert die Sperre, wenn sie frei, abgelaufen (10 min) oder eigen ist; sonst 409 mit Name des Bedieners. `claim` setzt sie ausdrücklich. Alternative (WebSocket-Presence) verworfen: eine Binary, kein neuer Kanal, SQLite genügt.

**6. Spieluhr lokal, Server speichert nur Ereignisse.** Ereignisart `kind` ∈ `goal`, `seven_m_goal`, `seven_m_miss`, `yellow`, `two_min`, `red`, `blue`, `timeout` (CHECK-Constraint; eine neue Art braucht eine Migration). Stand = Anzahl nicht zurückgenommener `goal` + `seven_m_goal`; 7m-Bilanz = `seven_m_goal` / (`seven_m_goal` + `seven_m_miss`). Keine automatische Disqualifikation (dritte 2 min, Rot): die Tafel erfasst, sie wendet keine Regeln an. Jedes Ereignis trägt `period_id` und `clock_sec` (Sekunden im Abschnitt) vom Client. Der Server rechnet den Stand aus nicht zurückgenommenen Toren (`undone = 0`). Keine Tick-Last; ein Reload stellt die Uhr aus dem letzten Ereignis plus Lokalzeit wieder her (läuft/steht als Feld `clock_running_since`). Rückgängig setzt `undone = 1` (Verlauf bleibt nachvollziehbar), löscht nicht.

**7. Abschluss ist abgeleitet, nicht gespeichert.** `closed = today(Berlin) > date(games.date)`, geprüft in jedem Schreibpfad (auch für admin → 409). Kein Statusfeld, kein Job; Datumsvergleich auf `date[:10]` (Gotcha DATE-Felder).

**8. Frontend:** `ScoreboardPanel` (Karte auf der Detailseite, statt der Spielbericht-Zone; Lesesicht oder Bedienerkopf je nach `can.operate_scoreboard` aus der Spiel-Antwort), `ScoreboardPage` unter `/termine/spiel/:id/tafel` als Vollbild über der App-Hülle (matchday: dunkel, `brand-ink`/`brand-accent`, nur Tokens, lucide-Icons), Konfig-Blatt über `Sheet`. `useLiveUpdates` auf `scoreboard-changed`. Wake Lock bei laufender Uhr. Terminkopf/Kalender/Liste: Stempel „Trainingsspiel“ (`Stamp`) und Kopf-Tag „Trainingsspiel“.

**9. Kein Push.** Weder `notify.Send` noch Event-Log; die Tafel erzeugt keine `user_events`.

## Risks / Trade-offs

- [Eine Auswertung wird übersehen] → Inventur (Task 3) plus Arch-Test; eine übersehene Abfrage zählt das Trainingsspiel mit, kein Datenverlust.
- [Zeitnehmer-Gerät fällt aus, Sperre hält] → Ablauf nach 10 min und Übernahme per `claim`.
- [Funkloch in der Halle] → Ereignisse werden clientseitig gepuffert und mit ihrer Client-Zeit nachgesendet; Reihenfolge über `seq`. Bei 409/Abschluss wird verworfen und angezeigt.
- [Zeitgrenze am Mitternacht-Spiel] → bewusst einfach (Tag nach `date`); ein Spiel über Mitternacht wird erst am Tag nach `date` geschlossen.
- [Kennzeichen später geändert] → Auswertungen ändern sich rückwirkend; gewollt, die Tafel bleibt erhalten, ihre Routen antworten dann 404 bei `is_training = 0`, die Daten bleiben in der DB.

## Migration Plan

Migration `087_trainingsspiel_scoreboard` (nächste freie Nummer; zuvor `ls internal/db/migrations` prüfen): `ALTER TABLE games ADD COLUMN is_training`, `ALTER TABLE duty_types ADD COLUMN grants_scoreboard`, drei neue Tabellen mit `ON DELETE CASCADE` auf `games`. Additiv, rückwärtskompatibel zum Vorgänger-Binary (kein `migrate down` im Betrieb). Danach Diensttyp „Zeitnehmer“ im Verein mit dem Merkmal versehen und eine Dienstvorlage für Trainingsspiele (Zeitnehmer, Kamera) anlegen; kein automatischer Datenumbau.

## Open Questions

- Ob später eine Dienstvorlage-Voreinstellung „Trainingsspiel“ beim Anlegen automatisch gewählt wird (heute manuell am Spiel).
