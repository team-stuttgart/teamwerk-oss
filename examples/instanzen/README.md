# Example instances

Three **fictional** clubs that show how a TeamWERK instance adapts to a club without changes to the
code. All names, addresses and domains are invented (`.example`, RFC 2606).

```bash
make beispiel-setup                 # set up all three (data in ./local/<name>/)
make beispiel-run                   # start all three in parallel
make beispiel-run V=nordheim        # start only one
```

After the set-up, the administrator's credentials are in `local/<name>/admin-zugang.txt`.

| | SV Musterstadt | HSG Nordheim-Südhausen | TV Kleinbach |
|---|---|---|---|
| Address | http://localhost:8081 | http://localhost:8082 | http://localhost:8083 |
| Profile | large club with a handball section | joint team of two parent clubs | small village club |
| Colours (`theme.css`) | blue / gold | green / orange | burgundy / rosé |
| Interface (`UI_VARIANT`) | classic | `eckfahne` | classic |
| Association data (`BWHV_ORG_ID`) | on (216) | off | off |
| Analytics | – | Matomo-compatible (fictional address, appears in the CSP) | – |
| Password rules | default (12) | default (12) | 16 characters, history 5, locked after 3 failed attempts |
| Privacy policy | maintained | not maintained (template with a notice) | maintained |
| Welcome email | own text | own text | default text |
| Parent clubs | – | TV Nordheim 1888, SC Südhausen | – |
| Additional club function | *Jugendleitung* (read members, training, announcements) | *SG-Koordination* (squads, matches) | *Hallenwart* (manage duties) |

With `BWHV_ORG_ID=216`, **Musterstadt** fetches association data from outside as soon as divisions
are assigned. The other two instances stay entirely local.

## Structure of an instance

| File | Effect |
|---|---|
| `instance.env` | Environment values that override the defaults of `scripts/local.sh` (name, port, switches). On a server, the same keys go into `/etc/teamwerk/env`. |
| `assets/` | Becomes `INSTANCE_ASSETS_DIR`: `logo.svg`, `icons/*.png`, `theme.css` (`--color-brand-ink`, `--color-brand-accent` and other `--color-brand-*`). `scripts/gen-icons.py --out <dir> --ink RRGGBB --accent RRGGBB` generates logo and icons. |
| `seed.sql` | Runs once after the first migrations: settings that the board otherwise maintains in the app (privacy policy, welcome email, association names, parent clubs, club functions). Uses `INSERT OR IGNORE`, so later changes in the app are kept. |

To create your own club, copy one of the folders, adapt the values and run
`make beispiel-setup V=<folder>`.
