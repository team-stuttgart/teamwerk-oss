#!/usr/bin/env bash
# =============================================================================
# TeamWERK — Host-Härtung des VPS (Debian/Ubuntu), idempotent
# =============================================================================
#
# Ergänzt setup-vps.sh um den Schutz des Hosts selbst. setup-vps.sh richtet die
# Anwendung ein; dieses Skript sorgt dafür, dass der Server darunter nicht die
# schwächste Stelle ist:
#
#   1. unattended-upgrades   Sicherheitsupdates täglich automatisch
#   2. ufw                   eingehend nur SSH, HTTP, HTTPS (8080/8081 bleiben zu)
#   3. sshd                  nur Schlüssel, root nur per Schlüssel, wenige Versuche
#   4. fail2ban              sperrt IPs bei SSH-Brute-Force, bei wiederholten
#                            429 des nginx-Login-Limits und Wiederholungstäter
#   5. sysctl                Netz-Härtung (SYN-Cookies, keine Redirects, rp_filter)
#   6. nginx                 server_tokens off (keine Versionsangabe)
#   7. auditd                Wächter auf Secrets, Binaries, sudoers und SSH-Config
#
# Aufruf auf dem VPS (als root, aus dem Deploy-Staging):
#   sudo bash harden-host.sh                 # alles
#   sudo SKIP_SSH=1 bash harden-host.sh      # sshd unangetastet lassen
#   sudo SSH_PORT=2222 bash harden-host.sh   # abweichender SSH-Port
#   sudo AUTO_REBOOT_TIME=04:30 bash harden-host.sh  # Neustart nach Kernel-Updates
# Vom Entwicklungsrechner: make harden-host (ENV=prod|beta ist egal, ein Host).
#
# Selbstaussperrung: Bevor Passwort-Login abgeschaltet wird, prüft das Skript,
# dass der aufrufende Admin (SUDO_USER, sonst root) einen nicht leeren
# authorized_keys hat, und dass `sshd -t` die neue Konfiguration akzeptiert.
# Sonst bleibt sshd unverändert und das Skript meldet es. Die laufende
# SSH-Sitzung bleibt in jedem Fall bestehen; erst eine neue Anmeldung testet
# die Regeln. Deshalb: zweites Terminal offen halten und dort neu anmelden,
# bevor die erste Sitzung geschlossen wird.
#
# In einem Container (Test) werden Dienste nicht gestartet und ufw nicht
# aktiviert; Konfigurationen werden trotzdem geschrieben und geprüft.
# =============================================================================

set -euo pipefail

SSH_PORT="${SSH_PORT:-22}"
SKIP_SSH="${SKIP_SSH:-0}"
# Uhrzeit (HH:MM, Zeitzone des Hosts) für den automatischen Neustart nach
# Updates, die ihn verlangen (Kernel, libc, dbus). Leer = kein Neustart.
AUTO_REBOOT_TIME="${AUTO_REBOOT_TIME:-}"
ADMIN_USER="${SUDO_USER:-root}"

log() { printf '==> %s\n' "$*"; }
warn() { printf 'WARN: %s\n' "$*" >&2; }

[ "$(id -u)" -eq 0 ] || { echo "Bitte als root ausführen (sudo)." >&2; exit 1; }

in_container=0
if [ -f /.dockerenv ] || grep -qa 'container=' /proc/1/environ 2>/dev/null; then
    in_container=1
fi
have_systemd=0
if [ "$in_container" -eq 0 ] && command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
    have_systemd=1
fi
svc() { # svc <aktion> <dienst>
    if [ "$have_systemd" -eq 1 ]; then systemctl "$1" "$2"; fi
}

export DEBIAN_FRONTEND=noninteractive

# ---------------------------------------------------------------------------
log "Pakete"
# ---------------------------------------------------------------------------
apt-get update -qq
apt-get install -y -qq unattended-upgrades apt-listchanges ufw fail2ban python3-systemd auditd audispd-plugins >/dev/null

# ---------------------------------------------------------------------------
log "1. Automatische Sicherheitsupdates"
# ---------------------------------------------------------------------------
cat > /etc/apt/apt.conf.d/20auto-upgrades <<'EOF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APT::Periodic::AutocleanInterval "7";
EOF
# Neustart nur mit AUTO_REBOOT_TIME: ohne ihn greifen Kernel-Updates erst beim
# nächsten manuellen Reboot (Bedarf zeigt /var/run/reboot-required). Mit ihm
# startet der Host zur angegebenen Uhrzeit neu, aber nur, wenn ein Update es
# verlangt; der Dienst ist dann 1-2 Minuten weg.
if [ -n "$AUTO_REBOOT_TIME" ]; then
    [[ "$AUTO_REBOOT_TIME" =~ ^([01][0-9]|2[0-3]):[0-5][0-9]$ ]] \
        || { echo "AUTO_REBOOT_TIME muss HH:MM sein, nicht '$AUTO_REBOOT_TIME'." >&2; exit 1; }
    auto_reboot=true
else
    auto_reboot=false
    AUTO_REBOOT_TIME=now
