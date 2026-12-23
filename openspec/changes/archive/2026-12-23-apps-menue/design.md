## Context

Variante C aus der vboard-Abstimmung („Passend zum Rechner“), der Knopf heißt „Apps“. Die
APIs liefern `version` schon heute mit, die Oberfläche zeigte sie nicht.

## Decisions

- **Erkennung im Browser, keine Server-Logik.** `navigator.userAgentData.platform` bzw.
  `navigator.platform` und der User-Agent. iPadOS meldet „Macintosh“, hat aber Touch
  (`maxTouchPoints > 1`) und zählt als „anderes Gerät“.
- **Prozessor eines Macs:** `getHighEntropyValues(['architecture'])` (Chromium, `arm`/`x86`).
  Safari und Firefox verraten ihn nicht. Dann kommt Apple Silicon nach vorn (alle Macs seit 2020),
  „Mac mit Intel“ steht als Link direkt darunter. Eine Rückfrage im Menü wäre ein Klick mehr für
  fast alle.
- **Version einmal je App:** im Hauptknopf; ohne Hauptknopf vor den Links („Version 1.91.0 für:“).
  Die Größe steht am Hauptknopf, bei den Links als Tooltip.
- **Lizenztexte des Encoders** bleiben aus dem Menü (wie bisher), der Server listet sie weiter.
- **Alte Dateinamen** bleiben in den Whitelists erlaubt, damit ein Server mit altem Stand im
  Verzeichnis weiter ausliefert, bis die neuen Releases veröffentlicht sind.
- **Veröffentlichen bleibt hier** (`make publish-*`), wo SSH-Ziel und Verzeichnisse stehen; die
  App-Repos bauen und legen Releases an.

## Risks / Trade-offs

- Ein Intel-Mac mit Safari bekommt Apple Silicon vorgeschlagen; Gegenmittel ist der Link direkt
  darunter. Die VideoAnalyse startet auf dem falschen Mac nicht, der Encoder ist Universal.
