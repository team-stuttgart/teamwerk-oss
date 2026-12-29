# Configuration

The server reads environment variables: from `/etc/teamwerk/env` on a server, from `.env`
in development. Restart after a change: `systemctl restart teamwerk`. `.env.example`
contains every key with comments.

- `JWT_SECRET` is always required, at least 32 bytes. `VIDEO_STREAM_SECRET` is required
  unless `LOG_FORMAT=text`. Without them the server does not start.
- **Use absolute paths for storage.** The relative defaults suit development only; on a
  server they resolve to `/usr/local/bin`, where the service may not write.
- A storage path outside `/var/lib/teamwerk` must also be listed in `ReadWritePaths` of the
  systemd unit. `/storage/videos` and `/storage/video-analyses` already are.

## Instance and identity

| Key | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | HTTP port behind nginx |
| `LISTEN_HOST` | empty = all interfaces | bind address; `make deploy` sets `127.0.0.1` |
| `TRUSTED_PROXIES` | loopback | peers (CIDR list) whose `X-Real-IP` header is trusted. Set it if the proxy runs on another host, otherwise the sign-in rate limit applies to the proxy as a whole |
| `BASE_URL` | `http://localhost:8080` | public address, used in links and for CORS |
| `CLUB_NAME`, `CLUB_SHORT` | `Beispielverein`, same as name | club name in the app, emails and SEPA purpose |
| `CLUB_HOMEPAGE_URL` | empty | club website |
| `SUPPORT_EMAIL` | empty | contact address |
| `INSTANCE_ASSETS_DIR` | empty | replaces logo, icons and colours without a rebuild |
| `UI_VARIANT` | empty = classic | `eckfahne` or `matchday` |
| `CHAT_E2EE` | empty = off | end-to-end encryption of direct and group chats: `prepare` registers the members' devices while messages stay readable for the server, `on` accepts only encrypted messages. nginx must allow WebAssembly. See [chat encryption](chat-encryption.md) |
| `SOURCE_URL` | public repository | source link shown in the app; set your own if you modify the code |
| `ANALYTICS_URL`, `ANALYTICS_SITE_ID` | empty, `0` | optional Matomo; without both there is no tracking |

## Data and storage

| Key | Default | Contents | In daily backup |
|---|---|---|---|
| `DB_PATH` | `./teamwerk.db` | database | yes |
| `UPLOAD_DIR` | `./storage/uploads` | photos, encrypted SEPA mandates | yes |
| `FILES_DIR` | `./storage/files` | documents | yes |
| `MEDIA_DIR` | `./storage/media` | chat images | yes |
| `BEITRAGSLAUF_DIR` | `./storage/beitragslauf-protokolle` | logs of membership fee runs | yes |
| `TRAINING_DIARY_DIR` | `./storage/training-diary` | training proofs | yes |
| `MATCH_REPORT_IMAGE_DIR` | `./storage/match-report-images` | images in draft reports | yes |
| `BWHV_REPORT_DIR` | `./storage/bwhv-reports` | match report PDFs from the association | yes |
| `VIDEO_STORAGE_DIR` | `/storage/videos` | match videos | no, large |
| `VIDEO_ANALYSIS_DIR` | `./storage/video-analyses` | analyses from TeamWERK-VideoAnalyse | no, with the videos |
| `VIDEO_ENCODER_DIR` | `./storage/video-encoder` | downloads of TeamWERK-VideoEncoder | no, reproducible |
| `SPIELWERK_DIR` | `./storage/spielwerk` | downloads of TeamWERK-VideoAnalyse (key keeps the old name) | no, reproducible |
| `AUDIT_DB_PATH` | `./audit.db` | activity log | **no, on purpose** |

| Key | Default | Meaning |
|---|---|---|
| `AUDIT_RETENTION_DAYS` | `90` | how long the activity log is kept |
| `FILES_USER_QUOTA_MB` | `2048` | document quota per uploader; `0` = unlimited |
| `VIDEO_RESERVED_BYTES` | 1 GiB | disk space that uploads must leave free |

## Email and push

| Key | Default | Meaning |
|---|---|---|
| `SMTP_HOST`, `SMTP_PORT` | `localhost`, `587` | mail server |
| `SMTP_USER`, `SMTP_PASS` | empty | credentials |
| `SMTP_FROM` | `TeamWERK <teamwerk@example.org>` | sender |
| `MAILER_DISABLED` | empty | `true` sends no email (test instances) |
| `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` | empty | web push keys, from `teamwerk gen-vapid`. Changing them invalidates all subscriptions |
| `VAPID_EMAIL` | `SUPPORT_EMAIL` | contact for push services |

## Security

| Key | Default | Meaning |
|---|---|---|
| `JWT_SECRET` | none | signs access tokens |
| `VIDEO_STREAM_SECRET` | none | signs video links |
| `HSTS_ENABLED` | off | only with a valid certificate; `make deploy` adds `true` in production if the key is missing |
| `AUTH_RATE_LIMIT_PER_MIN` | `10` | sign-in and reset requests per IP address |
| `LOGIN_MAX_FAILURES`, `LOGIN_LOCK_MINUTES` | `5`, `15` | account lock after failed attempts |
| `FORGOT_PASSWORD_COOLDOWN_SEC` | `60` | interval between reset emails |
| `PASSWORD_MIN_LENGTH` | `12` | minimum length of new passwords |
| `PASSWORD_HISTORY` | `3` | number of recent passwords that cannot be reused |
| `ADMIN_ELEVATION` | `12h` | how long the admin role lasts, `15m` to `12h` |
| `METRICS_TOKEN` | empty = off | protects `/api/metrics` |
| `LOG_FORMAT` | `json` | `text` for development |

## Integrations

| Key | Default | Meaning |
|---|---|---|
| `BWHV_ORG_ID` | `0` = off | Handball4All organisation of the regional association (Baden-Württemberg: `216`) |
| `VIDEO_ENCODE_PROFILE` | `h265-1080p` | `h264-720p` for older playback devices; affects new videos only |
| `TYPO3_IMPORT_URL`, `TYPO3_IMPORT_TOKEN` | empty = off | publish match reports to a TYPO3 website |

## Used by `make` only

| Key | Meaning |
|---|---|
| `REMOTE`, `REMOTE_DIR` | deployment target |
| `ENCODER_REPO`, `VIDEOANALYSE_REPO` | GitHub repositories (`owner/repo`) with the app releases |
| `BETA_BASE_URL`, `BETA_PORT`, `BETA_UI_VARIANT` | [second instance](maintenance.md#second-instance-beta) |
| `REMOTE_NEW`, `REMOTE_NEW_DIR`, `BASE_URL_NEW` | [moving to another server](server-migration.md) |