fi
cat > /etc/apt/apt.conf.d/52teamwerk-unattended <<EOF
// Verwaltet von harden-host.sh (TeamWERK).
Unattended-Upgrade::Automatic-Reboot "${auto_reboot}";
Unattended-Upgrade::Automatic-Reboot-WithUsers "true";
Unattended-Upgrade::Automatic-Reboot-Time "${AUTO_REBOOT_TIME}";
Unattended-Upgrade::Remove-Unused-Dependencies "true";
EOF
[ "$auto_reboot" = true ] && log "Automatischer Neustart bei Bedarf um ${AUTO_REBOOT_TIME}" \
    || warn "Kein automatischer Neustart (AUTO_REBOOT_TIME leer)"

# ---------------------------------------------------------------------------
log "2. Firewall (ufw): eingehend nur SSH, HTTP, HTTPS"
# ---------------------------------------------------------------------------
ufw --force default deny incoming >/dev/null
ufw --force default allow outgoing >/dev/null
# allow statt limit: ufw limit erlaubt nur 6 Verbindungen in 30 s je IP, make
# deploy (eine SSH-Verbindung je Env-Schlüssel) und das Pull-Backup öffnen
# deutlich mehr. Brute-Force fängt fail2ban (sshd-Jail) ab, Passwörter gibt es
# nach Schritt 3 ohnehin keine mehr.
ufw allow "${SSH_PORT}/tcp" comment 'SSH' >/dev/null
ufw allow 80/tcp comment 'HTTP (ACME, Redirect)' >/dev/null
ufw allow 443/tcp comment 'HTTPS' >/dev/null
if [ "$in_container" -eq 1 ]; then
    warn "Container: ufw wird nicht aktiviert"
else
    ufw --force enable >/dev/null
fi

# ---------------------------------------------------------------------------
log "3. SSH: nur Schlüssel"
# ---------------------------------------------------------------------------
# 00-: sshd nimmt den ERSTEN Wert; Cloud-Images bringen z. B.
# 50-cloud-init.conf mit PasswordAuthentication yes mit, das sonst gewönne.
ssh_dropin=/etc/ssh/sshd_config.d/00-teamwerk-hardening.conf
rm -f /etc/ssh/sshd_config.d/50-teamwerk-hardening.conf
if [ "$SKIP_SSH" = "1" ]; then
    warn "SKIP_SSH=1: sshd bleibt unverändert"
else
    admin_home=$(getent passwd "$ADMIN_USER" | cut -d: -f6)
    if [ -z "$admin_home" ] || [ ! -s "$admin_home/.ssh/authorized_keys" ]; then
        warn "Kein authorized_keys für $ADMIN_USER — Passwort-Login bleibt an (Selbstaussperrung vermeiden)"
    else
        mkdir -p /etc/ssh/sshd_config.d
        cat > "$ssh_dropin.new" <<EOF
# TeamWERK-Härtung (deploy/harden-host.sh)
Port ${SSH_PORT}
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin prohibit-password
PubkeyAuthentication yes
MaxAuthTries 3
LoginGraceTime 30
X11Forwarding no
AllowAgentForwarding no
PermitEmptyPasswords no
ClientAliveInterval 300
ClientAliveCountMax 2
EOF
        mv "$ssh_dropin.new" "$ssh_dropin"
        mkdir -p /run/sshd
        if sshd -t; then
            # Wirksamkeit prüfen statt annehmen: eine vorrangige Einstellung
            # (Include-Reihenfolge, Match-Blöcke) würde den Drop-in aushebeln.
            eff=$(sshd -T 2>/dev/null)
            if ! grep -qx 'passwordauthentication no' <<<"$eff" \
                || ! grep -qx 'kbdinteractiveauthentication no' <<<"$eff" \
                || ! grep -qE '^permitrootlogin (prohibit-password|without-password)$' <<<"$eff"; then
                echo "FEHLER: sshd übernimmt die Härtung nicht (vorrangige Einstellung?):" >&2
                grep -E '^(passwordauthentication|kbdinteractiveauthentication|permitrootlogin) ' <<<"$eff" >&2
                exit 1
            fi
            svc reload ssh || svc reload sshd || true
        else
            warn "sshd -t lehnt die Konfiguration ab — Drop-in entfernt"
            rm -f "$ssh_dropin"
        fi
    fi
fi

# ---------------------------------------------------------------------------
log "4. fail2ban: SSH, nginx-Login-Limit, Wiederholungstäter"
# ---------------------------------------------------------------------------
# nginx-limit-req: nginx schreibt bei abgelehntem limit_req („limiting requests“)
# eine Fehlerzeile. Wer das Login-Limit der Auth-Routen dauerhaft reißt, wird
# auf Firewall-Ebene gesperrt, bevor er die App überhaupt erreicht.
cat > /etc/fail2ban/jail.d/teamwerk.local <<EOF
[DEFAULT]
bantime  = 1h
findtime = 10m
maxretry = 5
banaction = ufw
backend = systemd

[sshd]
enabled = true
port    = ${SSH_PORT}

