-- Offline ermittelte Hallen-Koordinaten je BWHV-Hallennummer (Werkzeug geo:
-- Apple-Geocoder und Nominatim mit Ortsprüfung, von Hand durchgesehen).
-- Nominatim kennt viele Hausnummern nicht und liefert dann nur die
-- Straßenmitte; diese Werte haben deshalb Vorrang vor dem Geocoding.
-- street/postal_code halten die Adresse fest, für die der Punkt bestimmt
-- wurde: ändert sich die Adresse einer Spielstätte, gilt er nicht mehr.
CREATE TABLE hall_coordinates (
    hall_number  INTEGER PRIMARY KEY,
    street       TEXT    NOT NULL,
    postal_code  TEXT    NOT NULL,
    latitude     REAL    NOT NULL,
    longitude    REAL    NOT NULL,
    source       TEXT    NOT NULL DEFAULT '',
    precision    TEXT    NOT NULL DEFAULT '',
    needs_review INTEGER NOT NULL DEFAULT 0,
    imported_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Herkunft der Koordinaten einer Spielstätte: 'manual' (Formular, nie
-- überschrieben), 'geocoder' (Nominatim), 'hall_list' (hall_coordinates).
-- Bestand: geocoded_at gesetzt → Start-Nachtrag (geocoder); sonst ist nicht
-- unterscheidbar, ob von Hand oder beim Speichern ermittelt → 'legacy',
-- das der Hallenkoordinaten-Import wie 'geocoder' ersetzen darf.
ALTER TABLE venues ADD COLUMN coordinates_source TEXT;
UPDATE venues SET coordinates_source = CASE WHEN geocoded_at IS NOT NULL THEN 'geocoder' ELSE 'legacy' END
 WHERE latitude IS NOT NULL;
