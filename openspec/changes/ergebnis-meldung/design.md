# Design: Ergebnis-Meldung

## Context

- **Ergebnisse kommen nur aus dem BWHV-Abruf.** `gamestats.SaveSchedule` schreibt
  `bwhv_games.home_goals`/`guest_goals` per Upsert. `games` hat bewusst keine
  Ergebnisspalten. Eine Begegnung hat Vereinsbezug, wenn `bwhv_games.game_id` auf einen
  `games`-Eintrag zeigt.
- **Der automatische Abruf läuft nicht im Server-Prozess**, sondern im Cron-Prozess
  `scheduler:run` (`gamestats.SchedulerJob`, synchron, `flock`-Sperre). Er hat keinen
  `hub.EventHub` und kann offene Sitzungen nicht per SSE erreichen. Nur der manuelle
  Anstoß (`POST /api/staffeln/sync`, `/{id}/poll`) läuft im Server.
- **Das Fenster ist abgeleitet** (`window.go`): Abruf frühestens `PollDelay` = 2 h nach
  dem frühesten Anwurf des Tages, solange ein `sGID` fehlt, Kadenz `PollInterval` =
  15 min über `bwhv_staffeln.polled_at`.
- **Benachrichtigungen** laufen über `notify.Send`: Event-Log aus der ungefilterten
  Liste, dann Push nach `notification_preferences`. Mannschaftstermine nutzen
  `notify.TeamAudience`. Aus dem Cron-Prozess darf nicht `SendAsync` gesendet werden,
  sonst stirbt der Versand mit dem Prozess.
- **`notification_preferences`** hat `(user_id, category, push_enabled, email_enabled)`
  und einen CHECK über die Kategorien. Ein neuer Wert erfordert einen Tabellen-Rebuild
  (Vorbild Migration `027`). `user_events.category` hat einen eigenen CHECK
  (Migration `060`).
- **Höchste Migration ist `089`.**

## Goals / Non-Goals

**Goals:**
- Endstand eigener Begegnungen wenige Minuten nach Freigabe beim Verband melden.
- Zwei Zielgruppen, je Push und Anzeige, einzeln abschaltbar, Default an.
- Genau eine Meldung je Begegnung, auch bei wiederholten Abrufen, Korrekturen und
  manuellem Komplettabruf.
- Ein Modal sammelt alle offenen Ergebnisse, statt einzelne Modals zu stapeln.

**Non-Goals:**
- Live-Zwischenstände und die Anzeigetafel als Auslöser (eigener Change).
- E-Mail für Ergebnisse.
- Meldungen zu Spielberichten (PDF), Tabellenstand oder fremden Begegnungen.
- SSE aus dem Cron-Prozess. Dafür bräuchte es eine Brücke zwischen den Prozessen,
  die es im Projekt nicht gibt.

## Decisions

### D1 Erkennung im Upsert, nicht durch Vergleich nach dem Lauf
`SaveSchedule` liest vor dem Upsert einmal je Staffel, welche Begegnungen schon einen
Endstand tragen (`resultsBefore`). Bekommt eine Begegnung mit `game_id` erstmals einen,
legt es in **derselben Transaktion** die Meldung an. Danach wäre der alte Wert
überschrieben, deshalb muss das vorher passieren (Muster RSVP-Umentscheidung).
Erkennen und Versenden sind getrennt: Der Versand (`SendAnnouncements`) beansprucht jede
Meldung per `UPDATE … SET notified_at = … WHERE notified_at IS NULL`. Ein Absturz
zwischen Commit und Versand verliert so nichts, und Cron-Lauf und manueller Abruf senden
nie doppelt.
*Alternative:* ein Feld „gemeldet" an `bwhv_games`. Verworfen, weil es eine zweite
Wahrheit neben dem Endstand wäre. Die Idempotenz übernimmt D2.

