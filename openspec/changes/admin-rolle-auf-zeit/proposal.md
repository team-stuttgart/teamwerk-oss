# Proposal: Admin-Rolle nur auf Zeit

## Why

Wer heute `users.role = 'admin'` trägt, hat nach jeder Anmeldung sofort Vollzugriff, solange die Sitzung lebt, auf jedem Gerät. Ein liegengelassenes Handy oder ein gestohlenes Refresh-Cookie öffnet damit Nutzerverwaltung, Rechte, Impersonation und Systemeinstellungen. Gleichzeitig arbeiten Admins im Alltag fast immer in einer Vereinsfunktion (Trainer, Vorstand) und brauchen die Admin-Rechte nur selten.

## What Changes

- **BREAKING (Verhalten):** Jede Anmeldung, auch die eines Admins, liefert ein Token mit `role = standard`. Die Rechte ergeben sich wie bei allen anderen aus den Vereinsfunktionen. `users.role = 'admin'` bedeutet künftig nur noch: *darf* die Admin-Rolle annehmen.
- Neu: **Admin-Rolle annehmen** mit erneuter Passworteingabe (`POST /api/auth/admin-role`). Die Rolle gilt höchstens 12 Stunden (`ADMIN_ELEVATION`, Default `12h`, erlaubt `15m`–`12h`) ab Passworteingabe und nur in der aktuellen Anmeldung (Refresh-Session). Danach ist man wieder Standard; Verlängern geht nur mit erneutem Passwort.
- Neu: **Admin-Rolle verlassen** (`DELETE /api/auth/admin-role`) beendet sie vorzeitig.
- `GET /api/me` liefert `admin_role` (`available`, `until`).
- Admin-Routen antworten Admins ohne aktive Rolle mit HTTP 403 und Code `admin_role_required`; das Frontend bietet dann direkt die Passwortabfrage an.
- Oberfläche: Eintrag „Admin-Rolle annehmen“ im Kontoblock unten in der Seitenleiste (über „Abmelden“; auf dem Handy im aufgeklappten Menü), Passwort-Modal, roter Balken „Admin-Rolle aktiv bis HH:MM“ mit „Verlassen“.
- Annehmen und Verlassen stehen im Event-Log (Kategorie `admin`) und im Aktivitätsprotokoll; der SSE-Kanal nutzt dieselbe aktive Rolle.
- Wartungsmodus-Ausnahme und Impersonation gelten nur mit aktiver Admin-Rolle (folgt aus dem Token, kein eigener Code).
- Der Bankdaten-Tresor bleibt getrennt: die Admin-Rolle entsperrt ihn nicht.

## Capabilities

### New Capabilities
- `admin-elevation`: Annehmen, Dauer, Bindung an die Anmeldung, Verlassen und Anzeige der zeitlich begrenzten Admin-Rolle.

### Modified Capabilities
- `auth`: Login und Refresh stellen die *aktive* Rolle ins Token statt `users.role`; `RequireRole("admin")` antwortet Admins ohne aktive Rolle mit `admin_role_required`.

## Impact

- **Backend:** `internal/auth` (Login, Refresh, Token-Claims, `RequireRole`, `CookieMiddleware`, `GetMe`, neue Handler), `internal/config` (`ADMIN_ELEVATION`), `internal/app/router.go` (zwei Routen), Migration `102` (`refresh_tokens.admin_until`).
- **Frontend:** `AuthContext` (Rolle annehmen/verlassen, Ablauf-Timer), `AppShell` (Kontoblock, Balken), neues Modal, `lib/api.ts` (403 `admin_role_required`), `lib/errors.ts`.
- **E2E:** `loginAsAdmin` nimmt die Admin-Rolle über die Oberfläche an.
- **Betrieb:** `.env.example` (`ADMIN_ELEVATION`), Benutzerhandbuch-Hinweis. Kein zusätzlicher Speicherbedarf, keine neuen Dienste.
- **Rechte-Modell:** System-Rolle bleibt zweiwertig (`admin`/`standard`); Vereinsfunktionen unverändert.

## Test-Anforderungen

| Route / Fall | Test | Erwartet |
|---|---|---|
| `POST /api/auth/login` als Admin | `TestLogin_AdminStartetAlsStandard` | 200, Token `role=standard`, `can_admin=true` |
| `POST /api/auth/admin-role` richtiges Passwort | `TestAdminRole_Annehmen` | 200, Token `role=admin`, `adm` gesetzt |
| `POST /api/auth/admin-role` falsches Passwort | `TestAdminRole_FalschesPasswort` | 401, `admin_until` bleibt NULL |
| `POST /api/auth/admin-role` als Nicht-Admin | `TestAdminRole_KeinAdmin` | 403 |
| `POST /api/auth/admin-role` ohne Refresh-Cookie | `TestAdminRole_OhneSession` | 401 |
| `DELETE /api/auth/admin-role` | `TestAdminRole_Verlassen` | 200, Token `role=standard`, `admin_until` NULL |
| `POST /api/auth/refresh` nach Ablauf | `TestRefresh_AdminRolleAbgelaufen` | Token `role=standard` |
| `POST /api/auth/refresh` vor Ablauf | `TestRefresh_AdminRolleBleibtOhneVerlaengerung` | `role=admin`, `admin_until` unverändert |
| andere Anmeldung desselben Admins | `TestAdminRole_NurDieseSession` | zweite Session bleibt `standard` |
| Admin-Route ohne aktive Rolle | `TestRequireRole_AdminRoleRequired` | 403 `admin_role_required` |
| `GET /api/me` | `TestGetMe_AdminRole` | `admin_role.available`, `until` |

**Invariante:** Ein Access-Token trägt `role = admin` nur, wenn `users.role = 'admin'` **und** die vorgelegte Refresh-Session eine `admin_until` in der Zukunft hat, und es läuft spätestens zu dieser Zeit ab.
