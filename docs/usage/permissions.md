# Roles and permissions

What someone may do depends on three things:

1. **System role:** `standard` for everyone, or `admin` for technical administration. The admin
   role has to be [taken on with a password](admin.md#taking-on-the-admin-role) and ends after
   12 hours at most.
2. **Club functions**, such as coach or treasurer. Each function grants rights in *blocks*. A
   person can hold several functions; the rights add up.
3. **Relationships:** your own member record, your children, your teams.

Clubs can change functions and rights in *Einstellungen → Funktionen und Rechte*. This page
describes the initial setup.

## Everyone

Sees the events of their own teams, duties, rides, chat, permitted documents, videos of their
teams and divisions; edits their own profile; responds to events. Parents can do the same for
their children. Parenthood is a relationship set by the board, not a club function.

## Levels

- **–** no access. The area is hidden.
- **R** read.
- **W** read and write.

A function applies to the **whole club** or to **teams**. A team function has effect only in the
squads to which the person is assigned with it.

## Initial setup

| Block | Coach (team) | Sporting director | Board | Treasurer | Media |
|---|---|---|---|---|---|
| *Mitglieder* – member records | – | – | W | R | – |
| *Nutzer* – accounts, invitations | – | – | W | – | – |
| *Finanzen* – bank details, fees, vault | – | – | W | W | – |
| *Vereinsdaten* – seasons, venues, club settings | – | R | W | R | – |
| *Spielbetrieb* – matches and events | W | W | W | – | – |
| *Spielplan-Import* – fixture import | – | – | W | – | – |
| *Kader* – squads and practice groups | W | W | W | – | – |
| *Training* – sessions, attendance, diary | W | W | R | – | – |
| *Dienste* – duties at events | W | W | W | – | – |
| *Dienst-Verwaltung* – duty types and templates | – | – | W | – | – |
| *Dienst-Massenlauf* – bulk regeneration | – | – | W | – | – |
| *Spielberichte* – review match reports | – | – | W | – | W |
| *Videos* | W | W | W | – | – |
| *Dokumente* – manage all documents | – | – | W | – | – |
| *Mitteilungen* – send announcements | W | W | W | – | – |
| *Chat-Gruppen* – club-wide chat groups | – | W | W | – | – |
| *Termine still löschen* – delete without notifying | – | – | W | – | – |
| *Konten schließen* – close accounts | – | – | W | – | – |
| *Kinderschutz* – safeguarding records | – | – | W | – | – |
| *Spielerentwicklung* – player development | W | W | – | – | – |

*Spieler* (player) and *Vorstand Beisitzer* (associate board member) grant no blocks. The
associate board member belongs to the leadership group, which matters for chat groups and as a
target group.

Blocks that can only be granted with **W** act as a switch: *Nutzer*, *Spielplan-Import*,
*Dienst-Verwaltung*, *Dienst-Massenlauf*, *Spielberichte*, *Dokumente*, *Mitteilungen*,
*Chat-Gruppen*, *Termine still löschen* and *Konten schließen*.

A team function can grant only these blocks: *Mitglieder*, *Spielbetrieb*, *Kader*, *Training*,
*Dienste*, *Videos*, *Mitteilungen* and *Spielerentwicklung*.

## Changing functions

Administrators may change everything. Holders of the board function may create and edit
functions, with limits:

- They cannot edit a function they hold themselves.
- They cannot grant or remove **sensitive** rights: *Finanzen*, *Nutzer*, *Kinderschutz* and
  *Spielerentwicklung* at any level, *Mitglieder* and *Konten schließen* with W.
- They cannot change **properties**, such as whether a function applies to teams, may be held
  by people outside the club, counts as player, belongs to the leadership group, or requires
  safeguarding records.

*Spieler* and *Trainer* are system functions and cannot be deleted. A function that is no longer
needed is archived.

Before saving, a preview lists who gains or loses rights. Changes take effect within 15 minutes
at the latest, usually immediately.

## Documents

Folders have their own permissions, for a person, a team, a club function or a role. Whoever
creates a folder keeps access to it.

## Team appointments

*Strafenwart* (fines officer) and *Kassenwart* (fund keeper) are appointed by the coach in *Mein
Team* and may edit only the fines or fund of that one team.
