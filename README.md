# TeamWERK

Internal management platform for handball clubs: members, teams and squads, matches and
training, volunteer duties, shared rides, chat, documents, match reports, videos and the annual
collection of membership fees by SEPA direct debit. It runs in the browser and as an installable
app with push notifications.

Every club runs **its own instance**: one Go binary with the frontend embedded and one SQLite
database, designed for a small server with 1 GB RAM. Name, logo, colours, privacy policy and
welcome email come from configuration or are maintained in the app, not in the code.

The user interface is German.

## Features

- **Members and rights:** freely definable club functions with rights per area, links between
  parents and children, safeguarding records
- **Events:** matches, training, responses, attendance, line-ups, iCal feed, fixture import from
  Handball4All
- **Duties:** a board to sign up, templates per match day, fair distribution, reminders
- **Communication:** chat with groups and polls, announcements, push and email
- **Finance:** SEPA fee run; bank details are **encrypted in the browser** and the server never
  sees them in plain text
- **Association data:** tables, fixtures and statistics from public BWHV and Handball4All data
- **Videos:** playback with AirPlay and Chromecast, upload and match analysis with desktop apps

## Documentation

| | |
|---|---|
| [Using TeamWERK](docs/usage/README.md) | guides for members, parents, coaches, board and administrators |
| [Operating an instance](docs/operations/README.md) | set-up, configuration, backup, monitoring |
| [Developing](docs/development/README.md) | architecture, conventions, testing |

## Desktop apps

| App | Purpose | Repository |
|---|---|---|
| TeamWERK-VideoEncoder | compress and upload match videos | `teamwerk-oss-videoencoder` |
| TeamWERK-VideoAnalyse | analyse match videos | `teamwerk-oss-videoanalyse` |

## Quick start

To try it out on your own computer (Go 1.26+, Node.js 22+ and pnpm required):

```bash
make local-setup && make local-run      # http://localhost:8080
```

To develop:

```bash
make env && make init                   # configuration, dependencies, Git hooks
make build                              # once, creates the embedded frontend
make dev                                # backend :8080, frontend :5173
make test
```

See [CONTRIBUTING.md](CONTRIBUTING.md). Report vulnerabilities as described in
[SECURITY.md](SECURITY.md), **not** as an issue.

**Built with** Go (Chi, `database/sql`, SQLite without CGo), React 19, Tailwind v4 and Vite;
specified with [OpenSpec](https://github.com/Fission-AI/OpenSpec).

## Licence

[GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0-only). If you modify TeamWERK and let
others use it over a network, you must offer them the source code of your version. The app links to
`SOURCE_URL` for this purpose.

The font Hanken Grotesk is licensed under the SIL Open Font License
([`web/public/fonts/OFL.txt`](web/public/fonts/OFL.txt)).

"TeamWERK" is the name of this project. If you offer your own public application based on this
code, please give it a different name.
