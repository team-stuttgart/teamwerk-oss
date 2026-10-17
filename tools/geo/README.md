# geo — Navigationslinks mit Koordinaten statt Adresse

Apple Maps weicht auf eine gleichnamige Straße im Nachbarort aus, wenn es eine
Hausnummer nicht kennt – auch wenn die PLZ angegeben ist
(`Lindenstr. 7, 54321 Musterbach` → Drittbach, 3,6 km daneben).
`geo` bestimmt die Koordinaten aus mehreren Quellen, prüft PLZ/Ort jedes Treffers
und gibt Apple- und Google-Maps-Links mit Koordinaten aus.

```sh
make build                     # bin/geo + bin/apple_geocode (Swift, braucht macOS)
bin/geo "Stadion Bachtal, Lindenstr. 7, 54321 Musterbach"
bin/geo < adressen.txt         # eine Adresse pro Zeile, # = Kommentar
bin/geo -open "…"              # Apple-Maps-Link direkt öffnen (?daddr=, ohne q=)
bin/geo -compare < adressen.txt   # Nominatim-Ansätze (TeamWERK) gegen geo-Ziel
GOOGLE_MAPS_API_KEY=… bin/geo "…"   # Google Geocoding als zusätzliche Quelle
```

Google-Ergebnisse nur zum Vergleich: Googles Nutzungsbedingungen verbieten, sie dauerhaft zu
speichern oder außerhalb einer Google-Karte zu verwenden – also nicht in TeamWERK importieren.
Nur macOS: der Apple-Geocoder läuft über MapKit (`apple_geocode.swift`).

Eingabeformat: `[Name,] Straße Nr, [PLZ] Ort`

## Quellen

| Quelle         | Abfrage                                  |
|----------------|------------------------------------------|
| Apple Adresse  | CLGeocoder mit der vollen Adresse – so verhält sich Apple Maps bei Adresseingabe |
| Apple Suche    | MKLocalSearch „Straße Nr, Ort“ ohne PLZ  |
| Apple Name     | MKLocalSearch „Name Ort“ (nur mit Name)  |
| OpenStreetMap  | Nominatim, strukturierte Suche           |
| Google         | Geocoding API (nur mit API-Key)          |

Treffer in anderer PLZ oder anderem Ort werden verworfen. Ziel ist der genaueste
verbleibende Treffer: Ort/POI per Name > Hausnummer > nur Straße; bei Gleichstand
Google > Apple > OSM.

## Hallenliste für TeamWERK

Aus dem Repo-Root:

```sh
make hallen-koordinaten HALLEN="Hallenliste_Gesamt_….csv"     # BWHV-Liste (TeamWERK-Format) → tools/geo/hallen-koordinaten.csv
make hallen-koordinaten HALLEN=… LIMIT=20                       # Probelauf
make hallen-pruefen                                             # Zeilen mit pruefen=ja auflisten
```

Direkt: `bin/geo -hallen <datei> -out <csv> [-bezirk "Baden-Württemberg"] [-limit n]`, `bin/geo -pruefen <csv>`.
Gelesen werden die BWHV-Liste (UTF-8, „,“, Kopfzeile `Name,Nummer,…`) und der Gesamtexport
`hallenliste.csv` (ISO-8859-1, „;“) – das Format wird erkannt.

Der Lauf **setzt immer fort**: er hängt an `-out` an und überspringt dort schon
enthaltene Hallennummern – nach einem Abbruch (auch Strg+C) einfach erneut starten.
Eine beim Abbruch abgeschnittene letzte Zeile wird verworfen, Hallen mit
„Apple-Fehler“ (Drosselung bis zuletzt) werden beim nächsten Lauf neu ermittelt.
Von vorn nur ausdrücklich: `make hallen-koordinaten HALLEN=… NEU=1` bzw. `-neu`;
die bisherige Datei bleibt als `<datei>.<zeit>.bak` erhalten. Drosselt Apple, wartet er (30 s, verdoppelnd).
Dauer: einige Sekunden je Halle (Nominatim 1 Anfrage/s, mehrere Apple-Abfragen).

Ausgabe (CSV): `nummer,name,plz,ort,strasse,lat,lon,quelle,genauigkeit,streuung_m,apple_adresse_abstand_m,pruefen,grund`

- `pruefen=ja` mit Grund in `grund`:
  - `nur Straße`: die Hausnummer ist keiner Quelle bekannt,
  - `Quellen weichen ab`: keine zweite Abfrage im richtigen Ort liegt höchstens
    100 m vom Ziel entfernt (ein einzelner Ausreißer allein markiert nicht mehr;
    `streuung_m` zeigt weiterhin den größten Abstand),
  - `Apple-Adresse weicht ab`: Apple Maps landet mit der Adresse über 300 m daneben,
  - `kein Treffer im Ort`, `Apple-Fehler`.

  Vor dem Import von Hand ansehen (Koordinaten in der Datei korrigieren oder Zeile löschen).
- `apple_adresse_abstand_m`: wohin Apple Maps bei Adresseingabe führen würde.

Import in TeamWERK: Veranstaltungsorte → Menü → **Koordinaten importieren**
(`POST /api/venues/coordinates/import`). Zuordnung über Hallennummer + PLZ + Straße;
von Hand gepflegte Koordinaten bleiben unverändert.