[nginx-limit-req]
enabled  = true
backend  = auto
port     = http,https
logpath  = /var/log/nginx/error.log
maxretry = 10

[recidive]
enabled  = true
backend  = systemd
bantime  = 1w
findtime = 1d
maxretry = 3
EOF
# fail2ban schreibt ins Journal: Bans erreichen so das Log-Shipping (Vector
# liest journald), und das Recidive-Jail liest sie von dort.
cat > /etc/fail2ban/fail2ban.d/teamwerk.local <<'EOF2'
[Definition]
logtarget = SYSTEMD-JOURNAL
EOF2
touch /var/log/nginx/error.log 2>/dev/null || { mkdir -p /var/log/nginx && touch /var/log/nginx/error.log; }
fail2ban-client -t >/dev/null
svc enable fail2ban
svc restart fail2ban

# ---------------------------------------------------------------------------
log "5. Kernel-Netz-Härtung (sysctl)"
# ---------------------------------------------------------------------------
cat > /etc/sysctl.d/60-teamwerk-hardening.conf <<'EOF'
net.ipv4.tcp_syncookies = 1
net.ipv4.conf.all.rp_filter = 1
net.ipv4.conf.default.rp_filter = 1
net.ipv4.conf.all.accept_redirects = 0
net.ipv4.conf.default.accept_redirects = 0
net.ipv6.conf.all.accept_redirects = 0
net.ipv6.conf.default.accept_redirects = 0
net.ipv4.conf.all.send_redirects = 0
net.ipv4.conf.all.accept_source_route = 0
net.ipv6.conf.all.accept_source_route = 0
net.ipv4.conf.all.log_martians = 1
net.ipv4.icmp_echo_ignore_broadcasts = 1
kernel.kptr_restrict = 2
kernel.dmesg_restrict = 1
fs.protected_symlinks = 1
fs.protected_hardlinks = 1
EOF
if [ "$in_container" -eq 0 ]; then
    sysctl -q --system
fi

# ---------------------------------------------------------------------------
log "6. nginx: keine Versionsangabe"
# ---------------------------------------------------------------------------
if [ -d /etc/nginx/conf.d ]; then
    echo 'server_tokens off;' > /etc/nginx/conf.d/teamwerk-hardening.conf
    if nginx -t 2>/dev/null; then
        svc reload nginx
    else
        warn "nginx -t schlägt fehl — server_tokens-Datei entfernt"
        rm -f /etc/nginx/conf.d/teamwerk-hardening.conf
    fi
fi

# ---------------------------------------------------------------------------
log "7. auditd: Wächter auf Secrets, Binaries, Zugänge"
# ---------------------------------------------------------------------------
# Leichtgewichtig für 1 GB RAM: nur Schreibzugriffe und Attributänderungen auf
# wenige Pfade. Auswertung: ausearch -k teamwerk-secrets (bzw. -bin, -access).
mkdir -p /etc/audit/rules.d
cat > /etc/audit/rules.d/60-teamwerk.rules <<'EOF'
-w /etc/teamwerk/ -p wa -k teamwerk-secrets
-w /etc/teamwerk-beta/ -p wa -k teamwerk-secrets
-w /usr/local/bin/ -p wa -k teamwerk-bin
-w /etc/systemd/system/ -p wa -k teamwerk-bin
-w /etc/sudoers -p wa -k teamwerk-access
-w /etc/sudoers.d/ -p wa -k teamwerk-access
-w /etc/ssh/sshd_config -p wa -k teamwerk-access
-w /etc/ssh/sshd_config.d/ -p wa -k teamwerk-access
-w /root/.ssh/ -p wa -k teamwerk-access
-w /etc/passwd -p wa -k teamwerk-access
-w /etc/shadow -p wa -k teamwerk-access
-w /etc/crontab -p wa -k teamwerk-access
-w /var/spool/cron/ -p wa -k teamwerk-access
EOF
# Audit-Ereignisse zusätzlich ins Syslog/Journal (audisp-syslog), damit das
# Log-Shipping sie ohne Leserecht auf /var/log/audit sieht.
if [ -f /etc/audit/plugins.d/syslog.conf ]; then
    sed -i 's/^active = .*/active = yes/' /etc/audit/plugins.d/syslog.conf
fi
if [ "$have_systemd" -eq 1 ]; then
    augenrules --load >/dev/null 2>&1 || warn "augenrules --load fehlgeschlagen"
    svc enable auditd
    svc restart auditd || warn "auditd-Neustart fehlgeschlagen"
fi

# ---------------------------------------------------------------------------
log "Fertig"
# ---------------------------------------------------------------------------
cat <<EOF
Prüfen:
  ufw status verbose
  fail2ban-client status
  sshd -T | grep -E 'passwordauthentication|permitrootlogin|maxauthtries'
  auditctl -l | grep teamwerk
Neue SSH-Sitzung in einem zweiten Terminal testen, bevor diese geschlossen wird.
EOF
[ -f /var/run/reboot-required ] && warn "Reboot ausstehend (/var/run/reboot-required)" || true
