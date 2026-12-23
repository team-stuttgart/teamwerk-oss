# Guide for administrators

*Admin* is a system role for technical support, not for running the club. How to operate
the server is described in [Operations](../operations/README.md).

## Taking on the admin role

An admin account signs in as a standard user, with only the rights of its club functions.

1. Choose *Admin-Rolle annehmen* at the bottom of the menu and enter your password.
2. A red bar shows until when the role is active: at most 12 hours, on this device only.
3. *Verlassen* ends it immediately.

Opening an admin page without the role brings up the password prompt. Taking on and leaving
the role are recorded. The vault still needs its own passphrase.

## Only administrators can

| Task | Where |
|---|---|
| change system roles | *Verwaltung → Nutzerverwaltung* |
| grant sensitive rights and set function properties | *Einstellungen → Funktionen und Rechte* |
| test as another user (*Testen als*) | *Nutzerverwaltung*, action menu |
| change the vault passphrase | *Einstellungen → Finanzen → Tresor* |
| manage all documents and moderate chat | *Dokumente*, *Nachrichten* |
| maintenance mode and password rotation | *System → Wartungsmodus* |
| activity log | *System → Aktivitätsprotokoll* |

**Test as another user** is for reproducing faults only. A banner shows it is active; end it
with *Beenden*. Its use is recorded.

**Maintenance mode** blocks changes by everyone except administrators with an active admin
role. Sign-in keeps working. If the interface is unavailable, switch it on the server:
`teamwerk maintenance on|off --db <DB_PATH>`.

**Password rotation** makes everyone choose a new password when the old one is due. The
variant *Sofort* locks all accounts until each person resets their password by email. Make
sure email delivery works first. To undo: `teamwerk password-rotation cancel --db <DB_PATH>`.

**Activity log** records changes and failed requests with time, account and route. It does
not store content, search terms or IP addresses. Entries are deleted after 90 days by
default. If someone reports an error, search for the request ID from the response header
`X-Request-ID`. Use the log to find faults, not to monitor people.
