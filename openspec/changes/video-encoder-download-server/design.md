# Design — Video-Encoder-Downloads vom TeamWERK-Server

## Ausgangslage

`/videos` verlinkt `releases/latest/download/<asset>` des GitHub-Repos. Seit das Repo privat ist (11.10.2026), liefern diese Links Filmenden 404. Die Assets entstehen weiterhin im Release-Workflow (Job `video-encoder`) und hängen am GitHub-Release — das bleibt die Quelle. Neu ist nur der Weg zum Nutzer.

## Entscheidung 1: Login-Pflicht über signierten Kurzzeit-Link

Der Access-Token liegt im Frontend nur im Speicher und geht als `Authorization`-Header mit. Ein `<a href>`-Klick (oder ein vom Browser fortgesetzter Download) sendet ihn **nicht**. Drei Wege:

| Weg | Bewertung |
|---|---|
| Datei per XHR mit Bearer laden, Blob speichern | 70 MB im Speicher des Browsers, kein Fortsetzen, kein nativer Download-Fortschritt — verworfen |
| Cookie-basierte Auth nur für diese Route | Refresh-Cookie ist pfadgebunden und HttpOnly; ein zweiter Cookie-Mechanismus nur hierfür — verworfen |
| **Signierter Kurzzeit-Link** (`?dt=`) | dasselbe Muster wie das HLS-Streaming (`?st=`), DB-frei verifizierbar, nativer Download inkl. Fortsetzen — **gewählt** |

Die Liste (`GET /api/videos/encoder-downloads`) läuft im Authenticated-Tier und stellt die Links aus; die Datei-Route liegt — wie die HLS-Routen — außerhalb der JWT-Middleware und prüft nur den Token.

**Berechtigt ist jeder angemeldete Nutzer.** Das Tool selbst prüft beim Upload hart, was der Nutzer hochladen darf (`CreateUpload`); eine zweite, engere Prüfung beim Herunterladen schützte nichts, verlangte aber, die Upload-Berechtigung (Rollen- *und* Dienst-Pfad) an einer weiteren Stelle nachzubauen.

## Entscheidung 2: Token-Format mit eigenem Zweck

Wiederverwendet wird die HMAC-Mechanik aus `stream_token.go` und das Secret `VIDEO_STREAM_SECRET`, aber mit eigenem Payload `dl.<name>.<uid>.<exp>`. Der Zweck-Präfix verhindert, dass ein Stream-Token (`<vid>.<uid>.<exp>`) als Download-Token durchgeht und umgekehrt. Gebunden an den **Dateinamen**, nicht an die Plattform: ein Link für die Windows-Datei öffnet die macOS-Datei nicht.

**Gültigkeit 2 h.** Der Token wird beim Öffnen des Menüs ausgestellt, nicht beim Klick; die Range-Requests eines fortgesetzten Downloads tragen dieselbe URL. Bei langsamer Verbindung (70 MB) und einer Pause dazwischen reichen Minuten nicht. Ein abgelaufener Link endet mit 403; das Menü erneut öffnen holt einen frischen.

## Entscheidung 3: Ablage und Auslieferung

- `VIDEO_ENCODER_DIR` (Default `./storage/video-encoder`, Prod `/var/lib/teamwerk/video-encoder`) enthält flach die Assets eines Releases plus `VERSION` (Tag-Name). Es liegt immer nur die neueste Version dort; der Upload tauscht atomar (`<dir>.new` befüllen, dann `mv`), damit nie eine halbe Garnitur ausgeliefert wird.
- Ausgeliefert wird von Go per `http.ServeContent` mit geöffnetem `*os.File` (sendfile, kein Puffer im Prozess, Range-Unterstützung). Ein nginx-`X-Accel-Redirect` wäre noch schlanker, koppelte die Auslieferung aber an nginx-Konfiguration, die lokal und in Tests fehlt — bei ein bis zwei Downloads pro Woche lohnt es nicht.
- **Whitelist** für `{name}`: `^teamwerk-video-encoder-[a-z0-9-]+\.(exe|dmg|zip)$`; alles andere 404. Zusätzlich muss die Datei direkt in `VIDEO_ENCODER_DIR` liegen (`filepath.Base(name) == name`).
- Header: `Content-Type: application/octet-stream`, `Content-Disposition: attachment; filename="<name>"`, `X-Content-Type-Options: nosniff`, `Cache-Control: private, no-store` (der Token steht in der URL).
- nginx: eigener `location`-Block für `^/api/videos/encoder-downloads/file/` mit `proxy_buffering off` und `proxy_read_timeout 300s`.

## Entscheidung 4: Wie die Dateien auf den Server kommen

- **Release-Job `publish-encoder`** (ubuntu, `needs: [tag, video-encoder]`, `environment: production`): `gh release download $VERSION -p 'teamwerk-video-encoder-*'` mit `GITHUB_TOKEN` (funktioniert im privaten Repo innerhalb von Actions), dann per `scp` nach `/tmp` und per `ssh` atomarer Tausch in `VIDEO_ENCODER_DIR` als `www-data`. Nutzt die vorhandenen Secrets `DEPLOY_REMOTE`, `DEPLOY_SSH_KNOWN_HOSTS`, `DEPLOY_SSH_PRIVATE_KEY`. Fehlt ein Secret, scheitert nur dieser Job, nicht das Release.
- **`make publish-encoder [TAG=…] [ENV=beta]`**: derselbe Ablauf lokal (für den Übergang, für die Beta und als Notfallweg). Ohne `TAG` das neueste Release.
- Die Beta bekommt ihre Dateien nur über `make publish-encoder ENV=beta` — konsistent mit „Beta teilt keinen Zustand“.

## Abgrenzung

- Kein Auto-Update im Tool, keine Signierung der Binaries (bleibt wie in `video-offline-encoding-tool`).
- Kein Backup von `VIDEO_ENCODER_DIR`: jede Version ist aus dem GitHub-Release reproduzierbar.
- Open-Source-Bezug: Der Link ist relativ, die Auslieferung hängt an keiner vereinsspezifischen URL (passt zu `opensource-5-deploy-portabilitaet`).
