# Deployment & Betrieb

TeamWERK läuft als **eine Binary + systemd** hinter nginx (TLS per Certbot) mit
einer SQLite-Datei. Jeder Verein betreibt seine eigene Instanz; der Betrieb eines
konkreten Vereins (Hosts, Provider, Monitoring, Backup-Ziele) steht **nicht** in
diesem Repo, sondern in dessen eigenem Repo bzw. seiner `.env`.

## Konfiguration

**Lokal (`.env`, gitignored):** Secrets und — ohne eigenes Vereins-Repo — alle
Instanz-Werte. Optional führt ein Verein seine Werte ohne Secrets committet in
`overlay/<verein>/instance.env`; das Makefile liest sie zusätzlich
(`INSTANCE_ENV`), bei doppelten Schlüsseln gewinnt die Instanz-Datei.

| Schlüssel | Zweck |
|---|---|
| `REMOTE`, `REMOTE_DIR` | SSH-Ziel und Binary-Verzeichnis für `make deploy` |
| `BASE_URL` | öffentliche Adresse der Instanz (nginx `server_name`, CORS, Links) |
| `ANALYTICS_URL` | optional, Matomo; landet nur als Origin in der CSP |
| `BETA_BASE_URL`, `BETA_PORT`, `BETA_UI_VARIANT` | optionale zweite Instanz auf demselben Server |

**Auf dem Server (`/etc/teamwerk/env`):** `PORT`, `DB_PATH`, `JWT_SECRET`
(≥ 32 Byte, sonst Startabbruch), `BASE_URL`, `SMTP_*`, `VAPID_*`, `CLUB_NAME`,
`CLUB_SHORT`, `CLUB_HOMEPAGE_URL`, `SUPPORT_EMAIL`, `ANALYTICS_URL`/`_SITE_ID`,
`INSTANCE_ASSETS_DIR`, `LOG_FORMAT`, `METRICS_TOKEN`, `HSTS_ENABLED`, Storage-Pfade,
`AUDIT_DB_PATH` (Aktivitätsprotokoll, absolut; `AUDIT_RETENTION_DAYS`, Default 90).
Vollständige Liste mit Erklärung: `.env.example`. **Storage-Pfade müssen absolut
stehen** (`/var/lib/teamwerk/…`); die relativen Defaults lösen gegen
`WorkingDirectory=/usr/local/bin` auf, wo `www-data` nicht schreiben darf.
`make deploy` legt die Verzeichnisse idempotent an und ergänzt fehlende Schlüssel.
**Ein neuer Storage-Pfad** muss in diese Schleife im `deploy`-Target, in
`setup-vps.sh`, `.env.example` und in die Backup-/Umzugs-Targets.

**TeamWERK-VideoAnalyse, früher SpielWERK (spielwerk-analyse):** `VIDEO_ANALYSIS_DIR` (Prod `/storage/video-analyses`,
neben den Videos auf dem eigenen Datenträger) hält die Analysen und wird wie die Videos
mit `make backup-videos` gesichert, nicht im täglichen Server-Backup. `SPIELWERK_DIR`
hält die App, befüllt mit `make publish-videoanalyse [TAG=] [ENV=beta]` aus den Releases von
`VIDEOANALYSE_REPO` (`.env`, alt `SPIELWERK_REPO`); kein Backup. Ebenso `VIDEO_ENCODER_DIR` mit
`make publish-encoder` aus `ENCODER_REPO` (TeamWERK-VideoEncoder). Die nginx-Vorlagen haben eigene Blöcke für die
Analyse-Route (`client_max_body_size 110m`) und die App-Downloads.

**nginx aus Vorlagen:** `deploy/nginx-teamwerk.conf.example` (und
`-beta.conf.example`) tragen nur `${DOMAIN}`, `${PORT}`, `${ANALYTICS_SRC}`.
`deploy/render-config.sh` erzeugt daraus `deploy/rendered/*` (gitignored);
`make setup-vps` rendert selbst. Die CSP der Vorlage muss der Go-Middleware
entsprechen (`TestSecurityHeaders_NginxCSPDeckungsgleich`).

## Erstaufbau und Deploy

```bash
make setup-vps                   # einmalig + idempotent: Pakete, Env-Vorlage, Unit, nginx, Cron, Backup
make deploy                      # bauen, Binary + Migrationen + Neustart + Smoke-Test
make deploy-rollback             # vorheriges Binary zurück (teamwerk.prev)
make migrate-remote-up           # Migrationen auf dem Server
make create-admin-remote EMAIL=… PASSWORD=… NAME=…
```

Erstaufbau Schritt für Schritt (DNS, Certbot, Env füllen): `docs/SELF_HOSTING.md`.

**Smoke-Test und Rollback:** Nach `systemctl restart` pollt `make deploy` bis zu
30 s `http://127.0.0.1:$PORT/api/healthz`; scheitert das, bricht es mit Hinweis auf
`make deploy-rollback` ab. **Keine Migration rückwärts:** Migrationen sind additiv,
die DB bleibt mit dem Vorgänger-Binary kompatibel.

**Scheduler:** `* * * * * /usr/local/bin/teamwerk-scheduler.sh` in der
root-Crontab (von `setup-vps.sh`). Der Wrapper lädt die Env und startet
`scheduler:run` **als `www-data`** (sonst entstehen root-eigene Dateien, die
Server und Backup nicht lesen können). Optional pingt er nach Erfolg eine
Heartbeat-URL (`/etc/teamwerk/heartbeat-url`).

