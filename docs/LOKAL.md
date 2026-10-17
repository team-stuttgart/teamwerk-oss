# TeamWERK lokal betreiben

Eine vollständige Instanz auf dem eigenen Rechner, ohne nginx, systemd oder
Server: eine native Binary mit eingebettetem Frontend, eine SQLite-Datei und der
Scheduler. Alles liegt unter `./local/` (gitignored), getrennt von der
Entwickler-`.env` und `./teamwerk.db`.

Zum Entwickeln mit Auto-Reload bleibt `make dev` der richtige Weg; dieses Setup
ist für den **Betrieb** auf einem Rechner (Ausprobieren, Vereinsrechner im
lokalen Netz, Schulung).

## Voraussetzungen

Go 1.26+, Node.js 22+, pnpm, openssl, python3. Optional `sqlite3` (Statusanzeige).

## Einrichten und starten

```bash
make local-setup     # einmalig: Env mit Secrets, Build, Migrationen, Admin-Konto
make local-run       # starten → http://localhost:8080  (Strg+C beendet)
```

`local-setup` fragt nach E-Mail, Name und Passwort des ersten Admins
(nicht interaktiv: `EMAIL=… NAME=… PASSWORD=… make local-setup`). Ein erneuter
Aufruf ist harmlos: vorhandene Env und Nutzer bleiben erhalten.

| Befehl | Wirkung |
|---|---|
| `make local-build` | nach einem `git pull` neu bauen (`bin/teamwerk-local`) |
| `make local-run` | Migrationen anwenden, Server und Scheduler (jede Minute) starten |
| `make local-admin` | weiteres Admin-Konto anlegen |
| `make local-demo` | frische Demo-Datenbank (`local/demo.db`, Login `e2e@test.local` / `E2ETestPassword!`) |
| `scripts/local.sh status` | Adresse, DB, Anzahl Nutzer und Mitglieder |

Anderer Port: `PORT=9000 make local-setup` (vor dem ersten Setup) oder `PORT`
und `BASE_URL` in `local/env` ändern.

## Beispielvereine

Drei fiktive Vereine mit unterschiedlicher Ausprägung (Name, Farben, Oberfläche,
Verbandsabruf, Passwortregeln, Datenschutz, Vereinsfunktionen) liegen unter
`examples/instanzen/` und laufen parallel auf den Ports 8081–8083:

```bash
make beispiel-setup      # alle drei einrichten
make beispiel-run        # alle drei starten (oder V=<name> für einen)
```

Vergleichstabelle und Aufbau einer Instanz: `examples/instanzen/README.md`.

## Konfiguration

`local/env` enthält die erzeugten Secrets (`JWT_SECRET`, `VIDEO_STREAM_SECRET`,
VAPID-Schlüssel) und alle Pfade relativ zu `local/`. Die Voreinstellungen haben
keine Außenwirkung:

- `MAILER_DISABLED=true`: es gehen keine Mails raus (Einladungen, Passwort-Reset).
  Zum Aktivieren `MAILER_DISABLED` leeren und `SMTP_*` eintragen.
- `BWHV_ORG_ID=0`: kein Abruf der Verbandsdaten; für den BWHV `216` eintragen.
- `GEOCODER_URL=off`: keine Koordinaten-Abfrage bei OpenStreetMap; leer lassen
  für den öffentlichen Dienst.
- `CLUB_NAME`, `CLUB_SHORT`, `SUPPORT_EMAIL`: Vereinsidentität.

Alle weiteren Schlüssel mit Erklärung: `.env.example`. Nach einer Änderung
`make local-run` neu starten.

## Hinweise

- **Browser:** Das Anmelde-Cookie ist `Secure`. Chrome und Firefox akzeptieren
  es auf `http://localhost`, über eine andere Adresse (z. B. die IP im lokalen
  Netz) aber nur mit HTTPS. Für den Zugriff von anderen Geräten einen Reverse
  Proxy mit TLS davorsetzen (`docs/SELF_HOSTING.md`) und `BASE_URL` anpassen.
- **Push** funktioniert nur in Browsern, die `localhost` als sicheren Kontext
  behandeln; iOS empfängt Push ausschließlich als installierte PWA über HTTPS.
- **Sichern:** Server beenden und `local/` kopieren, oder bei laufendem Server
  `sqlite3 local/teamwerk.db ".backup backup.db"` plus `local/storage/`.
  `local/audit.db` (Aktivitätsprotokoll) gehört bewusst nicht ins Backup.
- **Zurücksetzen:** Server beenden, `local/` löschen, `make local-setup`.
