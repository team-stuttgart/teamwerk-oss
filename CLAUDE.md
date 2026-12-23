# CLAUDE.md

Guidance for Claude Code working in this repository.

## Hard rules

- **`pnpm`, never `npm`** for all frontend and npm operations.
- **Go 1.26+** for all Go commands (go.mod: `go 1.26.0`). `/usr/local/go/bin/go` (1.25 as bootstrap) fetches the 1.26 toolchain automatically via `GOTOOLCHAIN`; a globally exported `GOROOT=/usr/local/go` must be unset for this (otherwise "version does not match").
- **Only `brand-*` tokens**, no raw Tailwind colours (`bg-gray-50`, `text-red-600`, …).
- **No Unicode icons or emojis in JSX** — use `lucide-react`.
- **Every mutating route calls `h.hub.Broadcast(...)`**, and the frontend subscribes with `useLiveUpdates` (see gotcha SSE).
- **Every new route gets tests** (happy path and failure case).
- **No ORM** — plain `database/sql`.
- **Never put personal data or secrets into the repo** — not in code, tests, specs, docs, commit messages or PR texts. No real names, dates of birth, contact details or member numbers, not even as a "real case" or "prod: …"; use pseudonyms (Max Mustermann). The hooks `pre-commit`/`commit-msg`/`pre-push` check this with `scripts/pii-scan.sh` against a list of names kept outside the repo (`make pii-denylist`).
- **Documentation is English and generic.** Keep usage, operations and development apart (`docs/README.md`). Details of a real instance belong in the operator's private repository. The user interface and the in-app handbook are German.

**Recommendation (not mandatory):** For live analysis of browser behaviour (scroll, layout, decode, focus), **Chrome DevTools MCP** is the fastest way — jsdom/Vitest structurally cannot see this class of bug (example: the `chat-open-at-unread` scroll bug was correct in JS and all Vitest tests were green, yet visible live in Chrome). To protect such cases against regressions → Playwright E2E (`make test-e2e`, see `docs/agent/07-testing.md`).

---

## Chapters

Each topic has its own file under `docs/agent/` and is loaded in full via `@` import (one file = one topic).

**Domain gotchas** are in `docs/agent/domains/` and are **not** imported. Before you change code in an area, read the matching file — the index in `06-gotchas.md` says which one.

**Context — what and how**

@docs/agent/01-overview.md
@docs/agent/02-workflow.md
@docs/agent/03-go.md
@docs/agent/04-api-db.md
@docs/agent/05-frontend.md
@docs/agent/06-gotchas.md

**Constraints — mechanically enforced**

@docs/agent/07-testing.md
@docs/agent/08-verification.md

**Process — specification and operations**

@docs/agent/09-openspec.md
@docs/agent/10-deployment.md
