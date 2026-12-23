# Training slides for club officials

A presentation for board, coaches and treasurer: why TeamWERK, the core concepts (season → squad →
team, user and member, club functions), and one slide per feature with its purpose, its place in the
app and a real screenshot. The slides are in German, like the app.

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
│   ├── anon.py         anonymises the copy of the database
│   └── shots.mjs       takes the screenshots with Playwright
└── .build/             demo database, binary, server log (not committed)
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
| `funktion` | feature with screenshot | `weg`, `titel`, `absicht`, `rollen`, `rollen-text`, `rollen-zusatz`, `bild`, `bild-ganz`, `alt`, `hinweis` | at most three |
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
| `alt` | description for screen readers (default „Screenshot: Titel“) |
| `hinweis` | small print at the bottom left, default `Beispieldaten · Namen anonymisiert` |

Style: one sentence of purpose, at most three short bullets, and let the image speak. The easiest way
to add a slide is to copy one of the same type.

### Changing the look

Colours, fonts and layout are in `tools/vorlage.html`; `<!-- FOLIEN -->` marks where the slides are
inserted. Add a new type of slide in `tools/folien.py`: an entry in `TYPES` (allowed fields), a
function `r_…` that builds the HTML, and an entry in `RENDER`.

## Taking new screenshots

`make schulung` recreates all images in `folien/img/` from the current state of the app, in 3 to 4
minutes:

1. It copies the **local** `teamwerk.db` to `.build/demo.db`. It refuses paths below
   `/var/lib/teamwerk`.
2. It **anonymises** the copy (`anon.py`). If a real full name remains in a free text, it aborts.
3. It builds frontend and binary and starts a demo server on the copy, with empty media folders, no
   email and no push.
4. It takes the screenshots listed in `shots.txt` (desktop 1600 px, phone 600 px wide, JPEG).

The server then stops; demo database and log stay in `.build/` until the next run.

**Requirements:** a local `teamwerk.db`, `pnpm -C web install`, Chromium for Playwright
(`pnpm -C web exec playwright install chromium`), `sqlite3` and `python3`.

| Variable | Effect |
|---|---|
| `SRC_DB=path/to.db` | another source database than `./teamwerk.db` |
| `SKIP_WEB_BUILD=1` | use the existing frontend build |
| `KEEP=1` | keep the demo server running so that you can click through it |
| `SCHULUNG_VORSTAND=10` | user ID that becomes the persona `vorstand@beispiel.de` |
| `SCHULUNG_TRAINER=11` | user ID that becomes the persona `trainer@beispiel.de` |
| `SCHULUNG_PORT=18090` | port of the demo server |

With `KEEP=1`, sign in at `http://127.0.0.1:18090` as one of the personas with the password
`Schulung2026!`. The personas need matching club functions (board, or coach of a team in the active
season); `anon.py` warns if one is missing.

### Adding or changing a screenshot

1. Add a line to `shots.txt`:

   ```
   persona | route | file | click | scroll
   trainer | /termine/spiel/{trainer_game} | tr-termin_detail
   vorstand | /mitglieder/{vorstand_member} | vs-mitglied_stammdaten | Stammdaten | Vereinsfunktion
   ```

   - `persona`: `vorstand`, `trainer`, `vorstand-mobil`, `trainer-mobil`
   - `route`: path in the app; `anon.py` fills the placeholders `{vorstand_member}`,
     `{trainer_team}` and `{trainer_game}`
   - `click` (optional): label of a tab or button to click first
   - `scroll` (optional): text to scroll to the top
2. Run `make schulung SKIP_WEB_BUILD=1`.
3. Set `bild: <file> | <address>` on the slide in `folien.txt` and run `make folien`. It tells you if
   an image is missing from `shots.txt`.

## Presenting and saving as PDF

- **Open:** `open docs/schulung/folien/index.html`
- **Present:** button *Präsentieren* or key `P`. Turn pages with the arrow keys, the space bar or a
  click (right half forward, left half back); `Esc` ends.
- **PDF:** print in the browser and save as PDF; every slide becomes a 16:9 page. In Chrome, enable
  **background graphics** and set the margins to none.

## Sharing: check for personal data first

The slides are the result of one instance and are not committed. To share them, zip
`docs/schulung/folien/` or publish it as a web page.

The screenshots show the **real app with a real structure** but **replaced people**:

- **Replaced:** names (also in messages and event texts), email addresses, logins, phone numbers,
  addresses, day and month of birth, chat and announcement texts, comments, reasons for absence,
  names of practice groups
- **Not replaced:** names of teams, halls and opponents, name and address of the club, notes on
  events, names of chat groups, numbers. The script does not recognise nicknames or personal details
  there.

**Look at every new screenshot before sharing it.** If something personal appears, extend `anon.py`
(the list `TEXT`, or an `UPDATE` of its own) and create the images again.
