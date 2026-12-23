# geo: coordinates for navigation links

If Apple Maps does not know a house number, it may navigate to a street of the same name in a
neighbouring village, even if the postcode is given. `geo` determines coordinates from several
sources, checks postcode and town of every result, and prints Apple Maps and Google Maps links with
coordinates.

**macOS only:** the Apple geocoder uses MapKit (`apple_geocode.swift`).

```sh
make build                     # bin/geo + bin/apple_geocode
bin/geo "Stadion Bachtal, Lindenstr. 7, 54321 Musterbach"
bin/geo < addresses.txt        # one address per line, # = comment
bin/geo -open "…"              # open the Apple Maps link
bin/geo -compare < addresses.txt    # compare Nominatim approaches with the result of geo
GOOGLE_MAPS_API_KEY=… bin/geo "…"   # Google Geocoding as an additional source
```

Input format: `[Name,] Street No, [Postcode] Town`

**Use Google results for comparison only.** Google's terms forbid storing them permanently or using
them outside a Google map, so do not import them into TeamWERK.

## Sources

| Source (as printed) | Query |
|---|---|
| Apple Adresse | CLGeocoder with the full address, as Apple Maps does when you enter it |
| Apple Suche | MKLocalSearch "street no, town" without the postcode |
| Apple Name | MKLocalSearch "name town" (only with a name) |
| OpenStreetMap | Nominatim, structured search |
| Google | Geocoding API (only with an API key) |

Results with a different postcode or town are discarded. The target is the most accurate remaining
result: place by name > house number > street only; if equal, Google > Apple > OSM.

## Hall list for TeamWERK

From the root of the repository:

```sh
make hallen-koordinaten HALLEN="hall-list.csv"   # BWHV list → tools/geo/hallen-koordinaten.csv
make hallen-koordinaten HALLEN=… LIMIT=20        # trial run
make hallen-pruefen                              # list rows with pruefen=ja
```

Directly: `bin/geo -hallen <file> -out <csv> [-bezirk "Baden-Württemberg"] [-limit n]` and
`bin/geo -pruefen <csv>`. Both the BWHV list (UTF-8, comma, header `Name,Nummer,…`) and the full
export `hallenliste.csv` (ISO-8859-1, semicolon) are recognised.

**A run always continues where it stopped:** it appends to `-out` and skips halls already there. After
an interruption, simply start it again. An incomplete last line is discarded, and halls with
`Apple-Fehler` (throttled) are tried again. To start over, use `NEU=1` or `-neu`; the old file is kept
as `<file>.<time>.bak`. If Apple throttles, the tool waits (30 s, doubling). A hall takes a few
seconds.

Output columns:
`nummer,name,plz,ort,strasse,lat,lon,quelle,genauigkeit,streuung_m,apple_adresse_abstand_m,pruefen,grund`

- `pruefen=ja` means: check by hand before importing (correct the coordinates or delete the row).
  The reason is in `grund`:

  | `grund` | Meaning |
  |---|---|
  | `nur Straße` | no source knows the house number |
  | `Quellen weichen ab` | no second result in the right town within 100 m of the target |
  | `Apple-Adresse weicht ab` | entering the address in Apple Maps leads more than 300 m away |
  | `kein Treffer im Ort` | no result in the right town |
  | `Apple-Fehler` | Apple did not answer |

- `streuung_m` is the greatest distance between the sources.
- `apple_adresse_abstand_m` is how far off Apple Maps would be if you entered the address.

**Import:** in TeamWERK, open *Veranstaltungsorte* → menu → *Koordinaten importieren*
(`POST /api/venues/coordinates/import`). Halls are matched by number, postcode and street;
coordinates maintained by hand stay unchanged.
