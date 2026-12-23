# Training slides for club officials

A presentation for board, coaches and treasurer: why TeamWERK, the core concepts (season → squad →
team, user and member, club functions), one slide per feature with its purpose, its place in the
app and a screenshot, and a part on videos and analysis with the two desktop apps. The slides are in
German, like the app. All data in the screenshots is invented.

```
docs/schulung/
├── HOWTO.md            this guide
├── folien.txt          the text of all slides: EDIT HERE
├── shots.txt           list of screenshots (one line = one image)
├── folien/             generated, not committed
│   ├── index.html      finished presentation (make folien)
│   ├── logo.svg        logo, copied from web/public
│   └── img/            screenshots (make schulung)
├── tools/
│   ├── folien.py       generator: folien.txt + vorlage.html → folien/index.html
│   ├── vorlage.html    look: CSS, presentation script, frame
│   ├── build.sh        steps behind make schulung
│   ├── seed_schulung.py adds videos, analyses and app downloads to the demo data
│   ├── shots.mjs       takes the screenshots with Playwright
│   └── anon.py         anonymises a copy of a real database, only for the beta (deploy/beta-seed.sh)
└── .build/             demo database, files, binary, server log (not committed)
```

## Changing the text

Edit **`folien.txt`**, a plain text file without HTML. Then run `make folien` (under a second) and
reload `folien/index.html`. Do not edit the HTML file: it is overwritten.

### Notation

```text
---                                   ← new slide
typ: funktion                         ← type of slide (see table)
weg: Spielbetrieb › Termine           ← field: name: value
titel: Termine
absicht: Wer kommt?
- Zusagen und Absagen auf einen Blick ← bullet
- Eltern sagen für ihr Kind zu
rollen: Alle
bild: vs-termine | /termine           ← image file | text in the address bar
hinweis: Beispieldaten
```

- `---` alone on a line starts a slide. The order in the file is the order of the slides.
- `name: value` sets a field. **Indented lines below** belong to it (for fields with several lines,
  such as `vorher:` or `fuss:`).
- `- text` is a bullet. **Indented lines below** belong to it: depending on the type, as a
  description, as a table row (`Name = Detail`) or as an extra (`weg: …`, `warn: …`).
- `**bold**` highlights; `&shy;` marks a permitted hyphenation.
- `#` at the start of a line is a comment.

`make folien` reports mistakes with the line number.

### Types of slide

| `typ:` | For | Fields | Bullets (`-`) |
|---|---|---|---|
| `titel` | title and closing slide | `eyebrow`, `titel`, `untertitel`, `chips` (comma list), `fuss` | — |
| `kapitel` | chapter divider | `teil`, `titel`, `text` | — |
| `funktion` | feature with screenshot | `weg`, `titel`, `absicht`, `rollen`, `rollen-text`, `rollen-zusatz`, `bild`, `bild-ganz`, `bild-schild`, `alt`, `hinweis` | at most three |
| `handy` | like `funktion`, with two phone images | as `funktion`, but `bilder: file1, file2` instead of `bild` | bullets |
| `vorher-nachher` | before and after | `titel`, `vorher` (one line per item), `nachher` (last line highlighted), `text` | — |
| `aussagen` | three statements side by side | `titel` | `- heading`, text indented |
| `modell` | diagram with arrows | `titel`, `notiz` | `- category: name`, indented text or `Name = Detail`; the first box is highlighted |
| `vergleich` | two boxes and examples | `titel`, `verbindung` | the first two are boxes (`- category: name` + text), all others examples |
| `raster` | grid of tiles with roles | `titel`, `fuss` (one line per note) | `- role`, text indented |
| `liste` | short list without images | `titel` | `- name`, indented `weg: …` and text |
| `schritte` | numbered steps | `titel` | `- step`, indented `weg: …` and/or `warn: …` |

Fields of the feature slide:

| Field | Meaning |
|---|---|
| `weg` | path in the app, parts separated by `›`; the last part is bold |
| `absicht` | one sentence: what the feature is for |
| `rollen` | separated by commas or `/`: `Alle`, `Spieler`, `Trainer`, `Sportliche Leitung`/`Sportl. Leitung`, `Vorstand`, `Kassierer`, `Medien` |
| `rollen-text` | word before the roles, default `für` |
| `rollen-zusatz` | small text after the roles |
| `bild` | `file \| address`: file in `folien/img/` without `.jpg`, then the text of the address bar |
| `bild-ganz` | `ja` shows the screenshot with the app's sidebar (otherwise cropped) |
| `bild-schild` | `<left> <top> \| text \| small line`: a sign over the screenshot, centred at left/top in percent of the visible image (use with `bild-ganz`), e.g. where the app plays the video |
| `alt` | description for screen readers (default „Screenshot: Titel“) |
| `hinweis` | small print at the bottom left, default `Erfundene Beispieldaten` |

Style: one sentence of purpose, at most three short bullets, and let the image speak. The easiest way
to add a slide is to copy one of the same type.

### Changing the look

Colours, fonts and layout are in `tools/vorlage.html`; `<!-- FOLIEN -->` marks where the slides are
inserted. Add a new type of slide in `tools/folien.py`: an entry in `TYPES` (allowed fields), a
function `r_…` that builds the HTML, and an entry in `RENDER`.

## Taking new screenshots

`make schulung` recreates all images in `folien/img/` in 3 to 4 minutes. It reads no real database:

1. It builds frontend and binary.
2. It creates a fresh database and fills it with **invented data**: the club *SV Musterstadt*
   (`examples/instanzen/musterstadt`), teams, squads, events, duties, chats and match reports from
   `docs/ui-matchday/seed.py`, plus videos, analyses and app downloads from `tools/seed_schulung.py`.
   Dates are moved to the current week (`SEED_TODAY`), so overview and event list are filled.
