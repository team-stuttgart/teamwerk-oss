# OpenSpec workflow

Specification-driven via `openspec/` (proposal → design → specs → tasks → apply → archive). Specs and changes are written in German so far.

**Conventional Commits** are mandatory — format `<type>(<scope>): <description>`.
Types: `feat`, `fix`, `refactor`, `chore`, `docs`, `style`, `test`. Scope = domain package (`duties`, `members`, `auth`, `db`, `pwa`, …).
Example: `feat(duties): Dienstbörse zeigt offene Slots nach Datum sortiert`.

**One commit per OpenSpec task** (do not combine all tasks); a final commit archives the proposal where applicable.
