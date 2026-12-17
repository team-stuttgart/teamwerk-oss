#!/usr/bin/env bash
# Run once auf einem frischen Debian/Ubuntu-VPS, um die Server-Umgebung aufzusetzen.
# Usage: DOMAIN=teamwerk.example.org bash setup-vps.sh
#   (über `make setup-vps`: DOMAIN aus BASE_URL, nginx-Site aus
#    deploy/rendered/nginx-teamwerk.conf, siehe deploy/render-config.sh)
#
# Idempotent — kann mehrfach laufen, überschreibt nichts Bestehendes.
# Vor dem Lauf: docs/SELF_HOSTING.md lesen (manuelle Vorbedingungen).

set -euo pipefail

DOMAIN="${DOMAIN:?DOMAIN fehlt (Host der Instanz, z. B. teamwerk.example.org)}"

# ---------------------------------------------------------------------------
# 1. System-Pakete
# ---------------------------------------------------------------------------
apt-get update
# ffmpeg: Spielvideo-Transcode (HLS 720p+360p). Version >= 4.x — Ubuntu 24.04
# liefert 6.x; ein Check (ffmpeg -version) gehört ins Setup-Runbook.
# sqlite3: CLI für konsistente `.backup`-Snapshots (make backup, server-Umzug,
# teamwerk-backup.sh) — der App-Binary selbst braucht sie nicht (modernc.org/sqlite,
# reiner Go-Treiber ohne CGo), aber jeder Backup-/Umzugs-Pfad ruft das CLI-Tool auf.
apt-get install -y nginx openssl curl ca-certificates gnupg logrotate ffmpeg cron rsync sqlite3

# ---------------------------------------------------------------------------
# 2. Verzeichnisse
# ---------------------------------------------------------------------------
mkdir -p /var/lib/teamwerk/{uploads,files,media,match-report-images,beitragslauf-protokolle,training-diary,video-encoder,spielwerk}
chown -R www-data:www-data /var/lib/teamwerk
# Nicht weltlesbar: DB, Uploads, Dokumente. Die Gruppe www-data behält Lesezugriff
# (ein Pull-Backup-User liest über diese Gruppe).
chmod 750 /var/lib/teamwerk
chmod -R o-rwx /var/lib/teamwerk

# Spielvideo-Ablage (separater Storage, vor produktiver Nutzung manuell
# erweitern — eigener Datenträger unter /storage). Disk-Guard prüft free(/storage).
mkdir -p /storage/videos/{uploads,raw,processed}
chown -R www-data:www-data /storage/videos
# SpielWERK-Analysen (spielwerk-analyse): mit den Videos auf demselben Datenträger.
mkdir -p /storage/video-analyses
chown www-data:www-data /storage/video-analyses

# ---------------------------------------------------------------------------
# 3. Env-Datei mit Platzhaltern (nur anlegen, wenn nicht vorhanden)
# ---------------------------------------------------------------------------
if [ ! -f /etc/teamwerk/env ]; then
    mkdir -p /etc/teamwerk
    JWT_SECRET=$(openssl rand -hex 32)
    METRICS_TOKEN=$(openssl rand -hex 32)
    # Pflicht in Prod (config.Load bricht sonst ab): signiert die HLS-Stream-Tokens.
    VIDEO_STREAM_SECRET=$(openssl rand -hex 32)
    # Zero-Knowledge (Modell B): Bank-/SEPA-PII wird ausschließlich clientseitig ver-/
    # entschlüsselt. Der Server hält KEINEN Entschlüsselungsschlüssel (kein FIELD_ENCRYPTION_KEY).
    cat > /etc/teamwerk/env <<EOF
