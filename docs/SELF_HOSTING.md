# TeamWERK selbst betreiben

Diese Anleitung führt einen technisch versierten Vereinsadmin zu einer eigenen
Instanz: eine Go-Binary mit eingebettetem Frontend, eine SQLite-Datei, nginx mit
Let's Encrypt davor, systemd und ein Cron für Erinnerungen. Docker ist nicht nötig.

**Ausgelegt für:** Ubuntu 24.04 LTS (oder Debian 12), 1 GB RAM, 10 GB Disk
(Videos brauchen deutlich mehr), Root-SSH, eine (Sub-)Domain mit A-Record.

## 1. Vorbereiten

Lokal (Build-Rechner): Go ≥ 1.26, Node ≥ 22 mit pnpm, `rsync`, `ssh`, `envsubst`
(Paket gettext).

```bash
git clone <repository-url> teamwerk && cd teamwerk
cp .env.example .env
```

In `.env` mindestens eintragen:

| Schlüssel | Beispiel | Zweck |
|---|---|---|
| `REMOTE` | `root@teamwerk.example.org` | SSH-Ziel für `make` |
| `REMOTE_DIR` | `/usr/local/bin` | Ort der Binary |
| `BASE_URL` | `https://teamwerk.example.org` | öffentliche Adresse (nginx, Links, CORS) |
| `ANALYTICS_URL` | leer | optional, Matomo |

## 2. Server einrichten

```bash
make setup-vps
```

Das Ziel rendert die nginx-Site aus `deploy/nginx-teamwerk.conf.example`, kopiert
`deploy/` auf den Server und führt dort `setup-vps.sh` aus (idempotent):
Pakete (nginx, ffmpeg, sqlite3, cron …), Verzeichnisse unter `/var/lib/teamwerk`,
eine Env-Vorlage `/etc/teamwerk/env` mit erzeugtem `JWT_SECRET`, die systemd-Unit,
die nginx-Site, den Scheduler-Cron (als `www-data`) und das tägliche Backup.

Danach auf dem Server:

```bash
# TLS-Zertifikat (A-Record muss bereits auf den Server zeigen)
apt-get install -y certbot python3-certbot-nginx
certbot --nginx -d teamwerk.example.org
# Env vervollständigen (alle REPLACE_*-Werte ersetzen, siehe Abschnitt 4)
vim /etc/teamwerk/env
```

Monitoring richtest du selbst ein: `setup-vps.sh` ruft ein eigenes `setup-monitoring.sh` auf, wenn es danebenliegt (Hintergrund: `docs/monitoring.md`).

### Host härten

```bash
make harden-host            # SKIP_SSH=1 lässt sshd unverändert
```

`deploy/harden-host.sh` schützt den Server unter der Anwendung (idempotent, Debian/Ubuntu):

| Baustein | Wirkung |
|---|---|
| unattended-upgrades | Sicherheitsupdates täglich, ohne automatischen Reboot (`/var/run/reboot-required` beachten) |
| ufw | eingehend nur SSH, 80, 443; der App-Port (8080/8081) ist von außen zu |
| sshd | nur Schlüssel, root nur per Schlüssel, `MaxAuthTries 3`. Abgeschaltet wird der Passwort-Login nur, wenn der aufrufende Admin einen `authorized_keys` hat und `sshd -t` die Konfiguration akzeptiert |
| fail2ban | sperrt per ufw: SSH-Brute-Force, IPs, die das nginx-Login-Limit (`limit_req`) dauerhaft reißen, und Wiederholungstäter für eine Woche |
| sysctl | SYN-Cookies, keine ICMP-Redirects, `rp_filter`, `kptr_restrict` |
| nginx | `server_tokens off` |
| auditd | protokolliert Schreibzugriffe auf `/etc/teamwerk*`, `/usr/local/bin`, Units, sudoers, SSH-Konfiguration, Cron (`ausearch -k teamwerk-secrets` bzw. `-bin`, `-access`) |

Nach dem Lauf **in einem zweiten Terminal neu anmelden**, bevor die erste Sitzung endet. Ein Pull-Backup per SSH-Schlüssel ist nicht betroffen. Prüfen: `ufw status verbose`, `fail2ban-client status`, `auditctl -l`.

## 3. Deployen und ersten Admin anlegen

```bash
make deploy ALLOW_BRANCH=1         # bauen, hochladen, Migrationen, Neustart, Smoke-Test
make create-admin-remote EMAIL=vorstand@example.org PASSWORD='…' NAME='Max Mustermann'
```

`make deploy` deployt ohne `ALLOW_BRANCH=1` nur von einem Release-Tag bzw. dem
Branch `prod`; für den ersten Lauf und eigene Forks ist der Notausgang gedacht.
Bei Problemen: `make deploy-rollback`. Migrationen laufen bei jedem Deploy
automatisch (`migrate up`) und sind additiv.

