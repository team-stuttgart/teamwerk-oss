# Developing TeamWERK

Start with [CONTRIBUTING.md](../../CONTRIBUTING.md): setup, workflow, and the rules enforced by
tests.

## Handbook

Written for people and AI assistants alike. `CLAUDE.md` imports these chapters.

| Chapter | Contents |
|---|---|
| [Overview](../agent/01-overview.md) | purpose, stack, structure |
| [Workflow](../agent/02-workflow.md) | commands, branches, releases, migrations |
| [Go conventions](../agent/03-go.md) | handlers, authentication, rights |
| [API and database](../agent/04-api-db.md) | naming, access tiers, schema conventions |
| [Frontend conventions](../agent/05-frontend.md) | styling, typography, components, PWA |
| [Gotchas](../agent/06-gotchas.md) | cross-cutting pitfalls and the index of domain gotchas |
| [Testing](../agent/07-testing.md) | what to test at which level |
| [Verification](../agent/08-verification.md) | Git hooks and automated gates |
| [OpenSpec](../agent/09-openspec.md) | specification workflow and commit format |
| [Deployment internals](../agent/10-deployment.md) | what a code change must consider for operations |

**Before changing code in a domain, read its file** in [`docs/agent/domains/`](../agent/domains/).

## Topics

- [UI variant "matchday"](matchday-ui.md): converting a page
- [Training slides](../schulung/HOWTO.md): generating slides and screenshots
- [Checking for personal data](pii-audit.md)
- [Publication checklist](publication-checklist.md)
- [Hall coordinates tool](../../tools/geo/README.md)

## Sources of truth

| Question | Look at |
|---|---|
| Which routes exist, and who may call them? | `internal/app/router.go` |
| What does the schema look like? | `internal/db/migrations/` |
| What should a feature do? | `openspec/specs/` (German) |
| Why was it built this way? | `openspec/changes/archive/` (German) |
| Which rights exist? | `internal/rights/catalog.go`, `internal/rights/seed.go` |

## Language

| Content | Language |
|---|---|
| documentation | English |
| user interface, handbook inside the app, training slides, privacy template | German, because the users are |
| OpenSpec, code comments, commit messages | German so far |

Quote German interface labels exactly, so that readers can find them.

## The desktop apps

TeamWERK-VideoEncoder and TeamWERK-VideoAnalyse live in their own repositories. These contracts
connect them to this one:

| Contract | Here | There |
|---|---|---|
| video format the server accepts | `probeInputFormat` in `internal/videos/worker.go` | encoder: `internal/encode/args.go` |
| allowed release file names | `internal/videos/encoder_downloads.go`, `spielwerk_downloads.go` | release scripts |
| files allowed in an analysis | `internal/videos` | VideoAnalyse: `ANALYSIS_FILES` in `crates/library/src/analysis.rs` |

Change both sides together.
