# Guide for coaches

Applies to the club functions *Trainer* (coach) and *Sportliche Leitung* (sporting
director). A coach's rights cover the squads the coach is assigned to; the sporting
director's cover all teams. This is the default setup, which a club can change (see
[Roles and permissions](permissions.md)).

Coaches do **not** manage member records, accounts, invitations, membership requests or
change requests. The board does that.

## Events

Open *Spielbetrieb → Kalender* and choose the plus sign on a day.

| To … | Do this |
|---|---|
| plan training | *Einzeltraining* (single) or *Trainingsserie* (series with weekday and validity period) |
| plan a match or other event | *Heimspiel*, *Auswärtsspiel* or *Sonstiges Event*; a duty template can create the duties at the same time |
| change an event | open it → pencil. For a series, choose the scope: this event, this and following, or all |
| delete an event | open it → bin. You can give a reason, which appears in the notification |
| leave a note for participants | open it → *Hinweis* |

Deleting a match also deletes its duties. Only people with the matching right (by
default the board) can delete without notifying anyone.

**Friendly matches:** tick *Trainingsspiel*. The match works as usual but counts in no
statistics. It can use the built-in scoreboard, which is run by whoever has a duty
marked as operating the scoreboard; coaches can step in. One person at a time operates
it, everyone else sees the score live. The day after the match it is read-only.

### Who is notified

New, changed and cancelled events, notes and the reminders 24 and 3 hours before go to
the regular squad, the extended squad, the parents of both, and the squad's coaches,
including whoever made the change.

## Attendance

Open a past event in *Termine* and tick *Anwesend* per person. Every tick is saved
immediately. *Spielbetrieb → Anwesenheit* shows the statistics and lists events whose
attendance is still missing.

**Signing a player off a series:** for players who cannot attend a series for a long
time, open one of its sessions, use the action menu next to the player and choose
*Dauerhaft abmelden*. Affected sessions leave the player's statistics entirely, unlike
an absence, which counts as excused. *Wieder anmelden* reverses it.

## Line-up

Open the match in *Termine* and tick the column *Aufstellung*. Things to know:

- Everyone who sees the match sees the line-up, including parents.
- Players you add or remove are notified, together with their parents.
- The first tick turns everyone else from *Aufstellung offen* to *nicht aufgestellt*.
  Enter the line-up in one go.
- An empty line-up always means "not entered yet".
- Calendar subscriptions show the status with a delay of about an hour.

## Squads

*Verwaltung → Kader* holds each team's squad **per season** in three lists:

| List | Who | Effect |
|---|---|---|
| *Stammkader* | regular players | matches, duties, statistics |
| *Erweiterter Kader* | regular helpers | sees events and videos, responds, joins chat groups, is notified. No duty target |
| *Trainer* | coaches | management rights for this team |

Coaches maintain the lists of their own squads. Creating teams, copying them from the
previous season and *Auto-Assign* need a club-wide right (by default the sporting
director or the board).

**New season:** copying takes over **only the regular squad**. Enter the extended squad
and the coaches again. Until then they do not see the new season's events and are not
notified.

Keep the extended squad up to date. Anyone on the list is notified about every event of
the team; anyone missing hears nothing. The app suggests every current member, regardless
of age group or gender: the choice is yours. One person can be in several squads.

**Practice groups** (*Verwaltung → Übungsgruppen*) are for groups that train across teams.
They have training and attendance, but no matches, duties or team fund.

## Duties

Open the match in the calendar → clipboard icon *Dienste*.

- *+ Dienst hinzufügen* adds a duty: type, time, number of people, optional target group.
- Changing the date or time of a match recalculates duties that came from a template. A
  summary appears afterwards. Check it: people who had signed up may be affected.
- Duties can be confirmed as done or settled by a cash payment.

New duties are announced to the regular squad and its parents only.

## Team administration

*Mein Team → Verwalten* contains the task list, the fines catalogue, and the
appointment of a fines officer (*Strafenwart*) and fund keeper (*Kassenwart*). These are
appointments within one team and give no rights elsewhere.

## Player development

With the right *Spielerentwicklung*, coaches rate their players in rounds, from 1 (needs
development) to 10 (very strong) per skill.

- *Mein Team → Entwicklung → Neue Runde* starts a round. It fixes the club's current list
  of skills, so later changes do not alter old rounds.
- Each coach fills in only their own column. The average and the other coaches' ratings
  appear next to it.
- Between rounds, add short notes to players at an event. Notes are deleted automatically
  after 12 months.
- The player file (icon next to the name) brings together attendance, statistics, diary
  and development, limited to what you may see anyway.

Ratings and notes are visible to staff only, not to players or parents. Write them so that
you could show them to the person concerned: people have a legal right of access to their
data.

## Videos and match analysis

Upload videos with TeamWERK-VideoEncoder and analyse them with TeamWERK-VideoAnalyse. See
[Desktop apps](apps.md).
