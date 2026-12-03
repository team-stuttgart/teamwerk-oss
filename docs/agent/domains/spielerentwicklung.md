# Spielerentwicklung

> Nicht per `@` importiert — lesen, bevor du hier arbeitest: `internal/development`, `/spielerentwicklung`, Block `spielerentwicklung`, Migration `099`.

## Gotchas

**Bewertender ist ein Konto, kein Name:** `development_assessments.rater_user_id` zeigt auf `users.id`, eine Zeile je Runde × Spieler × Bewertendem (`UNIQUE`). Der Anzeigename kommt über das verknüpfte Mitglied (`raterNameSQL`, `users` hat keine Namensspalte), ein Konto ohne Mitglied erscheint als „Ohne Namen“. `PUT …/assessment` schreibt ausschließlich die Spalte des Aufrufers und ersetzt deren Werte vollständig; eine Abgabe ohne Werte und Texte löscht die Spalte (zurückgezogen). Eine fremde Spalte zu ändern gibt es nicht, auch nicht für Admins.

**Kompetenzen werden je Runde eingefroren:** Beim Anlegen kopiert `CreateRound` die nicht archivierten Kompetenzen samt Reihenfolge nach `development_round_competencies`. Archivieren, Umsortieren oder Neuanlegen im Profil verändert bestehende Runden nicht; die **Bezeichnung** kommt dagegen live aus `competencies` (eine Umbenennung korrigiert auch alte Runden). Bewertet werden darf nur, was zur Runde gehört (sonst 400). `competency_id` hat bewusst kein `ON DELETE CASCADE`: eine benutzte Kompetenz löscht man nicht (409 `competency_in_use`), man archiviert sie.

**Gesamtdurchschnitt = Mittel der Kompetenzmittel:** `summarize` (`aggregate.go`) mittelt erst je Kompetenz über alle Bewertenden, dann über die Kompetenzen mit Wert. Das Mittel aller Einzelwerte wäre falsch gewichtet (wer mehr Felder ausfüllt, zählte stärker). Das Frontend rechnet beim Bearbeiten genauso (`averagesOf`/`overallOf` in `lib/playerDevelopment.ts`).

**Zugriff über den Kader, beim Spieler über die aktive Saison:** Runden, Kader und Bewertungen prüfen `claims.CanInKader(spielerentwicklung, …, kader_id)` im Handler (fremd → 404, nur lesend → 403). Verlauf und Entwicklungsprofil eines Spielers (`/api/members/{id}/development*`, Authenticated-Tier) öffnet vereinsweites Recht **oder** ein Kader der **aktiven** Saison, dem der Spieler im Stamm- oder erweiterten Kader angehört (`memberAccess`, Muster Trainingstagebuch). Wer so Zugriff hat, sieht den **ganzen** Verlauf, auch Runden früherer Saisons und anderer Trainer, denn darum geht es; der Trainer der Vorsaison verliert den Zugriff mit dem Kaderwechsel.

**Kompetenzprofil pflegt nur vereinsweites Schreibrecht:** Router `RequireClubPermission(spielerentwicklung, write)`; ein Trainer mit dem Block nur im Kader bekommt 403. Der Block ist ab `read` sensibel (nur Admin vergibt ihn), weil es um Einschätzungen meist Minderjähriger geht.

**Rundenansicht zeigt den aktuellen Kader:** Die Spieler einer Runde sind Stamm- plus erweiterter Kader zum Abrufzeitpunkt (ohne Ausgetretene). Bewertungen eines Spielers, der den Kader verlassen hat, bleiben gespeichert und erscheinen in seinem Verlauf, aber nicht mehr in der Runde; `GET/PUT …/players/{memberId}` antwortet für ihn mit 404. Übungsgruppen (`kind='practice'`) haben keine Runden (409 `practice_group`, erst nach der Rechteprüfung).

**Keine Löschfrist:** Bewertungen und Profil hängen per `ON DELETE CASCADE` am Mitglied; eine automatische Löschung (etwa nach Austritt) gibt es noch nicht, und `Konto schließen` (`internal/auth/close.go`) fasst diese Tabellen nicht an.