### D2 `result_announcements` als Idempotenz und als Feed
```sql
CREATE TABLE result_announcements (
    id            INTEGER  PRIMARY KEY AUTOINCREMENT,
    kind          TEXT     NOT NULL CHECK (kind IN ('result','placement')),
    bwhv_game_id  INTEGER  UNIQUE REFERENCES bwhv_games(id) ON DELETE CASCADE,
    game_id       INTEGER  REFERENCES games(id) ON DELETE CASCADE,
    staffel_id    INTEGER  REFERENCES bwhv_staffeln(id) ON DELETE CASCADE,
    team_id       INTEGER  REFERENCES teams(id) ON DELETE CASCADE,
    team_name     TEXT,     -- BWHV-Schreibweise der eigenen Mannschaft (Platzierung)
    place         INTEGER,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    notified_at   DATETIME,  -- Versand beansprucht (D1)
    CHECK ((kind = 'result' AND bwhv_game_id IS NOT NULL AND game_id IS NOT NULL)
        OR (kind = 'placement' AND staffel_id IS NOT NULL AND team_id IS NOT NULL
            AND place BETWEEN 1 AND 3))
);
CREATE UNIQUE INDEX idx_result_announcements_placement
    ON result_announcements(staffel_id, team_id) WHERE kind = 'placement';
```
Eine Tabelle für beide Arten, weil die Bestätigung (D4) ein gemeinsamer Wasserstand
über eine fortlaufende ID ist.
- Meldung über `INSERT OR IGNORE`: idempotent gegen wiederholte Abrufe. Versendet wird,
  was `notified_at IS NULL` trägt und jünger als 6 h ist (siehe D1).
- **`AUTOINCREMENT` ist Pflicht:** Die Bestätigung ist ein Wasserstand (D4). Eine
  wiederverwendete ID würde als gesehen gelten (gleiche Lehre wie
  `messages.id`/Chat-Lesestand).
- Endstand, Gegner und Halbzeit werden nicht kopiert. Das Modal liest sie live aus
  `bwhv_games` und zeigt so auch eine spätere Korrektur. Push und Event-Log frieren den
  Text zum Sendezeitpunkt ein (wie bisher).
- **Flut-Schutz:** Gemeldet werden nur Begegnungen mit `date >= gestern` (Berlin). Ältere
  Übergänge werden übergangen, ohne eine Zeile anzulegen.
- *Alternative:* `notification_log`. Verworfen, weil es keine fortlaufende ID für den
  Feed des Modals liefert.

### D2a Platzierung am Saisonende
Nach jedem `SaveSchedule` prüft der Abruf, ob die Staffel abgeschlossen ist:
`COUNT(*) > 0` und keine Begegnung mit `home_goals IS NULL`. Ist sie es und liegt die
letzte Begegnung höchstens drei Tage zurück (Flut-Schutz wie bei Ergebnissen, Fenster
wie `CatchUpDays`), werden die eigenen Mannschaften der Staffel bestimmt, über dieselbe
Ableitung wie `ownTeams` (verknüpfte Begegnungen → `game_teams`), nur ohne
Nutzerfilter. Ihr Platz kommt aus dem frisch gespeicherten `table_json`
(`TableRow.Position`). Jeder Platz ergibt eine `placement`-Zeile per `INSERT OR IGNORE`
(bis Migration 091 nur Platz 1–3; ab Platz 4 Holzmedaille, siehe unten)
über den Partial-Unique-Index. Kein Namensabgleich mit `teams.name`: Der BWHV-Name
stammt aus den verknüpften Begegnungen, wie in den Staffel-Statistiken.
*Annahme:* Die Tabelle im selben Abruf enthält das letzte Ergebnis schon, denn
Handball4All rechnet beides aus derselben Quelle.

### D3 Ergebnis-Fenster in `dueFor`
- Neu und vor dem Berichts-Fenster geprüft: Gibt es heute eine Begegnung mit
  `game_id IS NOT NULL AND home_goals IS NULL`, deren Anwurf in `[jetzt − 5 h, jetzt − 60 min]`
  liegt, ist die Staffel fällig mit `Reason: "ergebnis"`.
- Für die Kadenz gilt dann `ResultPollInterval` = 5 min statt 15 min, weiterhin über
  `polled_at`, ohne Zustandsfeld.
- 60 min deckt die kürzesten Jugendspiele (2 × 20 min plus Pause) ab, ohne zu früh zu
  fragen. 5 h begrenzt einen Spieltag, an dem der Zeitnehmer nie freigibt.
- **Offene Annahme:** Die H4A-Schnittstelle liefert den Endstand vor oder mit dem `sGID`.
  Kommt er nur zusammen mit dem Bericht, verkürzt das Fenster nur die Wartezeit auf den
  ersten Abruf. Der Job protokolliert deshalb je Meldung `minuten_nach_anwurf`, um das
  nach den ersten Spieltagen zu prüfen.

### D4 Bestätigung als Wasserstand
`game_result_acks(user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
last_id INTEGER NOT NULL)`.
- `POST /api/game-results/ack {up_to_id}` setzt
  `last_id = MAX(last_id, up_to_id)` per Upsert. Dadurch wirkt die Bestätigung nur
  vorwärts.
- `GET /api/game-results/pending` liefert Meldungen mit `id > last_id` und
  `created_at >= jetzt − 48 h`, je Zeile mit `scope: "own" | "club"`, gefiltert nach den
  `display`-Schaltern.
