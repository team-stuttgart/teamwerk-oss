# Server-Migrations-Runbook

Wiederkehrende Anleitung für den Umzug einer TeamWERK-Instanz von einem VPS
(**Quelle**, `REMOTE`) auf einen anderen VPS (**Ziel**, `REMOTE_NEW`) — konkret
z. B. für den Wechsel `alt.example.org` → `teamwerk.example.org`,
aber generisch verwendbar für Provider-Wechsel, Disaster-Recovery-Übung oder
Staging-Auffrischung.

Der Ablauf ist in drei Skript-Phasen und dazwischen manuelle Schritte
gegliedert. Alle Skript-Teile stecken in drei Makefile-Targets:

- `make server-bootstrap NEW_REMOTE=<alias>` — einmaliger Aufbau des Ziel-Hosts
- `make server-sync-data NEW_REMOTE=<alias>` — beliebig oft wiederholbarer DB-/Storage-Sync
- `make server-cutover NEW_REMOTE=<alias>` — finaler Umschalter (Alt-Host → 301)

---

## 0. Vorbereitung

**Ziel-VPS**: Ubuntu 24.04 LTS, mind. 1 GB RAM, ausreichend Disk (10 GB reichen NICHT für
produktiven Video-Betrieb; Videos auf einen eigenen Datenträger unter `/storage`), Root-SSH offen.

**Lokal (Entwickler-Laptop):**

1. SSH-Alias für Ziel-VPS in `~/.ssh/config`:
   ```
   Host teamwerkNeu
     HostName 203.0.113.10
     User root
     IdentityFile ~/.ssh/id_ed25519
   ```
   Test: `ssh teamwerkNeu "uname -a"`.

2. `.env` ergänzen um:
   ```
   REMOTE_NEW=teamwerkNeu
   REMOTE_NEW_DIR=/usr/local/bin
   BASE_URL_NEW=https://teamwerk.example.org
   ```
   `REMOTE`, `REMOTE_DIR`, `BASE_URL` (die Quelle) bleiben wie sie sind — sie
   werden bis zum Cutover weiter für Prod-Deploys genutzt.

**Ziel-VPS provisioniert?** Wenn nein, egal — `server-bootstrap` führt
`setup-vps.sh` idempotent mit aus.

---

## 1. Bootstrap (einmalig)

```bash
make server-bootstrap NEW_REMOTE=teamwerkNeu
```

Was passiert:

1. `setup-vps.sh` läuft auf Ziel (Nginx, systemd, Cron, Self-signed Cert; dazu ein eigenes `setup-monitoring.sh`, falls vorhanden).
2. `/etc/teamwerk/env` wird von Quelle nach Ziel geklont, `BASE_URL` auf
   `BASE_URL_NEW` umgeschrieben. Alle Secrets (`JWT_SECRET`, `VAPID_*`,
   `SMTP_*`, `VIDEO_STREAM_SECRET`, `METRICS_TOKEN`) bleiben identisch.
3. Weitere Konfigurationsdateien aus `/etc/teamwerk` (z. B. `heartbeat-url`
   oder Monitoring-Tokens) werden mitkopiert.
4. Ziel-Service wird gestoppt (falls bereits vorhanden).
5. `sqlite3 .backup` auf Quelle → Snapshot per SSH-Pipe nach Ziel-DB-Pfad.
6. Storage-Ordner (`uploads`, `files`, `videos`, `beitragslauf-protokolle`) via
   rsync direkt zwischen Remotes (Fallback: über Entwickler-Disk).
7. Owner-Fix `chown -R www-data:www-data` auf Ziel.
8. `make deploy` gegen Ziel-Host (Binary, `migrate up`, Service-Start).
9. Smoke-Test `/api/healthz` über IP + Host-Header.

**Ergebnis prüfen:**

```bash
# Health über IP + Host-Header (DNS ist noch nicht umgestellt)
ssh teamwerkNeu "curl -k -s -H 'Host: teamwerk.example.org' https://localhost/api/healthz"
# → {"status":"ok","db":"ok",...}

# Env-Rewrite
ssh teamwerkNeu "sudo grep '^BASE_URL=' /etc/teamwerk/env"
# → BASE_URL=https://teamwerk.example.org

# Journal
ssh teamwerkNeu "journalctl -u teamwerk -n 30 --no-pager"
```

