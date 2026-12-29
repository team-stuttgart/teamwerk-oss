# Test standard

**Where to invest?** The prioritisation (risk × churn before coverage percentage, arch test before copy-paste, bug fix before characterisation, E2E before Vitest coverage) is recorded as the capability `test-strategy`: `openspec/specs/test-strategy/spec.md`.

Every new HTTP route **must** cover at least the **happy path** (success) and a **failure case** (401/403/400/404/409). Tests check domain invariants — no dummy assertions to raise coverage.

Every OpenSpec proposal with new routes or changed business logic needs a section `## Test-Anforderungen` (route → test name + expected status, plus the guaranteed invariant).

**Fixtures** in `internal/testutil/`: `NewDB`, `NewServer`, `CreateUser`, `CreateMember`, `CreateSeason`, `CreateTeam`, `CreateGame`, `CreateKader`, `CreateDutyType`, `CreateDutySlot`, `CreateInvitationToken`, `CreatePasswordResetToken`, `CreateRefreshToken`.

**Asynchronous sending in tests.** Handlers send notifications in the background via `notify.SendAsync`. Whoever then checks the event log (`user_events`) or a hooked-in `notify.Send` double calls `background.Wait()` first — otherwise the test is flaky and the race detector reports it. `testutil.NewDB` waits for running jobs itself during cleanup before closing the database.

**In-memory SQLite is per connection.** Test helpers with `sql.Open("sqlite", ":memory:…")` work only as long as all access goes through the same pool connection. As soon as the code under test starts a goroutine (`background.Go`, `notify.SendAsync`, push fan-out), it takes a second, empty connection and reports `no such table` — often green locally by chance, red in CI. Use a file DB under `t.TempDir()` for such tests (`testutil.NewDB` or a local helper such as `newFileTestDB` in `internal/notify`).

`make coverage` → stdout + HTML in `/tmp/teamwerk-coverage.html`. Coverage is an indicator, not a gate.

`make metrics` → collects size/complexity/coverage/lint density/duplication and writes `metrics/REPORT.md` (gitignored). Complexity uses a **separate** `.golangci.metrics.yml` (`gocyclo`, `gocognit`, `funlen`, `dupl`) — the main `.golangci.yml` (gate) stays untouched. Tools are pinned in their manifest: `scc` as a `go.mod` `tool` directive (`go tool scc`), `jscpd` as a pnpm devDependency (`pnpm -C web exec jscpd`). `make metrics-gate` additionally compares against `metrics/thresholds.yml` (ratchet; exit 1 on regression).

## E2E tests (Playwright) — when instead of Vitest

Three test levels: **Go** (backend contracts, HTTP+DB) · **Vitest+jsdom** (JS logic, primary frontend level) · **Playwright** (real Chromium, real layout/decode/scroll). Criterion:

- **Vitest** = pure JS logic, rendering, components without layout physics. Remains the primary, fast level.
- **Playwright** = **browser behaviour** that jsdom structurally cannot do: scroll position after image decode, layout/`aspect-ratio`, focus, real navigation across pages. Keep it small (few killer cases), no broad UI coverage.

For UI changes to scroll/layout/animation/focus → consider an E2E test (no hard obligation).

**Setup** (`web/e2e/`): single origin — the prod binary serves the embedded SPA + API on one port. `playwright.config.ts` starts the test binary via `webServer` (`go build` → `e2e-seed` → serve on :18080). Deterministic seed DB via the Go subcommand `teamwerk e2e-seed --db=<path>` (1 admin `e2e@test.local`/`E2ETestPassword!`, 3 standard users, 1 chat conversation). No Vite proxy, no shared dev DB.

**Commands:**
- `make test-e2e` — build the frontend + Playwright (real Chromium), then `web/e2e/e2ee/` against a second server with `CHAT_E2EE=on`. ~2–4 min, **not** part of `make test`/pre-push.
- `pnpm -C web exec playwright test --config e2e/playwright.config.ts --debug` — local debugging (headed + trace viewer).
- `make init` installs Chromium for Playwright; to repeat it: `pnpm -C web exec playwright install chromium`.
