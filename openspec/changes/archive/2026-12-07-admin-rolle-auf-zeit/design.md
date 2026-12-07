# Design: Admin-Rolle nur auf Zeit

## Context

Heute schreiben Login und Refresh `users.role` unverändert in den JWT-Claim `role`, und `rights.Effective` setzt `Grant.Admin` aus derselben Spalte. Rund 50 Stellen im Go-Code und einige im Frontend prüfen `Role == "admin"` bzw. `role === 'admin'`, dazu `RequireRole("admin")` im Router, die Wartungsmodus-Ausnahme und `rights.FromParts(c.Role == RoleAdmin, …)`. Das Refresh-Token (2 Tage, rotierend, Tabelle `refresh_tokens`) ist die einzige serverseitige Sitzung.

Vorbild ist vboard (`backend/internal/auth/admin.go`): Admins starten mit Nutzerrechten und schalten zeitlich begrenzt um; dort ohne Passwort über ein signiertes Cookie.

## Goals / Non-Goals

**Goals:**
- Admin-Rechte nur nach bewusstem Annehmen mit Passwort, höchstens 12 h, nur in dieser Anmeldung.
- Kein Umbau der bestehenden Admin-Prüfungen.
- Widerrufbar auf dem Server (Abmelden, Sitzungsende, Reuse-Erkennung beenden die Rolle mit).

**Non-Goals:**
- Zeitliche Begrenzung sensibler Vereinsfunktions-Blöcke (z. B. `finanzen: write`).
- Zweiter Faktor, Passkeys.
- Kopplung an den Tresor.

## Decisions

### 1. Claim `role` trägt die aktive Rolle
Login setzt immer `standard`. Refresh setzt `admin` nur, wenn `users.role = 'admin'` und `refresh_tokens.admin_until > now`. Alle bestehenden Prüfungen bleiben dadurch korrekt. `Grant.Admin` folgt der aktiven Rolle: `loadJWTExtras` bekommt die aktive Rolle und überschreibt `grant` mit `rights.AdminGrant()` bzw. rechnet ohne Admin (`rights.Combine(false, …)`), statt `rights.Effective` die DB-Spalte lesen zu lassen. *Alternative:* neuer Claim `admin_active` und alle Prüfstellen umstellen, verworfen (50 Stellen, Rückfallrisiko).

Zusätzliche Claims: `can_admin` (bool, Konto darf annehmen) und `adm` (Unix-Sekunden der Endzeit, nur bei aktiver Rolle). Das Frontend liest beide aus dem Token; `/api/me` liefert sie zusätzlich als `admin_role`.

### 2. Frist an der Refresh-Sitzung (`refresh_tokens.admin_until`)
Migration `102` ergänzt `admin_until DATETIME NULL`. Die Refresh-Rotation übernimmt den Wert in die neue Zeile, ändert ihn nie. Logout und Reuse-Erkennung löschen die Zeile und damit die Rolle. *Alternative:* signiertes Cookie wie vboard, verworfen: nicht widerrufbar, und TeamWERK hat mit `refresh_tokens` bereits eine Sitzung in der DB.

`admin_until` wird als `time.Time` (UTC) gespeichert und mit Go-Zeit verglichen, nicht mit SQLite-`datetime('now')`, um Formatfallen zu vermeiden.

### 3. Access-Token läuft spätestens zur Endzeit ab
`exp = min(now + 15 min, admin_until)`. So ist man nach Ablauf höchstens bis zum nächsten Refresh-Versuch des Frontends Admin, nicht weitere 15 Minuten.

### 4. Annehmen: `POST /api/auth/admin-role`
Im Authenticated-Tier (Access-Token nötig, `ImpersonatedBy == nil`, sonst 403). Liest das Refresh-Cookie, prüft `user_id == claims.UserID` und Ablauf (sonst 401), prüft `users.role = 'admin'` (sonst 403), Kontosperre (429), Passwort mit bcrypt; Fehlversuch zählt über `registerFailedLogin`. Erfolg: `admin_until = now + ADMIN_ELEVATION` an dieser Zeile, neues Access-Token, Event-Log `admin`, `BroadcastToUsers(permissions-changed)` an das Konto. Antwort `{access_token, admin_until}`. Die IP-Drosselung der Auth-Routen (`AUTH_RATE_LIMIT_PER_MIN`) gilt mit, weil die Route unter `/api/auth/` liegt; sie wird im Router in dieselbe Gruppe gehängt.

