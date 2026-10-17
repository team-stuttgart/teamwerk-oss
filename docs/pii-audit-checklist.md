# Prüfweg: Repository frei von personenbezogenen Daten

Wiederholbare Prüfung vor jeder Veröffentlichung eines Repos (erster
öffentlicher Push, neues Superset, Spiegel, Fork für Dritte) und nach jedem
Verdacht. Hintergrund: Vorfall vom 11.10.2026
(Vorfallbericht im Repository des betreibenden Vereins).

Ergebnis und Freigabe werden in `docs/RELEASE_CHECKLIST.md` eingetragen.

## Grundsatz

Die Prüfung gibt **nur Fundorte** aus (Pfad, Blob-ID, Anzahl), nie den
gefundenen Text. Die Namensliste ist selbst personenbezogen und liegt nur lokal
(`~/.config/teamwerk/pii-denylist.txt`, Modus 600); sie wird nie kopiert,
committet oder in Tickets und Chats eingefügt. Befehle, die Treffertext
ausgeben (`rg -o`, `grep` ohne `-c`/`-l` gegen die Liste), sind für diese
Prüfung tabu.

## Schritte

1. **Frischer Klon** des zu prüfenden Repos, alle Refs:
   `git clone --mirror <url> pruefung.git && git clone pruefung.git pruefung`
   (der Mirror enthält auch `refs/pull/*`, die beim normalen Klon fehlen).
2. **Namensliste aktualisieren:** `make pii-denylist` (liest die aktuelle
   Prod-DB read-only). Nur so werden auch Personen erkannt, die seit der letzten
   Prüfung dazugekommen sind.
3. **Audit über die gesamte Historie:** `scripts/pii-audit.sh` im Klon.
   Prüft Pfade (Datenbanken, Dumps, `storage/`), SQLite-Inhalt unter jedem
   Namen, Namen und Adressen aus der Namensliste sowie Mailadressen bei
   Endkunden-Providern außerhalb von `testdata/`. Erwartet: Exit 0. Laufzeit
   rund 20 Minuten (Namensabgleich ohne Groß-/Kleinschreibung über alle Blobs).
4. **Funde einzeln lokal ansehen:** `git cat-file blob <id>`; nicht in Tickets
   kopieren. Echte Daten → Historie bereinigen (`git filter-repo`, siehe
   Vorfallbericht Abschnitt 3), dann ab Schritt 1 wiederholen. Gewollt
   öffentliche Angaben (Impressum, Verantwortlicher der Datenschutzerklärung,
   Funktionsadressen) gehören in `~/.config/teamwerk/pii-allowlist.txt`.
5. **Sichtprüfung** der Dateien, die keine Liste erkennt: Diagnose-Notizen,
   Screenshots und Bilder (`git log --all --stat -- '*.png' '*.jpg'`),
   Freitext in Specs und Tests.
6. **Vier-Augen-Review:** Eine zweite Person wiederholt Schritt 3 auf ihrem
   Rechner mit eigener, frisch erzeugter Namensliste und bestätigt Exit 0.
7. **Eintragen** in `docs/RELEASE_CHECKLIST.md`: Datum, geprüfter Commit,
   beide Prüfenden, Ergebnis.

## Laufend (ohne Veröffentlichung)

- `scripts/pii-scan.sh` läuft in `pre-commit`, `commit-msg` und `pre-push`
  (`make hooks`). Fehlt die Namensliste, bricht er ab; `make pii-denylist`.
- Die CI meldet ein öffentliches Repo ohne bestandenes Gate
  (Sichtbarkeits-Wächter in `.github/workflows/ci.yml`).
