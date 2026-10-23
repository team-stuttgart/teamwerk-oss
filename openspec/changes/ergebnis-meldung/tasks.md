# Tasks

## 1. Datenmodell

- [ ] 1.1 Migration `090_ergebnis_meldung`: `result_announcements` (`AUTOINCREMENT`, `bwhv_game_id UNIQUE`), `game_result_acks`; Rebuild `notification_preferences` (CHECK + `ergebnisse_eigene`/`ergebnisse_verein`, Spalte `display_enabled DEFAULT 1`) und `user_events` (CHECK erweitert), Bestand 1:1 kopiert; Down rückwärts. Test `TestMigration090_Bestand` (Zeilen vorher = nachher, neue Kategorien speicherbar, Down läuft).
- [ ] 1.2 `push.ValidCategories` um beide Kategorien erweitern. Test: `prefs_test.go` deckt beide ab.

## 2. Abruf und Erkennung (`internal/gamestats`)

- [ ] 2.1 Ergebnis-Fenster in `dueFor`: eigene Begegnung ohne Endstand, Anwurf in `[jetzt−5h, jetzt−60min]`, Kadenz `ResultPollInterval` = 5 min, `Reason: "ergebnis"`. Tests in `window_test`/`job_test`: 17:05 bei Anwurf 16:00 fällig, 16:50 nicht, 4 min nach letztem Abruf nicht, mit Endstand nur Berichts-Fenster, nach 5 h nicht mehr, fremde Begegnung öffnet kein Fenster.
- [ ] 2.2 `SaveSchedule` liefert `[]NewResult` für Übergänge `home_goals` NULL → Wert bei `game_id IS NOT NULL` und `date >= gestern` (Berlin). Tests: erster Endstand → 1 Eintrag, Korrektur → 0, gleicher Endstand erneut → 0, Spiel von vorgestern → 0, fremde Begegnung → 0.
- [ ] 2.3 `Announce(ctx, db, results) []Announcement` per `INSERT OR IGNORE` in `result_announcements`, nur neue Zeilen zurück. Test: zwei Aufrufe mit derselben Begegnung → genau eine Zeile, zweiter Aufruf liefert leer.

- [ ] 2.4 Platzierung: nach `SaveSchedule` Staffel abgeschlossen? → eigene Mannschaften (ohne Nutzerfilter) mit Platz 1–3 aus `table_json` als `placement` anlegen (≤ 3 Tage nach letzter Begegnung, `INSERT OR IGNORE`). Tests: Meister → Zeile Platz 1, Platz 4 → keine, offene Begegnung → keine, zweiter Lauf → keine weitere, Saisonende vor 2 Wochen → keine.

## 3. Zielgruppen und Versand

