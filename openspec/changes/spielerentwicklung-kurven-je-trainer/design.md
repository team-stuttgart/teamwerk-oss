# Design: Entwicklungskurven je Kompetenz und Trainer

## Daten

`GetMemberDevelopment` lädt heute alle Bewertungen des Spielers (`all`) einmal und
rechnet daraus Verlauf, Profil und Bewertenden-Vergleich. Die neuen Reihen entstehen
aus derselben Menge, ohne weitere Abfrage je Runde:

```json
"competency_series": [
  { "competency_id": 1, "label": "Passqualität", "archived": false,
    "points": [
      { "round_id": 11, "scores": { "7": 5, "9": 4 }, "average": 4.5 },
      { "round_id": 14, "scores": { "7": 7, "9": 8, "12": 8 }, "average": 7.67 }
    ] }
]
```

- Schlüssel von `scores` ist die `user_id` des Bewertenden; Namen stehen schon in
  `raters`. Runden-Metadaten (Titel, Datum, Status) in `series` bzw. einer
  ungefilterten Rundenliste `rounds` (neu, gleiche Form wie `series` ohne Filter).
- Kompetenzen über `competency_id` zugeordnet; die je Runde eingefrorene Menge
  bestimmt, ob ein Punkt existiert. Archivierte Kompetenzen bleiben mit
  `archived: true` sichtbar, solange Werte existieren.
- `competency_series` und `rounds` ignorieren `?rater=`: der Filter bleibt
  für bestehende Aufrufer erhalten, das neue Frontend filtert in der Legende.
- Reihenfolge der Kompetenzen wie im aktuellen Kompetenzprofil (`sort_order`),
  archivierte zuletzt.

## Darstellung

- Ein SVG-Baustein `TrendChart` (Erweiterung von `DevelopmentChart`): Achse 1–10,
  x = Runden in zeitlicher Folge, eine Linie je Bewertendem (1,6 px, Kreis-Marker),
  Schnitt 3 px `brand-ink`. Farben aus einer festen Folge von Marken-Tokens; ab dem
  dritten Bewertenden zusätzlich Strichmuster, damit nicht nur die Farbe
  unterscheidet. Gleiche Werte werden um 1–2 px versetzt, damit Linien sichtbar
  bleiben.
- Offene Runde: grau hinterlegter Bereich, Schnitt als hohler Punkt.
- Kleine Diagramme: Desktop drei Spalten, Handy untereinander, nach drei
  Kompetenzen „n weitere“.
- Abweichungs-Hinweis: jüngste Runde mit mindestens zwei Werten,
  max − min ≥ 2.
- Legende: Chip je Bewertendem plus „Ø alle Trainer“; Zustand pro Seite, nicht
  gespeichert.

## Entscheidungen (beim Apply, jeweils der Vorschlag)

1. Bewertende, die nicht mehr im Kader sind, erscheinen weiter mit Namen (wie in
   `raters`), nicht ausgegraut.
2. Nur eine Runde: Punkte ohne Linie; die Karte bleibt sichtbar. Dasselbe gilt für
   jeden einzelnen Wert zwischen zwei Lücken.
3. Mini-Kurve je Spieler in Mein Team › Entwicklung: nicht Teil dieses Changes.
4. Die Legende blendet zusätzlich den Durchschnitt aus („Ø alle Trainer“); die
   Bewertungsmatrix öffnet das Detail anstelle der Matrix, Schließen führt zurück
   (eigene, ungespeicherte Eingaben bleiben erhalten).
5. `DevelopmentChart` ist in `TrendChart` aufgegangen und entfernt.
6. Nach Durchsicht entfällt das Diagramm „Durchschnitt im Verlauf“ samt Trainer-
   Linien und damit `rater_series`; die Legende und der Vergleich der Trainer
   (Anzahl, Ø) stehen jetzt in der Karte „Kompetenzen im Verlauf“.
