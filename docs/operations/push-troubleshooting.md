# Push troubleshooting

Use this when one person receives no notifications. Ask them to go through
[Notifications do not arrive](../usage/notifications.md) first. All queries below only read.

If **nobody** receives push, check that `VAPID_PUBLIC_KEY` and `VAPID_PRIVATE_KEY` are set, and
look for `push` in `journalctl -u teamwerk`.

## 1. Find the account

On the server, as root:

```bash
DB=/var/lib/teamwerk/teamwerk.db
sqlite3 -readonly -box $DB "SELECT id, can_login, closed_at FROM users WHERE email = 'max@example.org';"
```

`can_login = 0` or a value in `closed_at` explains the problem: the account is not active.

## 2. Is a device registered?

```bash
sqlite3 -readonly -box $DB "SELECT id, substr(endpoint,1,45) AS endpoint, created_at
  FROM push_subscriptions WHERE user_id = <ID>;"
```

- **No row:** no device is registered. Continue with step 4.
- **One or more rows:** continue with step 3. The start of the address shows the service, such
  as `fcm.googleapis.com` (Chrome, Android) or `web.push.apple.com` (Apple).

The server deletes a registration only when the push service reports it as gone (HTTP 404 or
410), for example after the app was removed.

## 3. Is the category switched off?

```bash
sqlite3 -readonly -box $DB "SELECT category, push_enabled FROM notification_preferences
  WHERE user_id = <ID>;"
```

No row means the default applies. `push_enabled = 0` means the person switched the category off;
it can be changed in *Mein Profil → Sonstiges*. Categories are `games`, `trainings`, `duties`,
`duty_reminders`, `carpooling`, `membership`, `chat`, `operativ`, `sonstiges`,
`ergebnisse_eigene`, `ergebnisse_verein` and `dienst_einladungen`.

## 4. Check the device

1. Notifications must be allowed for the app in the device settings.
2. On iOS, the app must be installed on the Home Screen.
3. Close and reopen the app: it registers again after sign-in. Repeat step 2; a new row should
   appear. If not, look for `[push] subscribe failed` in the browser console.

## 5. Send a test

From your computer:

```bash
make push-test-remote USER=<ID> TITLE=Test BODY=Hello URL=/
```

If a registration exists but nothing arrives, look for `push transient failure` or
`push send failed` in `journalctl -u teamwerk`. HTTP 400 or 401 points to wrong VAPID keys.
