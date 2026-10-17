# Beispielinstanzen

Drei **fiktive** Vereine, die zeigen, wie sich eine TeamWERK-Instanz ohne
Codeänderung an einen Verein anpasst. Alle Namen, Adressen und Domains sind
erfunden (`.example` nach RFC 2606).

```bash
make beispiel-setup                 # alle drei einrichten (Daten in ./local/<name>/)
make beispiel-run                   # alle drei parallel starten
make beispiel-run V=nordheim        # nur einen
```

Zugangsdaten des Admins stehen nach dem Einrichten in
`local/<name>/admin-zugang.txt`.

| | SV Musterstadt | HSG Nordheim-Südhausen | TV Kleinbach |
|---|---|---|---|
| Adresse | http://localhost:8081 | http://localhost:8082 | http://localhost:8083 |
| Profil | großer Verein, Abteilung Handball | Spielgemeinschaft zweier Stammvereine | kleiner Dorfverein |
| Farben (`theme.css`) | Blau / Gold | Grün / Orange | Weinrot / Rosé |
| Oberfläche (`UI_VARIANT`) | klassisch | Eckfahne | klassisch |
| Verbandsabruf (`BWHV_ORG_ID`) | an (216) | aus | aus |
| Hallen-Geocoding | öffentlicher Dienst | aus | aus |
| Analytics | – | Matomo-kompatibel (fiktive Adresse, erscheint in der CSP) | – |
| Passwortregeln | Standard (12) | Standard (12) | 16 Zeichen, Historie 5, Sperre nach 3 Fehlversuchen |
| Datenschutzerklärung | gepflegt | ungepflegt (Vorlage mit Hinweis) | gepflegt |
| Begrüßungsmail | eigener Text | eigener Text | Standardtext |
| Stammvereine | – | TV Nordheim 1888, SC Südhausen | – |
| zusätzliche Vereinsfunktion | Jugendleitung (Mitglieder lesen, Training, Mitteilungen) | SG-Koordination (Kader, Spielbetrieb) | Hallenwart (Dienste verwalten) |

**Musterstadt** ruft mit `BWHV_ORG_ID=216` und dem öffentlichen Geocoder Daten
von außen ab, sobald Staffeln bzw. Hallen gepflegt sind. Die beiden anderen
Instanzen bleiben vollständig lokal.

## Aufbau einer Instanz

| Datei | Wirkung |
|---|---|
| `instance.env` | Env-Werte, die die Grundwerte von `scripts/local.sh` überschreiben (Name, Port, Schalter). Dieselben Schlüssel gelten auf einem Server in `/etc/teamwerk/env`. |
| `assets/` | wird `INSTANCE_ASSETS_DIR`: `logo.svg`, `icons/*.png`, `theme.css` (`--color-brand-ink`, `--color-brand-accent`, weitere `--color-brand-*`). Logo und Icons erzeugt `scripts/gen-icons.py --out <dir> --ink RRGGBB --accent RRGGBB`. |
| `seed.sql` | einmalig nach den ersten Migrationen: Einstellungen, die sonst der Vorstand in der App pflegt (Datenschutz, Begrüßungsmail, Verbandsnamen, Stammvereine, Vereinsfunktionen). `INSERT OR IGNORE`, spätere Änderungen in der App bleiben erhalten. |

Ein eigener Verein entsteht, indem man einen der Ordner kopiert und die Werte
anpasst; `make beispiel-setup V=<ordnername>` richtet ihn ein.
