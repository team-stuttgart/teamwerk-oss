# Moving to another server

Runbook for moving an instance from one server (**source**, `REMOTE`) to another
(**target**, `REMOTE_NEW`), with or without a new domain.

| Step | Command | Repeatable |
|---|---|---|
| set up the target | `make server-bootstrap NEW_REMOTE=<alias>` | yes |
| copy data | `make server-sync-data NEW_REMOTE=<alias>` | as often as you like |
| switch over | `make server-cutover NEW_REMOTE=<alias>` | once |

## 0. Prepare

- Target: Ubuntu 24.04 LTS, 1 GB RAM, enough disk space including videos, root SSH access.
- SSH alias for the target in `~/.ssh/config`; test it with `ssh teamwerk-new uname -a`.
- Add to `.env` and leave `REMOTE`, `REMOTE_DIR` and `BASE_URL` pointing to the source:

  ```bash
  REMOTE_NEW=teamwerk-new
  REMOTE_NEW_DIR=/usr/local/bin
  BASE_URL_NEW=https://teamwerk.example.org
  ```

The examples assume a move from `old.example.org` to `teamwerk.example.org`, with
`203.0.113.10` as the target address.

## 1. Bootstrap

```bash
make server-bootstrap NEW_REMOTE=teamwerk-new
```

Sets up the target, copies `/etc/teamwerk` with all secrets and adjusts `BASE_URL`, transfers
the database, deploys the application and checks it.

Of the files, the bootstrap copies only uploads, documents, fee-run logs and videos. Chat
images, training proofs, report images and video analyses follow with the next command, so
**always run it once after the bootstrap**:

```bash
make server-sync-data NEW_REMOTE=teamwerk-new
```

> **Copy the association PDFs yourself.** Neither command includes `BWHV_REPORT_DIR`. If you
> use association data, transfer the directory separately, for example through your computer:
>
> ```bash
> rsync -az --rsync-path='sudo rsync' old-server:/var/lib/teamwerk/bwhv-reports/ ./bwhv-reports/
> rsync -az --rsync-path='sudo rsync' ./bwhv-reports/ teamwerk-new:/var/lib/teamwerk/bwhv-reports/
> ssh teamwerk-new "sudo chown -R www-data:www-data /var/lib/teamwerk/bwhv-reports"
> ```
>
> Delete the local copy afterwards: match reports contain names, many of them of minors.

The downloads of the desktop apps are not copied either; run `make publish-encoder` and
`make publish-videoanalyse` after the move. Host hardening is also separate: run
`make harden-host` against the target.

Check the result:

```bash
ssh teamwerk-new "curl -ks -H 'Host: teamwerk.example.org' https://localhost/api/healthz"
ssh teamwerk-new "sudo grep '^BASE_URL=' /etc/teamwerk/env"
ssh teamwerk-new "journalctl -u teamwerk -n 30 --no-pager"
```

## 2. Test

Production still runs on the source. **Do not change DNS yet**, or users will reach the target
and their changes will be lost at the next sync. Point only your own computer to the target,
with a line in `/etc/hosts`:

```
203.0.113.10  teamwerk.example.org
```

> **The target has the real data, real mail and push credentials, and its own scheduler.**
> Until the switch, both servers can send reminders to the same people. Keep the test phase
> short, or disable the scheduler line in the target's root crontab and enable it again
> before the switch.

Test signing in, opening the vault and one bank record, a fee run without confirming it, the
calendar, duties, chat and a video. If the vault does not open with the usual passphrase, stop
and check the database copy.

To refresh the data, run `make server-sync-data NEW_REMOTE=teamwerk-new`. It overwrites
everything on the target.

## 3. DNS and certificate

For a **new domain**, do this shortly before the switch:

1. Set the A record of the new domain to the target, with a short TTL such as 300 seconds.
2. Wait until `dig +short teamwerk.example.org` shows the new address.
3. Create the certificate:

   ```bash
   ssh teamwerk-new "certbot --nginx -d teamwerk.example.org --non-interactive --agree-tos -m admin@example.org"
   ```
4. Check `curl -sSf https://teamwerk.example.org/api/healthz`, then remove the `/etc/hosts` line.

If you **keep the domain**, do not use `server-cutover`: it redirects the old host to the new
address, which would be the same. Instead, lower the TTL in advance, announce a short downtime,
stop the service on the source, run `server-sync-data` one last time, change the A record and
create the certificate.

## 4. Switch over

Check first:

```bash
ssh old-server "ls /etc/nginx/sites-available/"   # must contain old.example.org
ssh old-server "sudo certbot certificates"        # path /etc/letsencrypt/live/old.example.org/
make backup && make backup-files
```

If the certificate path has a suffix such as `-0001`, adjust `deploy/nginx-redirect.conf`.

```bash
make server-cutover NEW_REMOTE=teamwerk-new
```

This syncs the data one last time, stops and disables the service on the source, backs up its
nginx configuration and replaces it with a redirect (HTTP 301). Check from outside:

```bash
curl -sI https://old.example.org/any/path      # 301, location: https://teamwerk.example.org/any/path
```

Then:

1. **Stop the scheduler on the source.** The switch stops only the service; the cron job keeps
   sending reminders from the old data. Remove the line with `teamwerk-scheduler.sh` from the
   root crontab (`ssh old-server`, then `sudo crontab -e`).
2. Set `REMOTE` and `BASE_URL` in `.env` to the new values.

## 5. Follow up

- **Monitoring:** change the address in external monitors. A heartbeat URL and tokens in
  `/etc/teamwerk` were copied.
- **Off-site backup:** set it up again. The target has a new host key and does not know your
  backup user, its key or its read permissions. Start one run by hand and check the archive;
  otherwise you notice the gap only when you need the backup.
- **Desktop apps:** users enter the new address in TeamWERK-VideoEncoder and
  TeamWERK-VideoAnalyse.
- **Tell your users:** bookmarks are redirected, but installed apps must be removed and added
  again from the new address, and notifications allowed again.
- **Old push registrations** belong to the old address and disappear once the push services
  report them as gone.

## 6. Roll back

```bash
ssh old-server "ls /etc/nginx/sites-available/ | grep .bak"
ssh old-server "sudo cp /etc/nginx/sites-available/old.example.org.<timestamp>.bak /etc/nginx/sites-available/old.example.org"
ssh old-server "sudo nginx -t && sudo systemctl reload nginx"
ssh old-server "sudo systemctl enable --now teamwerk"
ssh old-server "curl -s http://localhost:8080/api/healthz"
```

Put the scheduler line back into the crontab, and remove it on the target. Revert DNS and
monitoring if you changed them. Anything entered on the new server after the
switch is missing on the old one, so decide quickly.