Danach im Browser anmelden und unter **Einstellungen** pflegen:
Verein (Name, Anschrift, SEPA-Stammdaten nach Einrichten des Tresors), Name im
Verbandsspielbetrieb, Saisons, Stammvereine, Beitragssätze, **Datenschutz**
(ohne Pflege zeigt `/datenschutz` eine Vorlage mit Hinweis) und die
**Begrüßungsmail**. Dateien für die Begrüßungsmail im Bereich Dokumente als
„Begrüßungs-Anhang“ markieren.

## 4. Konfiguration (`/etc/teamwerk/env`)

Pflicht sind `JWT_SECRET` (≥ 32 Byte), in Produktion (`LOG_FORMAT=json`) außerdem
`VIDEO_STREAM_SECRET`. Speicherpfade **absolut** angeben; die relativen Defaults
zeigen ins Arbeitsverzeichnis `/usr/local/bin`, wo der Dienst nicht schreiben darf.

**Instanz und Identität**

| Schlüssel | Default | Bedeutung |
|---|---|---|
| `PORT` | `8080` | HTTP-Port hinter nginx |
| `BASE_URL` | `http://localhost:8080` | öffentliche Adresse |
| `CLUB_NAME` / `CLUB_SHORT` | `Beispielverein` / = Name | Vereinsname in App, Mails, SEPA-Verwendungszweck |
| `CLUB_HOMEPAGE_URL` | leer | Vereins-Homepage |
| `SUPPORT_EMAIL` | leer | Kontakt (Mails, Verbandsabruf, Push-Kontakt) |
| `INSTANCE_ASSETS_DIR` | leer | Ersatz für `logo.svg`, `icons/*.png`, `theme.css` (Farben) ohne Neubau |
| `UI_VARIANT` | leer | Oberflächen-Variante (`eckfahne`) |
| `SOURCE_URL` | öffentliches Repo | Quellcode-Link in der App (AGPL-3.0 §13) — bei eigenen Änderungen auf das eigene Repo setzen |
| `ANALYTICS_URL` / `ANALYTICS_SITE_ID` | leer / 0 | optional Matomo; ohne Werte kein Tracking, kein Fremd-Host in der CSP |

**Daten und Speicher**

| Schlüssel | Default | Bedeutung |
|---|---|---|
| `DB_PATH` | `./teamwerk.db` | SQLite-Datei |
| `UPLOAD_DIR` | `./storage/uploads` | Fotos, SEPA-Mandate (verschlüsselt) |
| `FILES_DIR` | `./storage/files` | Dokumente |
| `FILES_USER_QUOTA_MB` | `2048` | Kontingent für Dokumente je hochladender Person (0 = ohne Grenze) |
| `TRUSTED_PROXIES` | Loopback | Peers, deren `X-Real-IP` für das Login-Rate-Limit gilt |
| `MEDIA_DIR` | `./storage/media` | Chat-Bilder |
| `BEITRAGSLAUF_DIR` | `./storage/beitragslauf-protokolle` | Protokolle des Beitragslaufs (Backup!) |
| `TRAINING_DIARY_DIR` | `./storage/training-diary` | Trainingsnachweise (Backup!) |
| `MATCH_REPORT_IMAGE_DIR` | `./storage/match-report-images` | Bilder in Spielbericht-Entwürfen |
| `BWHV_REPORT_DIR` | `./storage/bwhv-reports` | Spielbericht-PDFs des Verbands |
| `VIDEO_STORAGE_DIR` | `/storage/videos` | Spielvideos (groß, eigenes Backup) |
| `VIDEO_ENCODER_DIR` | `./storage/video-encoder` | Downloads des TeamWERK-VideoEncoders (`make publish-encoder`, Quelle `ENCODER_REPO`) |
| `VIDEO_RESERVED_BYTES` | 1 GiB | freizuhaltender Plattenplatz bei Uploads |

**Mail, Push, Sicherheit**