---

## 2. Testphase (Tage bis Wochen)

Ziel: der Betreuer testet die neue Instanz gründlich, während die produktive
Nutzung noch auf der alten läuft. Voraussetzung: **normale Nutzer landen nicht
zufällig auf dem Ziel-Host** — sonst driften die DBs auseinander.

**Empfehlung: lokale `/etc/hosts`-Zeile beim Betreuer**, damit der Browser des
Betreuers auf die IP zeigt, aber sonst niemand:

```
203.0.113.10  teamwerk.example.org
```

DNS-A-Record im Provider-Panel **noch nicht** setzen. Kein Domain-Sharing mit
Kollegen.

**Beim Testen frische Produktions-Daten holen** (jederzeit wiederholbar, plättet
alle Testdaten auf dem Ziel):

```bash
make server-sync-data NEW_REMOTE=teamwerkNeu
# Bestätigungsdialog: „…überschreibt Testdaten…, ok? [y/N]"
```

**Was wird getestet:**

- Login mit realem Account (JWT bleibt gültig, weil `JWT_SECRET` identisch).
- **Bankdaten-Tresor** entsperren und einen Datensatz entschlüsseln. Wenn das
  klappt, sitzt die Zero-Knowledge-Verschlüsselung (`clubs.group_private_key_enc`
  ist byte-genau übertragen). Wenn nicht: **stopp**, nachprüfen ob der
  DB-Snapshot vollständig war und ob der Tresor mit derselben Passphrase
  aufgeht wie auf der Produktion.
- Fee-Run (SEPA-XML) im Browser durchspielen (nicht bestätigen).
- Kalender, Dienstbörse, Chat einmal laden.
- Ein Test-Push senden: `make push-test-remote USER=<id> TITLE=Test BODY=Testcut REMOTE=teamwerkNeu` (kommt beim User an? Bei alter PWA vermutlich **nicht**, weil dessen Subscription auf die alte Origin registriert ist — das ist erwartet und wird nach Cutover per HTTP-410-Cleanup aufgeräumt).

---

## 3. DNS-Umstellung und TLS

**Wenn Testphase abgeschlossen ist** — nicht früher, sonst laufen Nutzer schon
auf den Ziel-Host und ihre Änderungen gehen beim `server-sync-data` verloren.

1. Provider-Panel: A-Record `teamwerk.example.org` → `203.0.113.10`
   setzen (TTL kann klein bleiben, wenn Provider das erlaubt — 300s reichen).
2. Warten auf DNS-Propagation, in der Regel 15 min bis 1h.
   ```bash
   dig +short teamwerk.example.org
   # → 203.0.113.10
   ```
3. Certbot auf Ziel:
   ```bash
   ssh teamwerkNeu "certbot --nginx -d teamwerk.example.org --non-interactive --agree-tos -m admin@example.org"
   ```
4. Test:
   ```bash
   curl -sSf https://teamwerk.example.org/api/healthz
   # → {"status":"ok",…}
   ```

Die Instanz ist jetzt öffentlich unter der neuen Domain erreichbar. Die alte
Domain zeigt (bis zum Cutover) weiter die Produktion.

Optional: **lokale `/etc/hosts`-Zeile jetzt löschen**, damit der Betreuer auch
über echten DNS testet.

---

## 4. Cutover (finaler Umschalter)

**Vorprüfung** — kein Wegwerf-VPS für Trockenlauf verfügbar, deshalb vor dem
`server-cutover`-Lauf einmal manuell verifizieren:

```bash
# 4a. Nginx-Config-Dateiname auf Alt-Host — muss zu SOURCE_DOMAIN passen
ssh <alter-remote> "ls /etc/nginx/sites-available/"
# → alt.example.org (die Datei, die überschrieben wird)

# 4b. Cert-Pfad existiert
ssh <alter-remote> "sudo certbot certificates"
# → /etc/letsencrypt/live/alt.example.org/fullchain.pem
#   (bei -0001-Suffix vor Deploy die Redirect-Config anpassen)

# 4c. Redirect-Config lokal ausrendern und lesen
sed 's|{{SOURCE_DOMAIN}}|alt.example.org|g; s|{{NEW_BASE_URL}}|https://teamwerk.example.org|g' deploy/nginx-redirect.conf | less

# 4d. Extra DB-Backup direkt vor dem Umschalten
make backup && make backup-files
```

