# Desktop apps

Two apps for Windows and Mac complement TeamWERK. Download them on *Spielbetrieb → Videos* with
the button *Apps*, which suggests the version for your computer. If an app is not listed there,
your club has not published it.

| | TeamWERK-VideoEncoder | TeamWERK-VideoAnalyse |
|---|---|---|
| Purpose | compress and upload match videos | find and discuss scenes, shots and statistics |
| Mac | macOS 13 or later | Apple Silicon: macOS 14; Intel: macOS 13.4 |
| Windows | Windows 10 or later | Windows 10 or 11, 64-bit |

## First start

The apps have no paid developer certificate, so the system warns you the first time. Continue only
if you downloaded the app from your club's TeamWERK.

- **Mac:** open the download and move the app to *Applications*. Right-click it → *Open*. If macOS
  offers no *Open*, allow it in *System Settings → Privacy & Security*.
- **Windows:** when SmartScreen appears, choose *More info → Run anyway*. TeamWERK-VideoAnalyse is a
  ZIP file: extract it first, then start `teamwerk-videoanalyse.exe`.

Sign in to both with your TeamWERK address, email and password.

## TeamWERK-VideoEncoder

The app is the only way to upload videos. You can upload if you hold the video right (by default
coaches, sporting director and board), or if you have taken a duty for recording a match, for
exactly that match.

1. Choose the file or drag it into the window.
2. Select the team and the match, or enter a title.
3. Start. The app compresses the video on your computer and uploads it. This can take as long as
   the match or longer on an older computer. Keep the computer awake and connected to power.

After the upload the server prepares the video; it then appears in *Videos*. An interrupted upload
can be resumed. The limit is 15 GB per file.

Videos are deleted automatically some time after the season ends; you are warned beforehand.
Download those you want to keep.

## TeamWERK-VideoAnalyse

Loads a match and its report from TeamWERK, finds goals and scenes in the video, and produces shot
charts, statistics and playlists for team talks. The analysis runs entirely on your computer.

- **Watch** a finished analysis: videos marked *Analyse* have one. Open the match in the app and
  choose *Mit Analyse laden*.
- **Create** one: requires a few manual steps and some hours of computing time.
- **Share** it: *In TeamWERK ablegen* attaches the analysis to the video, without names. Everyone
  who may watch the video can then load it.

The first time you analyse, the app downloads recognition models: about 3.7 GB, or 0.2 GB on an Intel
Mac. You can watch existing analyses without them.

Detailed guide: `docs/usage.md` in the repository `teamwerk-oss-videoanalyse`.

> Videos and analyses show recognisable people, many of them minors. Keep them on your own computer,
> do not pass them on, and delete them when you no longer need them.
