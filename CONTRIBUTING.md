# Contributing to TeamWERK

Bug reports, suggestions and pull requests are welcome, in English or German. For vulnerabilities,
see [SECURITY.md](SECURITY.md); for how we treat each other, the
[Code of Conduct](CODE_OF_CONDUCT.md).

## Set-up

You need Go 1.26 or later and Node.js 22 or later with **pnpm** (never npm). Optional:
`golangci-lint`, `sqlite3`, `xmllint` (SEPA schema test), `envsubst`.

```bash
make env          # creates .env with a generated JWT_SECRET
make init         # dependencies and Git hooks
make build        # once: the backend embeds the built frontend
make dev          # backend :8080 with reload, frontend :5173
```

Create an administrator with `make create-admin EMAIL=… PASSWORD=… NAME=…`.

Commits need the local list of names used by the personal-data hook. Without access to a
production database, see the comments in `scripts/pii-scan.sh`.

## Workflow

1. **Specify first.** Larger changes start as an OpenSpec change in `openspec/changes/<name>/`
   (proposal, design, specs, tasks). Small fixes do not need one. Proposals with new routes or
   changed business logic need a section `## Test-Anforderungen` (test requirements).
2. **Branch** from `main` and open a pull request against `main`. `main` can be released at any
   time: unfinished work stays on the branch or behind a switch.
3. **Commit** using Conventional Commits, one commit per task, for example
   `feat(duties): sort open duties by date`. Types: `feat`, `fix`, `refactor`, `chore`, `docs`,
   `style`, `test`; the scope is the domain package.
4. **Gate:** the `pre-push` hook runs the CI checks: `go vet`, `go test ./...`, `golangci-lint`,
   `pnpm -C web build/test/lint` and `openspec validate`. Run `make test-race` for concurrent code
   and `make test-e2e` for changes to scrolling, layout or focus.

## Rules enforced by tests

The full conventions are in the [developer documentation](docs/development/README.md).

- **No ORM.** Use `database/sql`. A migration takes the next free number.
- **Every new route has tests** for success and at least one failure. Routes with an ID check the
  right **to that object**.
- **Every change broadcasts** (`h.hub.Broadcast(...)`) and the page subscribes with
  `useLiveUpdates`.
- **Check rights by block,** never by the name of a club function.
- **Frontend:** only `brand-*` colours, icons from `lucide-react`, class names from
  `lib/buttonStyles.ts` and `lib/typography.ts`.
- **No personal data or secrets,** including in tests, docs and commit messages. Use invented
  people such as "Max Mustermann" and domains such as `example.org`.
- **No club values in the code.** They come from configuration or are maintained in the app.

## Documentation

Write in English. Keep *usage*, *operations* and *development* apart, and update the guides in the
same pull request as the feature. Details of a real instance belong in the operator's private
repository. The [in-app handbook](web/public/benutzerhandbuch.html) is German.

## For maintainers

Protect `main` with the CI jobs `gate`, `public-scan` and `visibility`, require pull requests and
forbid force pushes. Enable private vulnerability reporting.

## Licence

By opening a pull request, you license your contribution under the project's licence, the
[AGPL-3.0](LICENSE).