- „Eigen" wird beim Lesen bestimmt: Der Nutzer gehört zu `notify.TeamAudience` der
  Mannschaften des Spiels. Das weicht bewusst vom Event-Log ab, der die Empfängermenge
  einfriert. Das Modal ist eine aktuelle Ansicht, kein Protokoll.
- Bei wenigen Meldungen je Spieltag ist eine Audience-Abfrage je Zeile tragbar.

### D5 Zielgruppen und Versand
- „Meine Mannschaft" = `notify.TeamAudience(teamIDs der game_teams)`.
- „Alle Mannschaften" = neue Funktion `notify.ClubAudience(db, exclude []int)`: alle
  Konten minus „eigen", minus Nutzer mit `push=0 AND display=0` für
  `ergebnisse_verein`.
  - **Entschieden: alle Konten**, auch solche, deren verknüpfte Mitglieder ausgetreten
    sind. Kein Statusfilter.
  - Die Funktion verbindet keine `family_links` mit Kader-Tabellen, das Audience-Gate
    ist also nicht betroffen.
- Event-Log für „Alle Mannschaften" ist **interessenbasiert**: Wer beide Schalter
  abschaltet, steht gar nicht in der Empfängerliste. Das ist eine bewusste Ausnahme von
  „Präferenz steuert nur den Zustellkanal". Die Meldung betrifft diesen Nutzer nicht,
  sie interessiert ihn nur, oder eben nicht.
- **Platzierungen** gehen an dieselben Zielgruppen, aber nie gebündelt. Titel z. B.
  „Meister! Männer 2", Body „Platz 1 in der Bezirksliga · 30:6 Punkte", Ziel
  `/staffeln?staffel=<id>`.
- **Bündelung:** Bekommt ein Nutzer in einem Lauf mehrere Ergebnisse aus der Zielgruppe
  „Alle Mannschaften", geht **ein** Push „3 neue Ergebnisse" mit Ziel `/` raus. Eigene
  Ergebnisse gehen immer einzeln raus.
- **Versandweg:**
  - Im Cron-Job synchron `notify.Send` mit `NoEmail()`. Dafür ein Eintrag in der
    `syncNotifyAllowlist` mit Begründung „Cron-Prozess, SendAsync stirbt mit ihm".
  - In den manuellen Routen `notify.SendAsync`.
  - Gesendet wird immer erst nach dem Commit von `SaveSchedule`.
- **Text:**
  - Titel `"<TeamLongName>: 28:24"`.
  - Body `"Sieg gegen TV Musterbach (Heim) · Halbzeit 14:12"`.
  - Die Perspektive ergibt sich aus `games.is_home`.
  - Sprungziel `/termine/game/<games.id>`.

### D6 Präferenzen
- Migration `090` baut `notification_preferences` neu auf:
  - CHECK um `ergebnisse_eigene` und `ergebnisse_verein` erweitert.
  - neue Spalte `display_enabled INTEGER NOT NULL DEFAULT 1`.
- Dieselbe Migration baut `user_events` mit erweitertem CHECK neu auf (Vorbild `060`).
- `push.ValidCategories` bekommt beide Kategorien.
- Die API liefert und nimmt `display` nur für diese beiden Kategorien. Bei anderen wird
  das Feld ignoriert, damit bestehende Clients unverändert funktionieren.
- E-Mail ist für diese Kategorien nicht vorgesehen (D5: `NoEmail`).

### D7 Frontend
- Hook `useGameResults` in `AppShell`. Er fragt `pending` ab:
  - beim Mount,
  - bei `visibilitychange → visible`,
  - bei einer `message` vom Service Worker.
- `sw.ts` schickt bei jedem `push`-Ereignis `postMessage({type: 'push'})` an alle Fenster.
  Der Abruf ist billig und braucht keine Kennzeichnung im Payload, `push.SendToUsers`
  bleibt deshalb unverändert.
- Platzierungen stehen oben im Modal als eigene Karte: große Grafik (Pokal für Platz 1,
  Medaille mit „2"/„3", ab Platz 4 Holzmedaille mit der Platznummer, ohne Konfetti und
  Strahlenkranz, Modal-Titel „Saisonabschluss"; das Band trägt die Vereinsfarben
  Akzent/Ink mit weißer Kante), Hallenboden-Hintergrund mit Spielfeldlinien wie der Seitenkopf,
  Konfetti-Streifen in den Markenfarben als CSS-Animation (bei
  `prefers-reduced-motion` aus). Die Grafik ist ein Inline-SVG mit
  `var(--color-brand-*)`, keine Bilddatei, damit sie dem Instanz-Branding folgt.