- [ ] 3.1 `notify.ClubAudience(db, exclude []int) []int`: alle Konten minus `exclude`, minus Nutzer mit `push_enabled=0 AND display_enabled=0` für `ergebnisse_verein`. Tests: schließt eigene aus, schließt Doppel-Opt-out aus, nimmt Nutzer ohne Präferenz auf. Audience-Gate bleibt grün.
- [ ] 3.2 Text-Helfer `ResultTitle`/`ResultBody` (Langname über `appdb.TeamLongName`, Perspektive aus `games.is_home`, Sieg/Niederlage/Unentschieden, Halbzeit optional, URL `/termine/game/<id>`). Tabellentest mit Heim/Auswärts, ohne Halbzeit, Unentschieden.
- [ ] 3.2a Texte für Platzierungen (`PlacementTitle`/`PlacementBody`: Meister/Vizemeister/Platz 3, Staffelname, Punkte). Tabellentest.
- [ ] 3.3 `SendResults(db, cfg, anns, send)`: je Meldung `ergebnisse_eigene` an `TeamAudience` (einzeln), `ergebnisse_verein` an `ClubAudience` (je Nutzer gebündelt, ab 2 Ergebnissen „N neue Ergebnisse" mit Ziel `/`), stets `NoEmail()`. Logzeile `minuten_nach_anwurf`. Tests mit `notify.Send`-Double: Zielgruppen disjunkt, Bündelung, kein Mail-Zweig, `user_events` für eigene auch bei Doppel-Opt-out.
- [ ] 3.4 Einbinden: Cron-Job (`job.go`) synchron `notify.Send` + Eintrag in `syncNotifyAllowlist` mit Begründung; manuelle Routen (`handler.go` sync/poll) über `notify.SendAsync`. Gesendet wird nach dem Commit. Tests: Job-Lauf mit neuem Endstand erzeugt `user_events`, manueller Poll ebenfalls (mit `background.Wait()`), Sync-Notify-Gate grün.

## 4. API

- [ ] 4.1 `GET /api/game-results/pending` (Authenticated): Meldungen `id > last_id`, ≤ 48 h, je mit `scope` own/club, gefiltert nach `display`, eigene zuerst; Endstand live aus `bwhv_games`. Tests: Happy-Path Spieler sieht eigenes Ergebnis (200), bestätigt → leer, `display` aus → club fehlt, älter 48 h → fehlt, ohne Token 401.
- [ ] 4.2 `POST /api/game-results/ack {up_to_id}`: Wasserstand nur vorwärts, 204; Broadcast an den eigenen Nutzer (`BroadcastToUsers`, `game-results-acked`), damit andere offene Geräte das Modal schließen. Tests: 204 und Stand gesetzt, kleinere ID ändert nichts, fehlende/negative ID 400, ohne Token 401. Broadcast-Gate grün.
- [ ] 4.3 `GET`/`PUT /api/profile/notification-preferences`: `display` für die beiden Ergebnis-Kategorien lesen/schreiben, für andere ignorieren. Tests: Default `push/display=true`, `display:false` persistiert, `games` ohne `display` unverändert (204), unbekannte Kategorie 400.
- [ ] 4.4 Routen in `BuildRouter` (Authenticated-Tier); Tier-Matrix und Objektrechte-Matrix ergänzen (keine `{id}`-Route, Eintrag nur falls verlangt).

## 5. Frontend

- [ ] 5.1 `sw.ts`: bei `push` `postMessage({type:'push'})` an alle Fenster. Vitest für den Handler.
- [ ] 5.2 Hook `useGameResults` (Abruf bei Mount, `visibilitychange`, SW-Message; `useLiveUpdates` auf `game-results-acked`). Vitest: ruft bei jedem Auslöser ab, kein Modal bei leerer Liste.
- [ ] 5.3 `GameResultsModal` aus `components/ui` (`Sheet`, `ListRow`, `Stamp`), Gruppen „Meine Mannschaft"/„Weitere Mannschaften", Schließen und Zeilen-Tipp senden `ack`; in `AppShell` eingehängt. Vitest: Gruppierung, Ack mit höchster ID, Navigation zum Termin. Gates (Typografie, Tokens, Matchday) grün.
- [ ] 5.3a Platzierungs-Karte mit Inline-SVG (Pokal/Medaille), Hallenboden-Hintergrund und Konfetti (CSS, `prefers-reduced-motion` respektiert), in beiden Varianten gestaltet. Vitest: Platz 1 zeigt Pokal und „Meister", Platz 2/3 Medaille, Reihenfolge vor den Ergebnissen.
- [ ] 5.4 Profil-Tab „Sonstiges": Gruppe „Ergebnisse" mit zwei Zeilen und je Push/Anzeige-`Toggle`. Vitest: Defaults an, Umschalten speichert `display`.

## 6. Doku und Verifikation

- [ ] 6.1 `docs/agent/domains/bwhv.md` („keine Benachrichtigung" nur noch für Spielberichte, Ergebnis-Fenster), `docs/agent/domains/benachrichtigungen.md` (Zielgruppen, interessenbasierter Log, Bündelung, Cron-Versand), Index in `06-gotchas.md`.
- [ ] 6.2a Review: Architektur (Gates, Paketgrenzen), UX (Modal-Fluss, Mobile 375 px), Performance (Abfragen je Lauf, Index-Nutzung), Sicherheit (Objektrechte, keine fremden Daten im Feed). Befunde beheben oder begründet festhalten.
- [ ] 6.2b Visualisierung im lokalen vBoard prüfen (Bildpaar klassisch/matchday für Modal, Platzierung, Profil).
- [ ] 6.2 `/verify-change`, `openspec validate ergebnis-meldung`, `make ui-vergleich FILTER=ergebnis` für Modal und Profil (beide Varianten).

## Workflow follow-up

- Nach dem ersten Spielwochenende: `minuten_nach_anwurf` aus dem Log auswerten (D3) und Push-Menge „Alle Mannschaften" bewerten.
- Change archivieren (`/opsx:archive`).
