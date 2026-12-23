# TeamWERK documentation

| I want to … | Start here |
|---|---|
| **use** TeamWERK as a member, parent, coach, board member or treasurer | [Usage](usage/README.md) |
| **run** an instance for a club | [Operations](operations/README.md) |
| **change** the code | [Development](development/README.md) |

The user interface is German. The usage guides therefore quote German labels and
explain them in English. The app itself ships a German handbook (link *Anleitung* at the
bottom of the menu, source: `web/public/benutzerhandbuch.html`).

## The TeamWERK family

| Project | What it is | Repository |
|---|---|---|
| **TeamWERK** | the web app and server for a handball club | `teamwerk-oss` (this one) |
| **TeamWERK-VideoEncoder** | desktop app that encodes match videos and uploads them | `teamwerk-oss-videoencoder` |
| **TeamWERK-VideoAnalyse** | desktop app that analyses match videos (formerly SpielWERK) | `teamwerk-oss-videoanalyse` |

How the three work together: [Desktop apps](usage/apps.md).

## What belongs in this repository

Everything here applies to any club. Values of a real instance (hosts, providers,
contacts, backup targets, monitoring accounts, incident reports) belong in the
operator's own private repository. Examples use `example.org`, documentation IP
addresses and invented people.