Erst wenn 4a–4d ok sind:

```bash
make server-cutover NEW_REMOTE=teamwerkNeu
```

Was passiert (nach Bestätigung `[y/N]`):

1. Frischer `server-sync-data`-Lauf (letzte Änderungen von Quelle → Ziel).
2. Alt-Host: `teamwerk`-Service stoppen und disable.
3. Alt-Host: Backup der Nginx-Config nach
   `/etc/nginx/sites-available/<domain>.<ISO-timestamp>.bak`.
4. Alt-Host: `deploy/nginx-redirect.conf` deployen (mit ersetzten Platzhaltern).
5. `nginx -t` + `systemctl reload nginx`.
6. Verifikation: `curl -sI` auf Alt-Host liefert `301` mit `Location:` neue Domain.

**Verifikation von außen:**

```bash
curl -sI https://alt.example.org/beliebiger/pfad
# → HTTP/2 301
# → location: https://teamwerk.example.org/beliebiger/pfad
# → cache-control: no-store

curl -sI https://alt.example.org/api/healthz
# → HTTP/2 301  (nicht 200 — sonst greift Redirect nicht für API)
```

---

## 5. Nachpflege

- **Externe Monitore:**
  - Uptime-Monitor umhängen: URL `https://alt.example.org/api/healthz`
    → `https://teamwerk.example.org/api/healthz`. Erwartungs-Keyword
    `"db":"ok"` unverändert.
  - Heartbeat-URL: **nichts ändern** — dieselbe Datei `/etc/teamwerk/heartbeat-url`
    liegt auf dem Ziel und der Scheduler-Cron dort meldet sich beim selben
    Monitor.
  - Log-/Metrik-Versand: **nichts ändern**, wenn die Tokens in `/etc/teamwerk`
    liegen — sie wurden mitkopiert.
- **Externes Offsite-/Pull-Backup** (falls eingerichtet — ein Skript, das von
  außen per SSH **vom** VPS zieht): ein neuer Ziel-Host hat eine neue
  SSH-Host-Identität und eine frisch geschriebene Config; `setup-vps.sh` kennt
  das instanz-spezifische Backup **nicht**. Es läuft nach dem Cutover sonst
  stumm ins Leere — auffällig erst, wenn das Archiv gebraucht wird. Deshalb aktiv
  prüfen:
  - Backup-User + dessen `authorized_keys` auf dem **Ziel** wieder angelegt
    (least-privilege, derselbe Key wie auf der Quelle).
  - Lese-Berechtigung des Backup-Users auf Config/DB wiederhergestellt: eine frisch
    geschriebene `/etc/teamwerk/env` steht auf `600 root` und schließt jede
    zusätzliche Lese-ACL aus, bis sie erneut gesetzt wird (`setfacl -m u:<user>:r …`).
  - SSH-Ziel/Alias des Backup-Jobs auf den neuen Host umgestellt **und** die
    `known_hosts` des Backup-Hosts um den neuen Host-Key ergänzt — sonst bricht
    der erste Pull an der Host-Key-Prüfung ab.
  - **Erst-Lauf aktiv verifizieren** statt abwarten: einen Backup-Lauf von Hand
    anstoßen und den Erfolgs-Heartbeat (bzw. die Log-Zeile und das frische Archiv
    am Ziel des Backups) kontrollieren.
- **User-Kommunikation** (via bevorzugtem Kanal — Vorstandsansage oder
  Push-Broadcast von der neuen Domain aus):
  - „TeamWERK ist umgezogen: neue URL ist **teamwerk.example.org**."
  - „Bookmarks werden automatisch weitergeleitet."
  - „Wichtig für Smartphone-Nutzer mit App-Icon: die alte PWA im Homescreen
    zeigt weiter auf die alte URL. Bitte **die alte PWA löschen**, die neue
    URL im Browser öffnen und **‚Zum Homescreen hinzufügen'** erneut. Danach
    Push-Benachrichtigungen neu erlauben."