Passwort-Rotation: Ein Token mit Pflichtwechsel lässt die Middleware ohnehin nur `/api/profile/password` und `/api/me` durch; Annehmen ist damit erst nach dem Wechsel möglich (keine Sonderbehandlung).

### 5. Verlassen: `DELETE /api/auth/admin-role`
Setzt `admin_until = NULL` an der Sitzung des Cookies, stellt ein Token mit `standard` aus. Ohne Cookie: 401. Event-Log, Broadcast wie oben.

### 6. `RequireRole` meldet `admin_role_required`
Fehlt die Rolle und erlaubt der Guard `admin`, und trägt das Token `can_admin`, antwortet die Middleware mit 403 `{"error":"admin_role_required"}` (über `httpx`-Format). Das Frontend fängt den Code im Axios-Interceptor ab und öffnet den Dialog.

### 7. SSE-Kanal (`CookieMiddleware`)
Liest die Rolle bisher aus `users.role`. Künftig `admin` nur bei `admin_until > now` der Sitzung; sonst `standard`. Damit bekommt ein nicht erhöhter Admin keine Admin-Zielgruppen-Events.

### 8. Konfiguration `ADMIN_ELEVATION`
`time.ParseDuration`, Default `12h`, außerhalb `15m`–`12h` auf die Grenze geklemmt mit `slog.Warn`. Kein „off“: Tests nutzen Tokens mit `role=admin` direkt (`testutil.Token`), E2E nimmt die Rolle über die Oberfläche an.

### 9. Frontend
- `AuthContext`: `user.canAdmin`, `user.adminUntil` aus dem Token; `takeAdminRole(password)`, `leaveAdminRole()`; Timer auf `adminUntil` ruft `refreshAccessToken()` und lädt `/me` neu (Capabilities/Nav ändern sich). Das `/me`-Nachladen hängt bisher an `user.id`; es wird zusätzlich an `user.role` gehängt.
- Dialog `AdminRoleDialog` (Komponenten aus `components/ui` bzw. `MODAL`/`BTN_*`), öffnet über einen kleinen Kontext-Zustand (`requestAdminRole()`), auch aus dem Interceptor (`setAdminRoleRequiredHandler` analog `setPasswordChangeRequiredHandler`).
- `AppShell`: Eintrag im Kontoblock (`ShieldCheck`/`ShieldOff` aus lucide), Balken `bg-brand-danger text-white` unter dem Impersonations-Banner mit Endzeit und „Verlassen“.
- Navigation kommt schon aus `/me` (`policy.NavFor` mit aktiver Rolle) → Admin-Menüpunkte verschwinden ohne Zusatzcode.

## Risks / Trade-offs

- **Admin ohne Mitglied/Funktion sieht nach Login fast nichts** → Der Eintrag „Admin-Rolle annehmen“ steht im Menü; auf Admin-Seiten per Link öffnet der 403-Pfad den Dialog.
- **Benachrichtigungen an „alle Admins“** (`SELECT id FROM users WHERE role='admin'`, z. B. Beitrittsanträge) laufen weiter über `users.role`. Das ist gewollt: zugestellt wird an die Person, die Bearbeitung verlangt dann die Rolle.
- **Laufende Sitzungen beim Ausrollen**: Bestehende Access-Tokens mit `role=admin` gelten bis zu 15 Minuten weiter; der nächste Refresh liefert `standard` (Migration setzt `admin_until` NULL).
- **E2E-Laufzeit** steigt minimal durch den Dialog in `loginAsAdmin`.

## Migration Plan

Migration `102_admin_rolle_auf_zeit` (`ALTER TABLE refresh_tokens ADD COLUMN admin_until DATETIME`), Down entfernt die Spalte. Rollback: Vorgänger-Binary ignoriert die Spalte.
