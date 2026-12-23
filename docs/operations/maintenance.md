# Maintenance

## Update

```bash
git pull
make deploy ALLOW_BRANCH=1
```

Or deploy a published release instead of building: check out the tag, download the binary
and its `.sha256` file from the GitHub release, then run
`make deploy PREBUILT=<path to binary>`.

A deployment installs the binary, adds missing storage keys to the environment file, runs
pending migrations, restarts the service and waits up to 30 seconds for `/api/healthz`.

**Roll back:** `make deploy-rollback` restores the previous binary. The database is not
rolled back; migrations are written so that the previous version keeps working.

**systemd unit:** `make deploy` installs the unit only if none exists. If
`deploy/teamwerk.service` changed in a release, run `make setup-vps` again, or copy the file
yourself and run `systemctl daemon-reload && systemctl restart teamwerk`. Re-apply your own
changes, such as additional `ReadWritePaths`. `systemd-analyze security teamwerk` rates the
result.

## Backup

| What | How | Kept |
|---|---|---|
| database and files without videos | on the server, daily at 03:30, `/var/backups/teamwerk/<date>/` | 14 days |
| database and uploads | `make backup` from your computer | until you delete it |
| remaining files | `make backup-files` | until you delete it |
| videos and analyses | `make backup-videos` | until you delete it |

**The backup on the server is not enough.** A compromised or lost server takes it along. Set
up an off-site copy, ideally one that fetches from the server so that the server holds no
credentials for it. A backup user can read the data as a member of the group `www-data`.

Exclude `audit.db*` from every backup, so that the retention period of the activity log also
applies to archives. The same reasoning affects erasure requests: data removed from a closed
account remains in backups until they expire. Keep archive lifetimes in mind when you
answer such a request.

### Restore

On the server, as root:

```bash
systemctl stop teamwerk
cp /var/backups/teamwerk/<date>/teamwerk.db /var/lib/teamwerk/teamwerk.db
rm -f /var/lib/teamwerk/teamwerk.db-wal /var/lib/teamwerk/teamwerk.db-shm
tar -xzf /var/backups/teamwerk/<date>/storage.tar.gz -C /
chown -R www-data:www-data /var/lib/teamwerk
systemctl start teamwerk
```

Try this on a test system before you need it.

## Scheduler

Reminders, association data and clean-up run through a cron entry every minute. The wrapper
`/usr/local/bin/teamwerk-scheduler.sh` starts `teamwerk scheduler:run` as `www-data`. If the
file `/etc/teamwerk/heartbeat-url` exists, it calls that URL after each success.

Do not run the scheduler as root: it would create files the service cannot read.

## Emergency commands

On the server:

```bash
# block changes by everyone except administrators; takes effect within 10 seconds
teamwerk maintenance on --db /var/lib/teamwerk/teamwerk.db
teamwerk maintenance off --db /var/lib/teamwerk/teamwerk.db

# withdraw the latest manual password rotation, e.g. if email does not work
teamwerk password-rotation cancel --db /var/lib/teamwerk/teamwerk.db

journalctl -u teamwerk -n 100 --no-pager
```

## Second instance (beta)

A separate test instance on the same server, with its own binary, data, port, nginx site and
certificate:

```bash
# .env: BETA_BASE_URL, BETA_PORT, optionally BETA_UI_VARIANT
make setup-vps ENV=beta
make deploy ENV=beta
```

`ENV=beta` works with all server targets; a safety check stops them if a path does not
contain `teamwerk-beta`. The beta sends no email or push, has no scheduler and no backup, and
its memory and CPU are limited.

| Data | Command |
|---|---|
| anonymised copy of a local database | `make seed-beta` |
| copy of production, without media | `make mirror-beta FORCE=1` |

`mirror-beta` puts **real personal data** on the test instance and replaces everything there.
Give access only to people who may see production data.

## Automated releases

In the upstream repository, a successful CI run on `main` creates a tag and a GitHub release
when there are release-relevant commits. It deploys nothing. To automate deployment, add a
workflow to your private operations repository that reacts to a new release and runs
`make deploy PREBUILT=…`. Keep SSH keys and host names there.