- **Push-Subscriptions:** die alten Endpoints in `push_subscriptions` sind auf
  die alte Origin registriert und werden beim nächsten Sende-Versuch mit
  HTTP 410 abgelehnt — das eingebaute Cleanup in `internal/notifications`
  räumt sie automatisch ab. Alternativ manuell per SQL leeren, wenn der
  Log-Spam stört.

---

## 6. Wenn was schiefgeht (Rollback)

Wenn nach dem Cutover ein Problem auftritt, das nicht schnell zu fixen ist:

1. **Alt-Host: Nginx-Config zurücksichern**
   ```bash
   ssh <alter-remote> "ls /etc/nginx/sites-available/ | grep .bak"
   # → alt.example.org.2026-…-…-…-….bak
   ssh <alter-remote> "sudo cp /etc/nginx/sites-available/<domain>.<timestamp>.bak /etc/nginx/sites-available/<domain>"
   ssh <alter-remote> "sudo nginx -t && sudo systemctl reload nginx"
   ```
2. **Alt-Host: teamwerk-Service wieder starten**
   ```bash
   ssh <alter-remote> "sudo systemctl enable teamwerk && sudo systemctl start teamwerk"
   ssh <alter-remote> "curl -s http://localhost:8080/api/healthz"
   ```
3. **DNS zurückstellen** (nur wenn schon umgehängt): A-Record im Provider-Panel
   auf alte IP. Warten auf Propagation.
4. **Externe Monitore**: Uptime-Monitor zurück auf die alte Domain umhängen.
5. **Datenlage prüfen:** in der Zeit zwischen Cutover und Rollback ausgeführte
   Schreibaktionen auf der neuen Instanz sind auf dem Alt-Host nicht sichtbar.
   Ob rüber-migriert werden muss, hängt vom Zeitraum ab. Bei Minuten meistens
   verschmerzbar; bei Stunden manuell sichten und per SQL-Import zurücksichern.

---

## 7. Was nicht automatisiert ist

Bewusst außerhalb der Skript-Automatisierung, weil provider- oder
menschenspezifisch:

- **DNS-A-Record-Wechsel** — Provider-Panel.
- **Certbot-Erstlauf** auf Ziel — braucht bereits gesetzten DNS.
- **Externe Monitor-URLs umhängen** — Handarbeit im Panel des Anbieters.
- **Externes Offsite-/Pull-Backup neu verdrahten** — Backup-User, dessen Key, die
  Config-Lese-ACL und das SSH-Ziel sind instanz-spezifisch; `setup-vps.sh` kennt
  sie nicht (Prüfschritte in §5).
- **User-Kommunikation** (Push-Broadcast, E-Mail, Vorstandsansage).
- **PWA-Neuinstallation** durch die Nutzer — Origin-gebunden im Browser, kein
  Server-Trick.
- **Cleanup des Alt-Hosts** (VPS abbauen beim Provider) — wenn und wann der
  Alt-Host ausgemustert wird, entscheidet der Betreuer.

---

## Anhang: konkrete Umzugs-Session (Vorlage)

Beispiel: Umzug auf eine neue Domain (`intern.` → `teamwerk.`):

```bash
# 0. .env-Ergänzung
cat >> .env <<'EOF'
REMOTE_NEW=teamwerkNeu
REMOTE_NEW_DIR=/usr/local/bin
BASE_URL_NEW=https://teamwerk.example.org
EOF

# 1. Bootstrap
make server-bootstrap NEW_REMOTE=teamwerkNeu

# 2. Testphase — lokale /etc/hosts-Zeile
echo "203.0.113.10  teamwerk.example.org" | sudo tee -a /etc/hosts

# ... tagelanges Testen, bei Bedarf:
make server-sync-data NEW_REMOTE=teamwerkNeu

# 3. DNS im Provider-Panel setzen, warten, /etc/hosts-Zeile entfernen
ssh teamwerkNeu "certbot --nginx -d teamwerk.example.org --non-interactive --agree-tos -m admin@example.org"

# 4. Cutover
make server-cutover NEW_REMOTE=teamwerkNeu

# 5. Externe Monitore umhängen, User informieren.
```