**Backup:** Täglich `deploy/backup-cron.sh` (DB per `sqlite3 .backup`, Storage
ohne Videos, 14 Tage) nach `/var/backups/teamwerk/<datum>/`. **Kein Ersatz** für
ein externes Backup (`make backup`/`make backup-files` oder ein eigenes Offsite-
Skript): ein kompromittierter Server nähme sein eigenes Backup mit.
Restore: Dienst stoppen → DB zurück (`-wal`/`-shm` löschen) → Storage entpacken
→ `chown -R www-data:www-data /var/lib/teamwerk` → Dienst starten.

**Geschlossene Konten und Backups:** Das Pseudonymisieren/Anonymisieren eines Kontos (Nutzerverwaltung → Konto schließen) entfernt die Daten nur aus der laufenden Datenbank und dem Medienverzeichnis. Server-Backups (14 Tage) und externe Archive enthalten sie bis zur Rotation weiter; für eine Löschanfrage nach Art. 17 DSGVO gilt die Frist erst mit dem Ablauf der letzten Sicherung. Dasselbe gilt für die Führungszeugnis-Angaben der Kinderschutz-Nachweise, die der Scheduler drei Monate nach der letzten Pflicht löscht.

**Aktivitätsprotokoll nicht im Backup:** `AUDIT_DB_PATH` (`/var/lib/teamwerk/audit.db`,
Beta `/var/lib/teamwerk-beta/audit.db`; `make deploy` ergänzt den Schlüssel) liegt
unter `/var/lib/teamwerk`, ist aber bewusst ausgenommen: das Server-Backup sichert
nur die benannten Storage-Pfade, `mirror-beta` kopiert nur benannte Verzeichnisse.
Ein externes Backup muss `audit.db*` ebenfalls ausschließen, damit die
Speicherdauer (`AUDIT_RETENTION_DAYS`) auch in den Archiven gilt.

**Monitoring (optional):** `/api/healthz`, `/api/metrics` (mit `METRICS_TOKEN`),
JSON-Logs. Log-/Metrik-Versand und Uptime-Monitore richtet der Betreiber selbst ein
(`setup-vps.sh` ruft ein eigenes `setup-monitoring.sh` auf, wenn es danebenliegt).

## Wartungsmodus

`system_settings.maintenance_mode`. `internal/settings.MaintenanceMiddleware` weist
bei `on` alle POST/PUT/PATCH/DELETE mit `503` + `X-Maintenance-Mode: 1` ab
(ausgenommen `/api/auth/*` und System-Rolle `admin`). UI: System → Wartungsmodus (`/system/wartung`);
Notfall-CLI: `teamwerk maintenance on|off --db <DB_PATH>` (wirkt binnen 10 s).

**Admin-Rolle auf Zeit** (Env `ADMIN_ELEVATION`, Default `12h`, erlaubt `15m`–`12h`, Werte außerhalb werden mit Warnung gekappt): Jede Anmeldung, auch die eines Admin-Kontos, beginnt als Standard-Nutzer; die Admin-Rolle nimmt man mit dem Passwort an, sie gilt ab dann höchstens diese Dauer und nur in dieser Anmeldung. Ein Admin ohne angenommene Rolle ist im Wartungsmodus wie jeder andere gesperrt.

**Passwort-Rotation** (ebenfalls `/system/wartung`, dort auch Fälligkeit und Vorwarnzeit, Default 365/7 Tage; Env nur `PASSWORD_HISTORY`): Ab Fälligkeit ist der Passwortwechsel bei der Anmeldung Pflicht, gesperrt wird dabei niemand. Nur die manuelle Rotation „Sofort“ sperrt alle Konten, der Weg zurück führt dann ausschließlich über die Reset-Mail; sie setzt also funktionierenden Mailversand voraus. Notausgang: `teamwerk password-rotation cancel --db /var/lib/teamwerk/teamwerk.db` entfernt die jüngste manuelle Rotation.

## Zweite Instanz (Beta)

`make setup-vps ENV=beta` richtet auf demselben Server eine getrennte Instanz ein
(Binary `teamwerk-beta`, Env `/etc/teamwerk-beta/env`, Daten unter
`/var/lib/teamwerk-beta`, Port `BETA_PORT`, eigene nginx-Site, eigenes Zertifikat).
Alle Server-Targets nehmen `ENV=beta`; `_check-env` bricht ab, wenn ein Pfad einer
Beta-Operation nicht `teamwerk-beta` enthält. Die Beta hat keine Außenwirkung
(`MAILER_DISABLED`, kein Push, kein Scheduler-/Backup-Cron) und ist per
`MemoryMax`/`CPUQuota` begrenzt. `BETA_UI_VARIANT` schaltet dort eine
Oberflächen-Variante ein. Daten: `make seed-beta` (anonymisierte lokale Kopie)
oder `make mirror-beta FORCE=1` (Prod-Stand, ohne Medien).

## Releases

Push auf `main` → `ci.yml` → `release.yml`: Tag, GitHub-Release und Assets
(Server-Binary mit Prüfsumme, Video-Encoder). **Das Basis-Repo rollt nichts aus.**
Wer eine Instanz betreibt, hängt sich mit einem eigenen Workflow (in seinem
privaten Ops-Repository) an den Release-Lauf und deployt per
`make deploy PREBUILT=<asset>`. Ein Release ohne release-relevanten Commit
(`docs:`, `chore:`) erzeugt kein Tag.

## Server-Umzug

`make server-bootstrap NEW_REMOTE=<alias>`, `make server-sync-data NEW_REMOTE=<alias>`
(wiederholbar), `make server-cutover NEW_REMOTE=<alias>` (Alt-Host → 301). Ablauf
und manuelle Schritte: `deploy/server-migration-runbook.md`.
