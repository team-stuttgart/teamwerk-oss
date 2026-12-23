# Publication checklist

Approval for making a repository public. Publication cannot be undone: assume that everything
is copied immediately.

CI (`scripts/visibility-gate.sh`) reads the following line. If the repository is public and the
line does not end in `bestanden` (passed), every run fails. Script and test expect the German
wording exactly as it is; `offen` means open.

Gate „Veröffentlichung“: offen

## Checks

They apply to the repository **that will be published**. If you publish a filtered copy, check the
copy. Procedure: [Checking a repository for personal data](pii-audit.md).

| Check | Result | Date | Commit | By |
|---|---|---|---|---|
| No host or club values (`scripts/public-scan.sh`, exit 0) | clean, repeat | 2026-10-12 | filtered copy of that day | automated |
| No personal data in the whole history (`scripts/pii-audit.sh`, exit 0) | clean, repeat | 2026-10-12 | filtered copy of that day | automated |
| Tests, build and specs pass in the copy | passed, repeat | 2026-10-12 | filtered copy of that day | automated |
| List of names refreshed immediately before publication, audit repeated | | | | |
| Images, notes and free text inspected by a person | | | | |
| Second person repeated the audit with their own list | | | | |

Commits made after a check are not covered by it, so repeat all checks at the end. Set the gate to
`bestanden` only when every row is complete, before you switch the visibility.

## Also required

- [ ] Licence present, source link (`SOURCE_URL`) correct
- [ ] Someone unfamiliar with the project has followed CONTRIBUTING and the self-hosting guide
- [ ] Private vulnerability reporting enabled
- [ ] Branch protection on `main` with CI checks required
- [ ] Explicit approval by the owner