PORT=8080
# Nur Loopback: nginx auf demselben Host ist der einzige Zugang. Offen auf
# allen Schnittstellen umginge ein Direktzugriff auf den Port nginx samt
# Rate-Limit und TLS.
LISTEN_HOST=127.0.0.1
BASE_URL=https://REPLACE_WITH_DOMAIN
DB_PATH=/var/lib/teamwerk/teamwerk.db
# Strict-Transport-Security-Header. Bleibt false, solange nur das selbstsignierte
# Zertifikat aus Schritt 5 aktiv ist — erst nach Domain+Certbot (siehe Runbook)
# manuell auf true setzen oder mit \`make deploy\` nachziehen lassen.
HSTS_ENABLED=false
UPLOAD_DIR=/var/lib/teamwerk/uploads
FILES_DIR=/var/lib/teamwerk/files
MEDIA_DIR=/var/lib/teamwerk/media
MATCH_REPORT_IMAGE_DIR=/var/lib/teamwerk/match-report-images
BEITRAGSLAUF_DIR=/var/lib/teamwerk/beitragslauf-protokolle
# Trainingsnachweise. Muss absolut gesetzt sein: der relative Default
# (./storage/training-diary) liegt unter WorkingDirectory=/usr/local/bin und ist
# für www-data nicht anlegbar — der Prozess käme nicht hoch.
TRAINING_DIARY_DIR=/var/lib/teamwerk/training-diary
BWHV_REPORT_DIR=/var/lib/teamwerk/bwhv-reports
# Binaries des Video-Encoder-Tools (make publish-encoder / Release-Job). Kein Backup nötig.
VIDEO_ENCODER_DIR=/var/lib/teamwerk/video-encoder
# Aktivitätsprotokoll, eigene Datei — nicht im Backup (Speicherdauer 90 Tage).
AUDIT_DB_PATH=/var/lib/teamwerk/audit.db
BWHV_ORG_ID=0
# Vereinsidentität (ohne Werte: neutraler „Beispielverein“)
CLUB_NAME="REPLACE_WITH_CLUB_NAME"
CLUB_SHORT=
CLUB_HOMEPAGE_URL=
SUPPORT_EMAIL=REPLACE_WITH_SUPPORT_EMAIL
JWT_SECRET=$JWT_SECRET
VIDEO_STREAM_SECRET=$VIDEO_STREAM_SECRET
SMTP_HOST=REPLACE_WITH_SMTP_HOST
SMTP_PORT=587
SMTP_USER=REPLACE_WITH_SMTP_USER
SMTP_PASS=REPLACE_WITH_SMTP_PASSWORD
SMTP_FROM="TeamWERK <REPLACE_WITH_SENDER_ADDRESS>"
# Push-Notifications — Keys mit \`teamwerk gen-vapid\` erzeugen
VAPID_PUBLIC_KEY=REPLACE_WITH_VAPID_PUBLIC
VAPID_PRIVATE_KEY=REPLACE_WITH_VAPID_PRIVATE
# Kontakt für den Push-Dienst; leer = SUPPORT_EMAIL
VAPID_EMAIL=
# Monitoring
LOG_FORMAT=json
METRICS_TOKEN=$METRICS_TOKEN
EOF
    chmod 600 /etc/teamwerk/env
    echo "⚠️  /etc/teamwerk/env angelegt — REPLACE_*-Werte ersetzen!"
fi

# ---------------------------------------------------------------------------
# 4. systemd-Service
# ---------------------------------------------------------------------------
cp teamwerk.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable teamwerk

# ---------------------------------------------------------------------------
# 5. Self-signed Cert (Übergang bis Domain + Certbot)
# ---------------------------------------------------------------------------
mkdir -p /etc/ssl/teamwerk
if [ ! -f /etc/ssl/teamwerk/cert.pem ]; then
    openssl req -x509 -nodes -days 3650 -newkey rsa:2048 \
        -keyout /etc/ssl/teamwerk/key.pem \
        -out /etc/ssl/teamwerk/cert.pem \
        -subj "/CN=$DOMAIN"
fi

# ---------------------------------------------------------------------------
# 6. Nginx vhost
# ---------------------------------------------------------------------------
# SKIP_NGINX=1 überspringt diesen Block (z. B. weil der Aufrufer — etwa
# bootstrap-new-server.sh — die vhost-Config selbst mit passender Domain +
# Cert-Pfaden setzt). Die gerenderte Site erwartet ein Let's-Encrypt-Zertifikat
# für $DOMAIN, das auf einem frischen VPS noch fehlt (Runbook: erst certbot).
if [ "${SKIP_NGINX:-0}" != "1" ]; then
    cp rendered/nginx-teamwerk.conf "/etc/nginx/sites-available/$DOMAIN"
    ln -sf "/etc/nginx/sites-available/$DOMAIN" "/etc/nginx/sites-enabled/$DOMAIN"
    nginx -t
    systemctl enable nginx
    if systemctl is-active --quiet nginx; then
        systemctl reload nginx
    else
        systemctl start nginx
    fi
else
    echo "SKIP_NGINX=1 gesetzt — vhost-Config bleibt Sache des Aufrufers."
    systemctl enable nginx
fi

# ---------------------------------------------------------------------------
# 7. Scheduler-Wrapper (lädt Env, pingt optional einen Heartbeat bei Erfolg)
# ---------------------------------------------------------------------------
# Heartbeat: steht in /etc/teamwerk/heartbeat-url eine URL (Totmann-Monitor
# eines beliebigen Anbieters), ruft der Wrapper sie nach jedem erfolgreichen
# Lauf auf. Ohne Datei passiert nichts.

cat > /usr/local/bin/teamwerk-scheduler.sh <<'EOF'
#!/bin/bash
# Wrapper für cron — lädt Env aus /etc/teamwerk/env und pingt einen
# optionalen Heartbeat nur bei erfolgreichem scheduler:run.
# Der Cron läuft in der root-Crontab (die Env-Datei ist root-only), der
# Scheduler selbst aber als www-data wie der Server: Dateien, die er anlegt
# (BWHV-PDFs, .poll.lock), müssen dem Server und dem Backup-User
# (Gruppe www-data) lesbar bleiben. Als root angelegt brach
# das externe Backup an ihnen ab (rsync code 23).
# flock: dauert ein Lauf länger als eine Minute (Push-Fan-out, BWHV-Abruf),
# startet cron sonst den nächsten daneben. Ein belegter Lock überspringt den
# Tick ohne Heartbeat — den sendet der laufende Lauf selbst.
set -e
set -a
. /etc/teamwerk/env
set +a
rc=0
/usr/bin/flock -n -E 75 /run/teamwerk-scheduler.lock \
    /usr/sbin/runuser -u www-data -- /usr/local/bin/teamwerk scheduler:run || rc=$?
