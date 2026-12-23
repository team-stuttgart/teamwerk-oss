# Self-hosting

This guide takes a technically experienced person to a running instance.

**Server:** Ubuntu 24.04 LTS or Debian 12, 1 GB RAM, 10 GB disk, root SSH access, and a
domain or subdomain whose A record points to the server. Match videos need much more
space; put them on a separate volume mounted at `/storage`.

**Your computer:** Go 1.26 or later, Node.js 22 or later with pnpm, `make`, `rsync`,
`ssh` and `envsubst` (package gettext).

## 1. Prepare

```bash
git clone <repository-url> teamwerk && cd teamwerk
cp .env.example .env
```

Set at least these values in `.env`:

| Key | Example | Purpose |
|---|---|---|
| `REMOTE` | `root@teamwerk.example.org` | SSH target for `make` |
| `REMOTE_DIR` | `/usr/local/bin` | location of the binary |
| `BASE_URL` | `https://teamwerk.example.org` | public address |
| `ANALYTICS_URL` | empty | optional, Matomo |

## 2. Set up the server

```bash
make setup-vps
```

This renders the nginx site from `deploy/nginx-teamwerk.conf.example`, copies `deploy/`
to the server and runs `setup-vps.sh` there. It installs packages, creates
`/var/lib/teamwerk`, writes a template to `/etc/teamwerk/env` with generated secrets, and
sets up the systemd unit, the nginx site with a self-signed certificate, the scheduler
cron job and a daily backup. It can be run again safely.

Then, on the server:

```bash
apt-get install -y certbot python3-certbot-nginx
certbot --nginx -d teamwerk.example.org
vim /etc/teamwerk/env        # replace every REPLACE_* value
```

See [Configuration](configuration.md) for all keys. For web push, generate a key pair on
your computer with `go run ./cmd/teamwerk gen-vapid` and enter `VAPID_PUBLIC_KEY`,
`VAPID_PRIVATE_KEY` and `VAPID_EMAIL`.

Do not deploy before the certificate works: `make deploy` switches on HSTS, which makes
browsers refuse the site without valid TLS.

## 3. Harden the host

```bash
make harden-host             # SKIP_SSH=1 leaves sshd unchanged
```

| Component | Effect |
|---|---|
| unattended-upgrades | daily security updates, no automatic reboot (watch `/var/run/reboot-required`) |
| ufw | incoming traffic only for SSH, 80 and 443; the app port is closed to the outside |
| sshd | keys only, `MaxAuthTries 3`. Password login is switched off only if the calling admin has an `authorized_keys` file and `sshd -t` accepts the configuration |
| fail2ban | blocks SSH brute force, addresses that keep exceeding the nginx login limit, and repeat offenders for a week |
| sysctl | SYN cookies, no ICMP redirects, `rp_filter`, `kptr_restrict` |
| nginx | `server_tokens off` |
| auditd | records writes to TeamWERK's configuration, binaries, units, sudoers, SSH and cron |

**Sign in from a second terminal before you close the first session.** Check with
`ufw status verbose`, `fail2ban-client status` and `auditctl -l`.

## 4. Deploy and create the first administrator

```bash
make deploy ALLOW_BRANCH=1
make create-admin-remote EMAIL=admin@example.org PASSWORD='…' NAME='Max Mustermann'
```

`make deploy` builds, uploads, runs migrations, restarts the service and checks that it
responds. Without `ALLOW_BRANCH=1` it deploys only from the branch `prod` or a release
tag `vX.Y.Z`. If the check fails, run `make deploy-rollback`.

The password ends up in your shell history; change it after the first sign-in.

## 5. Set up the club

Sign in, [take on the admin role](../usage/admin.md#taking-on-the-admin-role) and follow
[First steps in a new instance](../usage/board.md#first-steps-in-a-new-instance). Two
points matter especially:

- **Privacy policy:** until you enter one, `/datenschutz` shows a template with a notice.
- **Vault:** bank details are encrypted in the browser and the server has no key. If the
  passphrase is lost, so are the bank details.

## 6. Before going live

- [ ] Certificate valid and renewing (`certbot renew --dry-run`)
- [ ] Test email received, for example a password reset
- [ ] Test push received on iOS and Android
- [ ] An [off-site backup](maintenance.md#backup) runs and a restore has been tried
- [ ] An [external monitor](monitoring.md) watches the instance
- [ ] The vault passphrase is known to two people and stored safely
- [ ] If you changed the code: `SOURCE_URL` points to your source (AGPL-3.0 §13)

## Adapting the look

Set `INSTANCE_ASSETS_DIR` to a directory with `logo.svg`, `icons/*.png` and `theme.css`
(colours as `--color-brand-*`). No rebuild is needed. `examples/instanzen/` contains three
fictional clubs to copy from.
