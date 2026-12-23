# Publishing the desktop apps

TeamWERK offers both desktop apps in the menu *Apps* on the *Videos* page. The files are
served by your own server, so users need no GitHub access. The menu lists only what you have
published.

| App | Make target | Source (`.env`) | Directory on the server |
|---|---|---|---|
| TeamWERK-VideoEncoder | `make publish-encoder` | `ENCODER_REPO` | `VIDEO_ENCODER_DIR` |
| TeamWERK-VideoAnalyse | `make publish-videoanalyse` | `VIDEOANALYSE_REPO` | `SPIELWERK_DIR` |

`SPIELWERK_DIR`, the route `/api/spielwerk/downloads` and the alias `SPIELWERK_REPO` still
carry the app's former name.

```bash
# .env
ENCODER_REPO=owner/teamwerk-oss-videoencoder
VIDEOANALYSE_REPO=owner/teamwerk-oss-videoanalyse
```

```bash
make publish-encoder                    # latest release
make publish-videoanalyse TAG=v1.2.3    # a specific one
make publish-encoder ENV=beta           # to the beta instance
```

You need the GitHub CLI `gh`, signed in with read access to the repositories. Files are
replaced as a whole, so users never see a mixture of versions. No backup is needed.

## Requirements on the server

- **Videos:** set `VIDEO_STORAGE_DIR` to a large volume. A file may be up to 15 GB. Uploads
  that would leave less than `VIDEO_RESERVED_BYTES` free are rejected.
- **Analyses:** `VIDEO_ANALYSIS_DIR`, about 25 MB per match. nginx must accept uploads of
  110 MB on this route; the supplied template does.
- **Older playback devices:** if a device cannot play H.265, set
  `VIDEO_ENCODE_PROFILE=h264-720p`. The encoder asks the server for the profile each time, so
  no new app version is needed. Existing videos stay as they are.

Neither app is signed with a paid developer certificate. How users open them the first time is
described in [Desktop apps](../usage/apps.md#first-start).
