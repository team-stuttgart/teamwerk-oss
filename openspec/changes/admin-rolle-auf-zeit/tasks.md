## 1. Datenbank und Konfiguration

- [x] 1.1 Migration `102_admin_rolle_auf_zeit` (up/down): `refresh_tokens.admin_until DATETIME NULL`
- [x] 1.2 `ADMIN_ELEVATION` in `internal/config` (Default 12h, geklemmt 15m–12h, Warnung) + Test; `.env.example`

## 2. Token und Anmeldung

- [x] 2.1 Claims `can_admin` und `adm`; `issueAccessToken` mit aktiver Rolle, `exp = min(15 min, admin_until)`; `loadJWTExtras` rechnet `Grant.Admin` aus der aktiven Rolle
- [x] 2.2 Login stellt immer `standard` aus (`can_admin` bei `users.role='admin'`); Refresh übernimmt `admin_until` in die rotierte Zeile und setzt die Rolle danach; Tests `TestLogin_AdminStartetAlsStandard`, `TestRefresh_AdminRolleAbgelaufen`, `TestRefresh_AdminRolleBleibtOhneVerlaengerung`, `TestAdminRole_NurDieseSession`
- [x] 2.3 `CookieMiddleware` (SSE) nutzt die aktive Rolle der Sitzung + Test

## 3. Routen

- [ ] 3.1 `POST /api/auth/admin-role` (Passwort, Sperre, Fehlversuche, Impersonation 403, Event-Log, Broadcast) + Tests Happy-Path/401/403/429/ohne Sitzung
- [ ] 3.2 `DELETE /api/auth/admin-role` + Tests; Router-Eintrag beider Routen, Tier-Matrix/Broadcast-Gate/Objektmatrix grün
- [ ] 3.3 `RequireRole`: 403 `admin_role_required` für Konten mit `can_admin` ohne aktive Rolle + Test; Code in `httpx`-Konstanten bzw. Domänen-Literal
- [ ] 3.4 `GET /api/me` liefert `admin_role {available, until}` + Test

## 4. Frontend

- [ ] 4.1 `AuthContext`: `canAdmin`/`adminUntil` aus dem Token, `takeAdminRole`, `leaveAdminRole`, Ablauf-Timer, `/me`-Nachladen bei Rollenwechsel; `lib/api.ts` Handler für `admin_role_required`; `lib/errors.ts` Texte; Vitest
- [ ] 4.2 `AdminRoleDialog` (Passwort, Dauer, Protokoll-Hinweis, Fehlertexte 401/429) + Vitest
- [ ] 4.3 `AppShell`: Eintrag im Kontoblock (annehmen bzw. „Admin aktiv bis“ + verlassen), roter Balken mit Endzeit und „Verlassen“ + Vitest

## 5. E2E, Doku, Abschluss

- [ ] 5.1 E2E: `loginAsAdmin` nimmt die Admin-Rolle über die Oberfläche an; Test für Annehmen/Verlassen
- [ ] 5.2 Doku: `docs/agent` (Gotcha „Admin-Rolle auf Zeit“), Benutzerhandbuch-Abschnitt, `10-deployment.md`-Schlüssel
- [ ] 5.3 Volles Gate (`go test ./...`, `golangci-lint`, `pnpm -C web build/test/lint`, `openspec validate`)