if [ "$rc" -eq 75 ]; then
    echo "$(date -Is) scheduler:run läuft noch, Tick übersprungen"
    exit 0
fi
[ "$rc" -eq 0 ] || exit "$rc"
HEARTBEAT_URL=$(cat /etc/teamwerk/heartbeat-url 2>/dev/null || true)
if [ -n "$HEARTBEAT_URL" ] && [ "${HEARTBEAT_URL#REPLACE_}" = "$HEARTBEAT_URL" ]; then
    curl -fsS --retry 3 "$HEARTBEAT_URL" > /dev/null
fi
EOF
chmod +x /usr/local/bin/teamwerk-scheduler.sh

# ---------------------------------------------------------------------------
# 8. Cronjob (idempotent)
# ---------------------------------------------------------------------------
CRONJOB="* * * * * /usr/local/bin/teamwerk-scheduler.sh >> /var/log/teamwerk-scheduler.log 2>&1"
# `crontab -l` returned 1 auf einem User ohne bestehendes Crontab — unter
# `set -eo pipefail` bricht das den Skript-Ablauf ab. `|| echo ""` neutralisiert.
EXISTING_CRON="$(crontab -l 2>/dev/null || echo "")"
if ! echo "$EXISTING_CRON" | grep -qF "/usr/local/bin/teamwerk-scheduler.sh"; then
    { echo "$EXISTING_CRON" | grep -v "/usr/local/bin/teamwerk scheduler:run" || true; echo "$CRONJOB"; } | crontab -
fi

# ---------------------------------------------------------------------------
# 9. Logrotate (Scheduler-Log)
# ---------------------------------------------------------------------------
cat > /etc/logrotate.d/teamwerk <<'EOF'
/var/log/teamwerk-scheduler.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    copytruncate
}
EOF

# ---------------------------------------------------------------------------
# 10. Serverseitiges tägliches Backup (DB + Storage, 14 Tage Retention)
# ---------------------------------------------------------------------------
# Ergänzt ein externes Pull-Backup (`make backup`/`make backup-files` oder ein
# eigenes Offsite-Skript) um einen lokalen Snapshot direkt auf dem VPS. Kein
# Ersatz für Offsite-Backups. Skript-Quelle: deploy/backup-cron.sh (liegt per rsync neben
# diesem Setup-Skript unter ~/.teamwerk-stage/teamwerk-deploy/, siehe Makefile `setup-vps`).
mkdir -p /var/backups/teamwerk
cp backup-cron.sh /usr/local/bin/teamwerk-backup.sh
chmod +x /usr/local/bin/teamwerk-backup.sh

BACKUP_CRONJOB="30 3 * * * /usr/local/bin/teamwerk-backup.sh >> /var/log/teamwerk-backup.log 2>&1"
EXISTING_BACKUP_CRON="$(crontab -l 2>/dev/null || echo "")"
if ! echo "$EXISTING_BACKUP_CRON" | grep -qF "/usr/local/bin/teamwerk-backup.sh"; then
    { echo "$EXISTING_BACKUP_CRON"; echo "$BACKUP_CRONJOB"; } | crontab -
fi

cat > /etc/logrotate.d/teamwerk-backup <<'EOF'
/var/log/teamwerk-backup.log {
    weekly
    rotate 4
    compress
    delaycompress
    missingok
    notifempty
    copytruncate
}
EOF

# ---------------------------------------------------------------------------
# 11. Optionale Betriebs-Erweiterung (Monitoring, Log-/Metrik-Versand)
# ---------------------------------------------------------------------------
# Wird nicht mitgeliefert: Wer Monitoring betreibt, legt ein eigenes
# setup-monitoring.sh neben dieses Skript (z. B. aus seinem Ops-Repository).
if [ -f setup-monitoring.sh ]; then
    bash setup-monitoring.sh
fi

# ---------------------------------------------------------------------------
echo ""
echo "✅ VPS-Setup abgeschlossen."
echo ""
echo "Nächste Schritte:"
echo "  1. /etc/teamwerk/env editieren — alle REPLACE_*-Werte ersetzen"
echo "     VAPID-Keys erzeugen: /usr/local/bin/teamwerk gen-vapid (nach erstem Deploy)"
echo "  2. Optional: /etc/teamwerk/heartbeat-url mit der URL eines Totmann-Monitors füllen"
echo "  4. Lokal: make deploy"
echo "  5. Auf VPS: /usr/local/bin/teamwerk migrate up --db /var/lib/teamwerk/teamwerk.db"
echo "  6. Admin anlegen: make create-admin-remote EMAIL=… PASSWORD=… NAME=…"
echo "  7. Smoke-Test: curl https://<DOMAIN>/api/healthz"
echo ""
echo "Hinweis: Self-signed Zertifikat aktiv — Domain + Certbot separat einrichten."
