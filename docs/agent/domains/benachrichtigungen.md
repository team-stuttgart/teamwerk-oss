# Notifications: event log, recipients, cancellations, responses, results

> Not imported via `@` — read before you work here: `internal/notify`, `internal/eventlog`, `internal/push`, delete routes with `{reason, silent}`, RSVP upserts, new push occasions.

## Gotchas

**Event log (Event-Log, `user_events`):** push can get lost in six places (preference off, no VAPID key, no subscription, HTTP 410, transport error and above all `TTL=3600`: a device that is offline for an evening loses the message for good). `internal/eventlog` (foundation) catches this.
- `notify.Send` calls `eventlog.Record` as its **first** step after the empty guard, **before** both preference filters. `notification_preferences` thus controls only the channel, never visibility in the log.
- **Recipients are frozen when written:** `ListForUser` never filters by the current squad or function. Whoever leaves the team keeps their rows until retention; newcomers see nothing retroactively. An audience that is too wide is therefore a misdirected message that can be read for days.
- `GET /api/dashboard` returns the 30 latest rows and sets `seen_at` **only on the IDs actually delivered** (`eventlog.MarkSeen`, `WHERE id IN (…) AND seen_at IS NULL`). An `UPDATE … WHERE user_id=?` would also mark unseen rows beyond the cap.
- **Retention** runs in the scheduler: seen rows are deleted 3 days after `seen_at`, unseen ones only after a **90-day cap** on `created_at` (protection against unlimited growth from accounts that never sign in again).
- `user_events.category` has a `CHECK` **without** `chat`: chat and announcements use `push.SendToUserWithBadge` (own channel, own unread counter, own app badge) and never touch `notify.Send`. `internal/arch/pushfanout_test.go` enforces this.
- Deliberately no foreign key to domain objects (no `ref_type`/`ref_id`): the message is frozen, and the objects often no longer exist. `url` may lead nowhere.

**Recipients of an event message (Empfängermenge einer Terminmeldung, `notify.TeamAudience`):** **one** function answers who is notified about a team event. `notify.TeamAudience(db, teamIDs...)` = regular squad (`kader_members`) **and** extended squad (`kader_extended_members`), each **with parents** via `family_links`, plus the squad's **coaches** (`kader_trainers`), for the **active** season.
- Coaches have **no** parent branch: a `family_link` to a young coach must not send their mother the team's programme.
- It serves games (`internal/games`), training (`internal/trainings`), the 24 h/3 h reminders and the debounced event notes (`internal/scheduler`).
- `internal/arch/audience_test.go` enforces it: a function returning `[]int` that joins `family_links` with a squad table is an error outside `internal/notify`, unless it is justified in `audienceAllowlist`. The return type is the key part of the heuristic; visibility checks query the same tables but return `bool` or team IDs.
- **Three justified exceptions:** `duties.eligibleDutyRecipients` (duties follow the regular squad), `carpooling.kaderRecipients` (only parents + coaches, without the person asking: "who can drive?"), `videos.pushRecipients` (uploader + everyone who may see the video through the team, bound to the season **of the video**; see `video.md`).
- The signature deliberately has no `error`: a failed notification must never undo the mutation. A query error is logged with `slog.Error`.
- **The person who triggered it is not filtered out:** they receive their own message as confirmation and proof of the wording.

**Cancellation notices (Absage-Benachrichtigungen):** the four delete routes (`DELETE /api/games/{id}`, `/api/training-sessions/{id}`, `/api/training-series/{id}`, `/api/duty-slots/{id}`) accept an **optional** JSON body `{reason, silent}`.
1. **An empty `url` is not neutral in the service worker.** Messages about deleted events are sent with `url: ""`. `web/src/sw.ts` catches only `null`/`undefined` with `?? '/'`, and `client.navigate("")` would reload the open page. `resolveClickTarget` therefore distinguishes "no target" (focus only) from "target" (focus + navigate). Duty messages keep `/dienste`.
2. **`silent` has its own capability** `suppress_event_notification` (`policy.CanSuppressEventNotification`, block `termine_still`), narrower than the right to delete. `silent: true` without it is **ignored, not answered with 403**: the deletion is allowed, and notifying is the safe default. `silent` **never** suppresses the `Broadcast`. In the frontend, the checkbox must not depend on `manage_trainings`.
3. **The reason lives only in the message text in the event log**, for the duration of the retention. `TestDeleteGame_GrundStehtImEventLog` scans the DB: `user_events` is the only permitted place. There is no `games.status='cancelled'`; deletion really deletes. `silent: true` suppresses `notify.Send` completely and thus the log row too.
- Texts are built only by `notify.CancellationBody`; `when` carries its own preposition („am 14.09.2026" / „ab 01.09.2026"), so that single events and series share the helper.

**Coach notice when a response changes (Trainer-Meldung bei Umentscheidung, `notify.SendRSVPChange`):** if an **existing** response to a game or training session changes (by the player, a parent or staff) within `0 < start − now ≤ 7×24 h` (`notify.RSVPChangeWindow`), the squad's coaches are notified.
1. **The previous status comes from the absence-lock lookup** (`SELECT absence_id, status …` before the upsert). Afterwards, a change can no longer be told from a first response.
2. **Category `operativ`** (profile switch „Vereinsaufgaben"), not `games`/`trainings`: whoever mutes team messages should still receive this planning information.
3. **Unlike `TeamAudience`, the person who triggered it is filtered out.** Recipients are `kader_trainers` of the squads in the season **of the event** (games via `game_teams`, training via `training_sessions.kader_id`, so including practice groups). A squad coach's own response triggers nothing.
- **Absences** (`internal/absences`) that set responses to `declined` automatically deliberately do **not** go through here: they often affect many events and would need a bundled message.

**Result notifications (Ergebnis-Meldungen, `ergebnisse_eigene`, `ergebnisse_verein`):** two categories, each with a push and a **display** switch (`notification_preferences.display_enabled`, only for these two; a PUT without `display` leaves it unchanged).
1. **Two disjoint audiences:** „Meine Mannschaft" is `notify.TeamAudience` of the game's teams (takes precedence), „Alle Mannschaften" is `notify.ClubAudience` = all accounts able to sign in, without these.
2. **`ClubAudience` is based on interest:** whoever turns off push **and** display for `ergebnisse_verein` is not a recipient and gets no `user_events` row. This is the deliberate exception to "preferences control only the channel". For the own team, the rule applies unchanged. Accounts of members who have left stay in.
3. **Bundling:** several club results of one run go out as **one** message per user; rankings and own results always individually. Never by email (`NoEmail`).