| Schlüssel | Default | Bedeutung |
|---|---|---|
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USER` / `SMTP_PASS` / `SMTP_FROM` | `localhost` / 587 / – / – / `TeamWERK <teamwerk@example.org>` | Mailversand |
| `MAILER_DISABLED` | leer | `true` = keine Mails (Test-Instanzen) |
| `VAPID_PUBLIC_KEY` / `VAPID_PRIVATE_KEY` / `VAPID_EMAIL` | leer / leer / `SUPPORT_EMAIL` | Web-Push; Schlüssel mit `teamwerk gen-vapid` erzeugen |
| `JWT_SECRET` | — | Pflicht, ≥ 32 Byte; ein neues Secret meldet alle ab |
| `VIDEO_STREAM_SECRET` | — | Signatur der Video-Stream-Links |
| `HSTS_ENABLED` | leer | erst nach funktionierendem Zertifikat `true` |
| `AUTH_RATE_LIMIT_PER_MIN` | 10 | Anfragen je IP auf Login/Reset |
| `LOGIN_MAX_FAILURES` / `LOGIN_LOCK_MINUTES` | 5 / 15 | Kontosperre nach Fehlversuchen |
| `FORGOT_PASSWORD_COOLDOWN_SEC` | 60 | Abstand zwischen Reset-Mails |
| `PASSWORD_MIN_LENGTH` | 12 | Mindestlänge neuer Passwörter |
| `METRICS_TOKEN` | leer | schützt `/api/metrics`; leer = aus |
| `LOG_FORMAT` | `json` | `text` für lokale Entwicklung |

**Integrationen (optional)**

| Schlüssel | Default | Bedeutung |
|---|---|---|
| `BWHV_ORG_ID` | 0 | Handball4All-Organisation des Landesverbands (BWHV: 216); `0` schaltet den Abruf ab |
| `VIDEO_ENCODE_PROFILE` | `h265-1080p` | oder `h264-720p` für ältere Abspielgeräte |
| `TYPO3_IMPORT_URL` / `TYPO3_IMPORT_TOKEN` | leer | Spielberichte an eine TYPO3-Vereinshomepage übergeben |

Nach Änderungen: `systemctl restart teamwerk`.

## 5. Web-Push

```bash
ssh <server> "/usr/local/bin/teamwerk gen-vapid"   # Schlüsselpaar ausgeben
```

`VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` und `VAPID_EMAIL` in die Env, Dienst neu
starten. iOS stellt Push nur zu, wenn die App zum Home-Bildschirm hinzugefügt wurde.

## 6. Bankdaten-Tresor

Bankdaten verschlüsselt der Browser; der Server hat keinen Schlüssel. Vorstand
oder Kassierer richten den Tresor einmalig in der App ein (Passphrase). **Geht die
Passphrase verloren, sind die Bankdaten verloren** — sie gehört in eine sichere
Ablage des Vereins.

## 7. Backup und Wiederherstellung

`setup-vps.sh` richtet ein tägliches Backup auf dem Server ein
(`/var/backups/teamwerk/<datum>/`: DB per `sqlite3 .backup` plus alle
Speicherpfade außer Videos, 14 Tage). Zusätzlich gehört ein **externes** Backup
dazu, etwa vom eigenen Rechner:

```bash
make backup          # DB + Uploads nach backup/<zeitstempel>/
make backup-files    # Dokumente, Medien, Protokolle, Nachweise …
make backup-videos   # Videos (groß)
```

Wiederherstellen: Dienst stoppen, `teamwerk.db` zurückkopieren (vorher
`teamwerk.db-wal`/`-shm` löschen), Speicher entpacken,
`chown -R www-data:www-data /var/lib/teamwerk`, Dienst starten.

## 8. Aktualisieren

```bash
git pull
make deploy ALLOW_BRANCH=1
```

Releases stehen als Tags `vX.Y.Z` mit fertiger Linux-Binary bereit; mit
`make deploy PREBUILT=<pfad>` lässt sich ein Release-Asset statt eines eigenen
Builds ausrollen. Weitere Betriebsthemen (Wartungsmodus, zweite Instanz,
Server-Umzug, Release-Pipeline per GitHub Actions): `docs/agent/10-deployment.md`.

**Nach dem Update auf die gehärtete Unit (Oktober 2026):** `make deploy` installiert
`deploy/teamwerk.service` nur auf einem frischen Server. Bestandsserver ziehen die
Härtung (`ProtectSystem=strict`, `ReadWritePaths`, `NoNewPrivileges` …) von Hand nach:

```bash
ssh <server> 'install -d -m 700 .teamwerk-stage' && scp deploy/teamwerk.service <server>:.teamwerk-stage/ && ssh <server> \
  'sudo install -o root -g root -m 644 .teamwerk-stage/teamwerk.service /etc/systemd/system/ && sudo systemctl daemon-reload && sudo systemctl restart teamwerk'
systemd-analyze security teamwerk   # auf dem Server: Bewertung prüfen
```

Liegen Video-Ablage oder Analysen nicht unter `/storage/videos` bzw.
`/storage/video-analyses`, die Pfade (`VIDEO_STORAGE_DIR`, `VIDEO_ANALYSIS_DIR`)
in `ReadWritePaths` ergänzen. Das gilt für jeden Speicherpfad außerhalb von
`/var/lib/teamwerk`. Die Unit setzt `UMask=0027`, `make deploy` setzt `/var/lib/teamwerk` auf
`750` und entzieht „anderen“ die Rechte. Ein externes Pull-Backup muss deshalb über
die Gruppe `www-data` lesen (Backup-User in diese Gruppe aufnehmen).

`LISTEN_HOST=127.0.0.1` ergänzt `make deploy` in bestehenden Env-Dateien. Läuft der
Reverse-Proxy nicht auf demselben Host, `LISTEN_HOST` und `TRUSTED_PROXIES`
passend setzen; sonst gilt für das Login-Rate-Limit die IP des Proxys.