3. It starts a demo server on it, without email, push or association data.
4. It takes the screenshots listed in `shots.txt` (desktop 1600 px, phone 600 px wide, JPEG).

The server then stops; demo database and log stay in `.build/` until the next run.

The video picture is a drawn court with dots instead of players, the app downloads are empty files of
the real size, and the analyses are placeholders. The video worker of the demo server is kept idle
(see `seed_schulung.py`) so that the example videos keep their states.

**Requirements:** `pnpm -C web install`, Chromium for Playwright
(`pnpm -C web exec playwright install chromium`), `sqlite3`, `python3` and `ffmpeg`.

| Variable | Effect |
|---|---|
| `SKIP_WEB_BUILD=1` | use the existing frontend build |
| `KEEP=1` | keep the demo server running so that you can click through it |
| `SCHULUNG_PORT=18090` | port of the demo server |
| `SCHULUNG_INSTANCE=<folder>` | look of a club: logo and colours from `<folder>/assets` for slides and screenshots, `seed.sql` if present (default `examples/instanzen/musterstadt`) |
| `SCHULUNG_ENV=<file>` | club name, homepage, support address and interface (`UI_VARIANT`) for the screenshots (default `<folder>/instance.env`); no other key is read |
| `SCHULUNG_VIDEOANALYSE=<folder>` | checkout of `teamwerk-oss-videoanalyse` with a release build; adds the screenshots of the desktop app (see below) |

### Screenshots of the VideoAnalyse

The slides on the TeamWERK-VideoAnalyse (game list, scenes, shot chart, reports, playlists) show the
desktop app, not the web app. `make schulung SCHULUNG_VIDEOANALYSE=../teamwerk-oss-videoanalyse`
takes them after the browser screenshots: `scripts/schulung-bilder.sh` of that repository invents a
fully analysed game (`scripts/demo-spiel.py`: match report, scoreboard, scenes, shots, playlists and a
drawn video), links it to the demo game with the analysed video, and photographs the app signed in as
`trainer@beispiel.de` at the demo server. The app runs with an empty home folder of its own, so it
sees neither your settings, nor your games, nor your keychain. `VIDEOANALYSE_BIN` and `HB_BIN` point
to other builds of the app and of `hb`.

The app windows have to be drawn on screen: keep the display on and unlocked while this step runs
(on a Mac the script keeps the display awake, but it cannot unlock it).

Without the variable, `make folien` leaves the slides out whose `va-*` image is missing.

### In your club's design

The data stays invented; only logo, colours, club name and interface follow the club. Point the
variables at the instance folder of your operations repository, for example:

```bash
make schulung SCHULUNG_INSTANCE=../ops/myclub SCHULUNG_ENV=../ops/myclub/server-env/prod.env
```

`make folien` alone takes `SCHULUNG_INSTANCE` as well. The slides use `--color-brand-ink` and
`--color-brand-accent` from `theme.css`.

With `KEEP=1`, sign in at `http://127.0.0.1:18090` as one of the personas with the password
`Schulung2026!`: `vorstand@beispiel.de` (Erika Musterfrau, board and admin) or
`trainer@beispiel.de` (Max Mustermann, coach of Herren 1).

### Adding or changing a screenshot

1. Add a line to `shots.txt`:

   ```
   persona | route | file | click | scroll
   trainer | /termine/spiel/{trainer_game} | tr-termin_detail
   vorstand | /mitglieder/{vorstand_member} | vs-mitglied_stammdaten | Stammdaten | Vereinsfunktion
   ```

   - `persona`: `vorstand`, `trainer`, `vorstand-mobil`, `trainer-mobil`
   - `route`: path in the app; the seed scripts fill the placeholders listed at the top of
     `shots.txt`, such as `{vorstand_member}`, `{trainer_game}` or `{video}`
   - `click` (optional): label of a tab or button to click first
   - `scroll` (optional): text to scroll to the top
2. Run `make schulung SKIP_WEB_BUILD=1`.
3. Set `bild: <file> | <address>` on the slide in `folien.txt` and run `make folien`. It tells you if
   an image is missing from `shots.txt`.

## Ready-made slides in the repository

`docs/schulung/ausgabe/` holds the current slides in the Team Stuttgart design, made only from
invented data: `TeamWERK-Schulung.html` (one file, images and fonts embedded, loads nothing from
other servers) and `TeamWERK-Schulung.pdf` (one 16:9 page per slide). After a new `make schulung`,
run `make folien-export` and commit both files.

The workflow `pages.yml` publishes this folder, and only this folder, on GitHub Pages:
<https://team-stuttgart.github.io/teamwerk-oss/> (the slides) and
<https://team-stuttgart.github.io/teamwerk-oss/TeamWERK-Schulung.pdf>. It runs after every push to
`main` that changes the folder.

The fonts Hanken Grotesk and IBM Plex Mono are in `docs/schulung/tools/fonts/` (SIL Open Font License,
see the `OFL-*.txt` files there).

## Presenting and saving as PDF

- **Open:** `open docs/schulung/folien/index.html`
- **Present:** button *Präsentieren* or key `P`. Turn pages with the arrow keys, the space bar or a
  click (right half forward, left half back); `Esc` ends.
- **PDF:** print in the browser and save as PDF; every slide becomes a 16:9 page. In Chrome, enable
  **background graphics** and set the margins to none.

## Sharing

The slides are not committed. To share them, zip `docs/schulung/folien/` or publish it as a web page.

Every name, address, email, team, hall, opponent and text in the screenshots is invented, and no real
database is read. Still look at new screenshots before sharing them: a screenshot shows whatever the
page shows, for example the free disk space of the computer that took it.

New content for a screenshot belongs in the seed scripts, never copied from a real instance.
