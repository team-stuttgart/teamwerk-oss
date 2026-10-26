-- Handball4All-Klassen-ID einer Staffel (gClassID) für die laufende Saison.
-- Der Spielplan-Abruf braucht sie; ohne gespeicherte ID musste jeder Abruf den
-- ganzen Katalog laden (rund elf Anfragen). Im Minutentakt des Ticker-Fensters
-- drosselte Handball4All das mit HTTP 429, und der Ticker kam nicht mehr dran.
-- Leer heißt: noch nicht aufgelöst, der Katalog-Lauf (06:00) trägt sie nach.
ALTER TABLE bwhv_staffeln ADD COLUMN class_id TEXT NOT NULL DEFAULT '';
