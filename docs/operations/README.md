# Operating TeamWERK

One club, one instance: a single Go binary with the frontend embedded, one SQLite
database, nginx with TLS in front, systemd, and a cron job. Docker is not needed.

| Guide | Contents |
|---|---|
| [Self-hosting](self-hosting.md) | set up a server from scratch |
| [Configuration](configuration.md) | every environment variable |
| [Maintenance](maintenance.md) | update, roll back, back up, restore, maintenance mode, second instance |
| [Publishing the desktop apps](desktop-apps.md) | offer TeamWERK-VideoEncoder and TeamWERK-VideoAnalyse for download |
| [Monitoring](monitoring.md) | health endpoint, metrics, logs, alert rules |
| [Push troubleshooting](push-troubleshooting.md) | find out why notifications do not arrive |
| [Moving to another server](server-migration.md) | runbook for a new host or domain |
| [Running locally](local.md) | a complete instance on your own computer |

## Keep instance details private

These guides are generic. Record your own hosts, providers, contacts, backup targets
and monitoring accounts in a **private operations repository**, not in a public fork.
Values without secrets can live there in `overlay/<club>/instance.env`, which the
Makefile reads (`INSTANCE_ENV`) and which overrides `.env`. Secrets stay in `.env`,
which Git ignores, and on the server in `/etc/teamwerk/env`.
