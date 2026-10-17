# Entwicklungsworkflow

```bash
# Lokaler Start (zwei Prozesse)
go run ./cmd/teamwerk        # Backend :8080  (braucht cmd/teamwerk/web/dist/ wegen //go:embed — sonst cmd/teamwerk/web/dist/.gitkeep anlegen)
cd web && pnpm dev           # Vite :5173, proxyt /api → :8080

make build                   # pnpm build + go build → bin/teamwerk
make deploy                  # build + rsync auf VPS + systemctl restart (führt automatisch migrate up aus) — nur vom Branch prod/vX.Y.Z-Tag (Notausgang ALLOW_BRANCH=1)
make deploy ENV=beta         # dasselbe für die Beta-Instanz (beta.teamwerk…) — von main/vX.Y.Z-Tag; ENV=beta gilt für alle Server-Targets; PREBUILT=<pfad> rollt ein Release-Asset statt eines Builds aus
make migrate-up / migrate-down
make test / lint / coverage
make test-e2e                # Playwright (echter Chromium gegen Prod-Binary + Seed-DB) — ~2–4 min, NICHT Teil von make test/pre-push; für UI-riskante Änderungen (Scroll/Layout/Focus)
make metrics                 # Code-Metriken (Größe/Komplexität/Coverage/Lint-Dichte/Duplikation) → stdout + metrics/REPORT.md (Exit 0)
make metrics-gate            # Wie metrics + Schwellwert-Prüfung gegen metrics/thresholds.yml (Exit 1 bei Regression)
make folien                  # Schulungsfolien aus docs/schulung/folien.txt (Text-DSL) → docs/schulung/folien/index.html
make schulung                # wie folien + Screenshots aus anonymisierter Kopie der lokalen DB — Howto: docs/schulung/HOWTO.md

# Video-Encoder (Desktop-Tool, eigenes Go-Modul — NICHT Teil von make test/pre-push)
cd tools/video-encoder && go test ./internal/...   # reines Go; mit ffmpeg/ffprobe im PATH laufen auch die Integrationstests
cd tools/video-encoder && go run .                 # Fyne braucht einen C-Compiler; ohne eingebettetes ffmpeg wird das aus dem PATH genutzt

# Hallen-Koordinaten (eigenes Go-Modul + Swift-Helfer, nur macOS — NICHT Teil von make test/pre-push)
make geo / make geo-test                           # tools/geo/bin/geo + bin/apple_geocode (Apple-Geocoder über MapKit)
make hallen-koordinaten HALLEN=<BWHV-Hallenliste.csv> [LIMIT=n]   # → tools/geo/hallen-koordinaten.csv, setzt nach Abbruch fort
make hallen-pruefen                                # Zeilen mit pruefen=ja; danach Veranstaltungsorte → Koordinaten importieren
```

**Branches und Releases:** Feature-Branch → PR nach `main`. Jeder grüne Push auf `main` mit release-relevantem Commit wird getaggt und einmal als Release-Asset gebaut (`ci.yml` → `release.yml`). Ausgerollt wird nicht aus diesem Repo, sondern vom Betreiber einer Instanz. **`main` ist jederzeit releasefähig:** Halbfertiges bleibt auf dem Feature-Branch oder hinter einem Schalter (Vorbild `UI_VARIANT`), Hotfixes gehen ebenfalls durch `main`.

**Neue Migration:** `internal/db/migrations/00N_beschreibung.up.sql` + `.down.sql` mit der **nächsten freien Nummer**. Nie eine Nummer ≤ aktueller DB-Version — golang-migrate überspringt sie lautlos.
