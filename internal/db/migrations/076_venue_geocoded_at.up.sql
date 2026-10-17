-- Zeitpunkt des letzten automatischen Geocoding-Versuchs einer Spielstätte.
-- Der Start-Nachtrag (venues.AutoGeocode) fragt nur Orte ohne Versuch ab:
-- ein Ort ohne Treffer wird nicht bei jedem Neustart erneut an Nominatim
-- geschickt. Eine geänderte Adresse (CSV-Import) setzt den Wert zurück.
ALTER TABLE venues ADD COLUMN geocoded_at DATETIME;
