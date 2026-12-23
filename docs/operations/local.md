# Running TeamWERK locally

A complete instance on your own computer without nginx or systemd: for trying it out,
training, or a computer in the clubhouse. Everything lives in `./local/` (ignored by Git),
separate from the development `.env` and `./teamwerk.db`. For development with automatic
reload, use `make dev` instead.

**You need** Go 1.26 or later, Node.js 22 or later, pnpm, openssl and python3; `sqlite3` is
optional.

```bash
make local-setup     # once: configuration with secrets, build, migrations, admin account
make local-run       # start → http://localhost:8080 (Ctrl+C stops it)
```

`local-setup` asks for the first administrator's email, name and password. To skip the
questions: `EMAIL=… NAME=… PASSWORD=… make local-setup`. Running it again keeps existing
configuration and users.

| Command | Effect |
|---|---|
| `make local-build` | rebuild after `git pull` |
| `make local-run` | apply migrations, start server and scheduler |
| `make local-admin` | create another administrator |
| `make local-demo` | switch to a fresh demo database (`e2e@test.local` / `E2ETestPassword!`) |
| `scripts/local.sh status` | address, database, number of users and members |

For another port, run `PORT=9000 make local-setup` the first time, or change `PORT` and
`BASE_URL` in `local/env`.

## Example clubs

Three fictional clubs with different names, colours and rules run side by side on ports
8081 to 8083:

```bash
make beispiel-setup
make beispiel-run        # V=<name> for a single one
```

See [`examples/instanzen/README.md`](../../examples/instanzen/README.md).

## Settings

`local/env` holds generated secrets and paths relative to `local/`. By default nothing leaves
your computer: email is off (`MAILER_DISABLED=true`) and so is association data
(`BWHV_ORG_ID=0`). All keys: [Configuration](configuration.md). Restart after changes.

## Good to know

- **Other devices:** the sign-in cookie needs HTTPS except on `localhost`. To reach the
  instance from other devices, put a reverse proxy with TLS in front and adjust `BASE_URL`.
- **Push** works on `localhost` in most desktop browsers. iOS needs HTTPS and the installed
  app.
- **Back up:** stop the server and copy `local/` without `audit.db*`. While it is running, use
  `sqlite3 local/teamwerk.db ".backup backup.db"` and copy `local/storage/`.
- **Start over:** stop the server, delete `local/`, run `make local-setup`. This deletes all
  data of the local instance.
