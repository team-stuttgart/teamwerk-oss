# Development workflow

```bash
# Local start (two processes; `make dev` starts both)
go run ./cmd/teamwerk        # backend :8080 (needs cmd/teamwerk/web/dist/ because of //go:embed — otherwise create cmd/teamwerk/web/dist/.gitkeep)
cd web && pnpm dev           # Vite :5173, proxies /api → :8080

make build                   # pnpm build + go build → bin/teamwerk
make deploy                  # build + rsync to the VPS + systemctl restart (runs migrate up automatically) — only from branch prod/tag vX.Y.Z (escape hatch ALLOW_BRANCH=1)
make deploy ENV=beta         # the same for the beta instance — from main/tag vX.Y.Z; ENV=beta works for all server targets; PREBUILT=<path> deploys a release asset instead of building
make migrate-up / migrate-down
make test / lint / coverage
make test-e2e                # Playwright (real Chromium against the prod binary + seed DB) — ~2–4 min, NOT part of make test/pre-push; for risky UI changes (scroll/layout/focus)
make metrics                 # code metrics (size/complexity/coverage/lint density/duplication) → stdout + metrics/REPORT.md (exit 0)
make metrics-gate            # like metrics, plus thresholds from metrics/thresholds.yml (exit 1 on regression)
make folien                  # training slides from docs/schulung/folien.txt (text DSL) → docs/schulung/folien/index.html
make schulung                # like folien + screenshots from an anonymised copy of the local DB — how-to: docs/schulung/HOWTO.md

# Desktop apps: own repositories (teamwerk-oss-videoencoder, teamwerk-oss-videoanalyse).
make publish-encoder / publish-videoanalyse        # put a release on the server (ENCODER_REPO / VIDEOANALYSE_REPO)

# Hall coordinates (own Go module + Swift helper, macOS only — NOT part of make test/pre-push)
make geo / make geo-test                           # tools/geo/bin/geo + bin/apple_geocode (Apple geocoder via MapKit)
make hallen-koordinaten HALLEN=<BWHV hall list.csv> [LIMIT=n]   # → tools/geo/hallen-koordinaten.csv, resumes after an abort
make hallen-pruefen                                # rows with pruefen=ja; then Veranstaltungsorte → Koordinaten importieren
```

**Branches and releases:** feature branch → PR to `main`. Every green push to `main` with a release-relevant commit is tagged and built once as a release asset (`ci.yml` → `release.yml`). This repo deploys nothing; the operator of an instance does. **`main` can be released at any time:** unfinished work stays on the feature branch or behind a switch (example `UI_VARIANT`); hotfixes go through `main` too.

**New migration:** `internal/db/migrations/00N_description.up.sql` + `.down.sql` with the **next free number**. Never a number ≤ the current DB version — golang-migrate skips it silently.
