# Deployment: what a code change must consider

How to set up, configure and run an instance is described in [`docs/operations/`](../operations/README.md). This chapter lists only what developers must keep in mind. Values of a real instance (hosts, providers, backup targets, monitoring) are **never** in this repo but in the operator's own.

**Runtime:** one binary + systemd behind nginx (TLS via Certbot) with one SQLite file. The service runs as `www-data` with `ProtectSystem=strict`; it writes only to `/var/lib/teamwerk`, `/storage/videos` and `/storage/video-analyses`.

**New environment key:** add it to `internal/config`, `.env.example` and `docs/operations/configuration.md`. The env file on a server is written only once; a key that existing servers need must be added by the loop in the `deploy` target.

**New storage path:** must be configurable, absolute on servers (relative defaults resolve to `/usr/local/bin`, where `www-data` cannot write; the process then does not start), and must be added to
- the loop in the `deploy` target, `deploy/setup-vps.sh` and `deploy/setup-beta.sh`,
- `.env.example` and `docs/operations/configuration.md`,
- the backup: `deploy/backup-cron.sh`, `make backup-files` (or `backup-videos`) and the restore targets,
- the server move: `deploy/bootstrap-new-server.sh` and `server-sync-data`,
- `ReadWritePaths` in the systemd units, if outside `/var/lib/teamwerk`.

**nginx and CSP:** `deploy/nginx-teamwerk.conf.example` (and `-beta.conf.example`) contain only `${DOMAIN}`, `${PORT}`, `${ANALYTICS_SRC}`; `deploy/render-config.sh` renders them to `deploy/rendered/*` (gitignored). The CSP of the template must equal the Go middleware (`TestSecurityHeaders_NginxCSPDeckungsgleich`). Large uploads need their own `location` with `client_max_body_size`.

**Migrations** run automatically on deployment and must be additive: `make deploy-rollback` restores only the binary, and the previous version must work with the new schema.

**Smoke test:** after the restart, `make deploy` polls `/api/healthz` for up to 30 s. Anything slow at startup belongs in the background.

**Scheduler:** cron starts `scheduler:run` every minute as `www-data` (`/usr/local/bin/teamwerk-scheduler.sh`), a separate short-lived process without access to the server's hub.

**Activity log:** `AUDIT_DB_PATH` is deliberately not in any backup, so that `AUDIT_RETENTION_DAYS` applies to archives as well.

**Personal data in backups:** pseudonymising or anonymising an account and deleting safeguarding data affect only the live database and media directory. Backups keep the data until they rotate out.

**Maintenance mode:** `system_settings.maintenance_mode`. `internal/settings.MaintenanceMiddleware` rejects all POST/PUT/PATCH/DELETE with `503` + `X-Maintenance-Mode: 1` when `on` (except `/api/auth/*` and the active system role `admin`).

**Password rotation:** due date and warning period are in `system_settings` (UI `/system/wartung`), only `PASSWORD_HISTORY` in the env. When a password is due, changing it at sign-in is mandatory; nobody is locked. Only the manual rotation "Sofort" locks all accounts; the way back is the reset email.

**Beta** (`ENV=beta`): separate instance on the same server without external effects (`MAILER_DISABLED`, no push, no scheduler or backup cron). `_check-env` aborts if a path of a beta operation does not contain `teamwerk-beta`.

**Releases:** push to `main` → `ci.yml` → `release.yml`: tag, GitHub release and server binary with checksum. This repo deploys nothing. Commits of type `docs:` or `chore:` alone create no release. The desktop apps are released in their own repositories and published with `make publish-encoder`/`publish-videoanalyse`.
