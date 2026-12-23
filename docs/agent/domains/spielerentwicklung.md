# Player development

> Not imported via `@` — read before you work here: `internal/development`, Mein Team › Entwicklung, Einstellungen › Spielerentwicklung, block `spielerentwicklung`, migrations `099`/`100`/`101`, player file `/spieler/:id`, sport profile `PUT /api/members/{id}/sport-profile`.

## Gotchas

**The rater is an account, not a name (Bewertender ist ein Konto):** `development_assessments.rater_user_id` points to `users.id`, one row per round × player × rater (`UNIQUE`). The display name comes from the linked member (`raterNameSQL`); an account without a member appears as „Ohne Namen". `PUT …/assessment` writes only the caller's column and replaces its values completely; submitting neither values nor texts deletes the column. Nobody can change someone else's column, not even admins.

**Skills are frozen per round (Kompetenzen werden je Runde eingefroren):** `CreateRound` copies the non-archived skills with their order to `development_round_competencies`. Archiving, reordering or adding skills later does not change existing rounds; the **label**, however, comes live from `competencies` (renaming corrects old rounds too). Only skills of the round can be rated (otherwise 400). `competency_id` deliberately has no `ON DELETE CASCADE`: a skill in use is archived, not deleted (409 `competency_in_use`).

**Overall average = mean of the skill means (Gesamtdurchschnitt = Mittel der Kompetenzmittel):** `summarize` (`aggregate.go`) averages per skill over all raters first, then over the skills with a value. Averaging all single values would give more weight to whoever fills in more fields. The frontend calculates the same way while editing (`averagesOf`/`overallOf` in `lib/playerDevelopment.ts`).

**Access via the squad, for a player via the active season (Zugriff über den Kader):** rounds, squads and ratings check `claims.CanInKader(spielerentwicklung, …, kader_id)` in the handler (someone else's → 404, read-only → 403). A player's history and profile (`/api/members/{id}/development*`, authenticated tier) open with the club-wide right **or** through a squad of the **active** season that the player belongs to, regular or extended (`memberAccess`). Whoever has access this way sees the **whole** history, including earlier seasons and other coaches. Last season's coach loses access when the squad changes.

**Curves per skill and coach (Kurven je Kompetenz und Trainer, change `spielerentwicklung-kurven-je-trainer`):** `GET /api/members/{id}/development` also returns `rounds` (all rounds with values) and `competency_series` (per skill and round `scores` keyed by `user_id`, and `average`).
- Both are computed from the same set of values, loaded once (`competencySeries` in `aggregate.go`), and **ignore `?rater=`**. That filter affects only `series` and `observations` for old callers; the player file filters in the legend (`RaterLegend`).
- A missing value is missing in `scores`, never 0. The skill average is the same as in matrix and skill profile (`TestMemberDevelopment_KompetenzverlaufJeBewertendem`). Archived skills come last with `archived: true`.
- Line colours come from `raterStyle` (`lib/playerDevelopment.ts`, only `--color-brand-*`, dashed from the third rater on). `series` remains for the trend in the overview.
- `CompetencySheet` loads history and notes from the rating matrix itself; whoever may see the round but not the player's history gets a notice there.

**Only the club-wide write right maintains the skill profile (Kompetenzprofil pflegt nur vereinsweites Schreibrecht):** router `RequireClubPermission(spielerentwicklung, write)`; a coach with the block only in the squad gets 403. The block is sensitive from `read` on (only admins grant it), because it concerns assessments mostly of minors.

**The round shows the current squad (Rundenansicht zeigt den aktuellen Kader):** regular plus extended squad at the time of the request, without people who have left. Ratings of a player who left the squad are kept and appear in their history but not in the round; `GET/PUT …/players/{memberId}` answers 404 for them. Practice groups (`kind='practice'`) have no rounds (409 `practice_group`, only after the permission check).

**No deletion period for ratings and profile (Keine Löschfrist für Bewertungen und Profil):** they are bound to the member with `ON DELETE CASCADE`. There is no automatic deletion yet, and closing an account (`internal/auth/close.go`) does not touch these tables.

**Notes are deleted after 12 months (Notizen löschen sich nach 12 Monaten):** `development_notes` (migration `100`) are a memory aid until the next round. `development.SchedulerJob` deletes notes with `noted_on` older than `NoteRetentionMonths` (12). A note belongs to a squad (`kader_id`, checked with `CanInKader(…, write)`); an event is optional, must belong to the squad and sets `noted_on`. Only the author may change or delete it, not even admins. A skill used in a note counts as in use (409 on deletion).

**Context of the matrix without other packages (Kontext der Matrix ohne fremde Packages):** `GET /api/development-rounds/{id}/players/{memberId}/context` counts training (anchor `kader_id`, only `attendance_tracked`), games and goals (only with a linked BWHV player, otherwise `games: null`), diary and notes with SQL in `internal/development`; the arch test forbids importing `attendance`/`gamestats`/`trainingdiary`. Period: from the squad's last **completed** round before it (otherwise the start of the season) until today, or until `held_on` of a completed round. Likewise, `internal/dashboard` reads open rounds directly with SQL.

**Goals at training (Ziele am Training):** `GET /api/training-sessions/{id}/development-goals` returns only players who come: those present if attendance is recorded, otherwise those who accepted, including the default response (`rsvp_default_players`/`_extended`). Without read access in the session's squad: 404.

**The player file bundles only what is readable anyway (Spielerakte bündelt nur, was ohnehin lesbar ist):** `/spieler/:id` opens only if `GET /api/members/{id}/development` returns 200 (players and parents: „Kein Zugriff"). The tabs for attendance, statistics and diary appear only if their own endpoint answers; the overview uses only these responses. There is no aggregate API and no new right.

**No page of its own (Keine eigene Seite, change `spielerentwicklung-integriert`):** rounds live in the tab **Entwicklung** of Mein Team (`TeamDevelopmentTab` + `RoundManager`).
- Deep link `/mein-team?team=<teamId>&tab=entwicklung&runde=<id>`. `/spielerentwicklung` redirects to `/mein-team` and keeps the query string (`?kader=` is mapped to the team via `team_id`); `/spielerentwicklung/spieler/:id` redirects to `?tab=entwicklung` of the player file.
- The capability `player_development_overview` (club-wide read) adds the section **Weitere Mannschaften** in Mein Team: squads from `GET /api/player-development/kader` whose `team_id` is not in `/teams/my`, only with the development part (never practice groups).
- Skills are maintained under Einstellungen › Spielerentwicklung. The player file is behind `CapRoute cap="player_development_read"`.

**Positions and throwing hand belong to the member, not the development profile (Positionen und Wurfhand gehören dem Mitglied):** `members.positions` (JSON list, order = rank, first = main position, no maximum, no duplicates) and `members.throwing_hand` (migration `101`).
- The catalogue is only in `internal/members/positions.go` (`GET /api/members/positions`), in the frontend `usePositionCatalog`.
- The only write path is `PUT /api/members/{id}/sport-profile`: `mitglieder: write` club-wide or `kader: write` in a squad of the member's active season. Someone else's member 404, visible without the right 403, unknown or duplicate position 400. `PUT …/development-profile` rejects `positions`/`throwing_hand` with 400.
- One editor everywhere: `SportProfileEditor`. The member import maps abbreviations and old names with `ParsePositionList` and drops unknown ones; the migration kept unknown ones (the editor marks them, saving drops them).