- Ein Modal `GameResultsModal`:
  - Gruppen „Meine Mannschaft" und „Weitere Mannschaften", je Zeile Datumsblock,
    Mannschaft, Gegner, Endstand und Ausgang.
  - Gebaut aus `components/ui` (`Sheet`, `ListRow`, `Stamp`).
  - Schließen sendet `ack` mit der höchsten ID.
  - Ein Tipp auf eine Zeile springt zum Termin und bestätigt ebenfalls.
- Profil, Tab „Sonstiges": Gruppe „Ergebnisse" mit zwei Zeilen und je zwei Schaltern
  (`Toggle`).

### D8 Doku
- `docs/agent/domains/bwhv.md`: Den Satz „Benachrichtigung gibt es bewusst keine" auf
  Spielberichte einschränken und auf die Ergebnis-Meldung verweisen.
- `docs/agent/domains/benachrichtigungen.md`: Zielgruppen, interessenbasierter Log für
  `ergebnisse_verein`, Bündelung.
- `06-gotchas.md`: Index-Zeile anpassen.

## Risks / Trade-offs

- **Push-Menge am Wochenende:** Mit Default an bekommt jedes Konto Ergebnisse aller
  Mannschaften. Die Bündelung je Lauf begrenzt das auf einen Push je 5-Minuten-Lauf.
  Wer es nicht will, schaltet ab. Prüfen nach dem ersten Spielwochenende.
- **Mehr Abrufe beim Verband:** etwa 10–50 statt 2–8 je Staffel und Spieltag, nur bei
  eigenen offenen Begegnungen und weiter seriell mit Höflichkeitspause. Abschalter
  bleibt `BWHV_ORG_ID=0`.
- **Endstand kommt evtl. erst mit dem Bericht** (D3, offene Annahme). Dann ist die
  Verzögerung kleiner, aber nicht weg. Das Log zeigt es.
- **Kein sofortiges Modal ohne Push:** Wer Push aus hat, sieht das Modal erst beim
  nächsten Fokus oder Start der App, nicht live. Grund ist das fehlende SSE aus dem
  Cron-Prozess.
- **Ausgetretene Mitglieder** (D5, bewusst so entschieden): Ehemalige Mitglieder mit
  noch bestehendem Konto bekommen Vereinsergebnisse, bis sie abschalten oder das Konto
  gelöscht wird.
- **Rebuild von `user_events` und `notification_preferences`** während des Deploys:
  kleine Tabellen, Migration läuft vor dem Start. Kein Rückweg nötig, weil die
  Migrationen additiv sind.

**Review (Architektur, UX, Performance, Sicherheit), Stand nach den Fixes:**
- Behoben:
  - Sprungziel je Zielgruppe (Termin nur für die eigene Mannschaft).
  - Laden vor Beanspruchen, Meldungen best effort.
  - Derby wird übergangen.
  - Stille Bestätigung ausgeblendeter Meldungen.
  - Epoche und Nachlauf im Hook.
  - Ausgang als Screenreader-Text.
  - Texte.
  - Zielgruppen je Mannschaft bzw. je Lauf nur einmal.
- Bewusst offen:
  - Jeder Push (auch Chat) löst einen `/pending`-Abruf aus. Er ist billig, seit leere
    Antworten bestätigt werden.
  - SSE `game-results` geht nach einem manuellen Abruf an alle. Das ist selten und nur ein
    Abruf je Sitzung.
  - Antippen außerhalb des Modals bestätigt, wie bei jedem `Sheet`.
- Nachgezogen: Begegnungen ohne Endstand, die länger als 21 Tage (`placementAbandonDays`) zurückliegen
  (spielfrei, abgesetzt), halten eine Staffel nicht mehr offen; „letzte Begegnung" ist
  die letzte mit Endstand. Ob Handball4All solche Begegnungen im Spielplan behält, ist
  damit unerheblich.
- Gegenprüfung der Fixes (zweiter Agent), daraus nachgezogen:
  - Derbys werden schon beim Erkennen ausgeschlossen (keine offene Zeile, kein Log je Abruf).
  - Eigenes Termin-Ziel nur, wenn `auth.UserCanSeeGame` den Termin zeigt, sonst Staffel.
  - Fehler beim Beanspruchen überspringt nur diese Meldung.
  - Der Hook filtert lokal bestätigte Meldungen (Flackern nach dem Schließen).
- Sicherheit: kein Befund. Ergebnisse eigener Mannschaften sind öffentliche Verbandsdaten
  und über `/staffeln` ohnehin vereinsweit sichtbar. Ack ist gekappt und monoton.
