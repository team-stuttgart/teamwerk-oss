# Release-Checkliste: Veröffentlichung

Freigabe für den ersten öffentlichen Push und jede weitere Veröffentlichung
eines Repos (Change `opensource-release-readiness`, Prüfweg aus
`opensource-1-pii-cleanup`).

Der Sichtbarkeits-Wächter in `.github/workflows/ci.yml`
(`scripts/visibility-gate.sh`) liest die folgende Zeile. Solange sie nicht
`bestanden` lautet, ist jeder CI-Lauf auf einem öffentlichen Repo rot.

Gate „Veröffentlichung“: offen

## Prüfweg (docs/pii-audit-checklist.md)

Geprüft wird das **gebaute öffentliche Repo** (`scripts/build-public-repo.sh <ziel>`:
gefilterte Kopie nach `scripts/public-exclude.txt`, ein Commit, neuer Modulpfad),
nicht das Vereins-Repo.

| Schritt | Ergebnis | Datum | Geprüfter Commit | Person |
|---|---|---|---|---|
| Scan auf Host-/Vereinswerte (`scripts/public-scan.sh`, Exit 0) | sauber | 12.10.2026 | Kopie vom 12.10.2026 (Quell-Commit in deren Commit-Message) | automatisiert |
| Audit über die gesamte Historie (`scripts/pii-audit.sh`, Exit 0; Namensliste vom 11.10.2026) | kein Fund (1676 Blobs) | 12.10.2026 | Kopie vom 12.10.2026 (Quell-Commit in deren Commit-Message) | automatisiert |
| Kopie eigenständig grün (`go test ./...`, `pnpm -C web build/test`, `openspec validate --all`, Encoder-Tests) | grün | 12.10.2026 | Kopie vom 12.10.2026 (Quell-Commit in deren Commit-Message) | automatisiert |
| Namensliste unmittelbar vor dem Push aus der aktuellen Prod-DB erneuern (`make pii-denylist`) und Audit wiederholen | | | | |
| Sichtprüfung Bilder (Icons, Logo, Encoder-Icon), Diagnose-Notizen, Freitext | | | | |
| Vier-Augen-Review mit eigener Namensliste (Exit 0) | | | | |

Erst wenn alle Zeilen ausgefüllt sind, wird die Gate-Zeile oben auf
`bestanden` gesetzt — im öffentlichen Repo, bevor es öffentlich geschaltet wird.

## Meilensteine

### M1 — erster öffentlicher Push (unumkehrbar)

| Kriterium | Change | Stand |
|---|---|---|
| Prüfweg oben vollständig, Gate `bestanden` | ① | offen (Vier-Augen-Review) |
| Vereinsidentität, Mails, Theming aus Konfiguration | ② | erledigt (archiviert 12.10.2026) |
| Fachliche Vereinsdaten aus der Instanz | ⑧ | erledigt (archiviert 12.10.2026) |
| Deploy-Tooling ohne Instanz-Werte, Scan-Gate in CI | ⑤ | erledigt bis auf echten Deploy aus dem Superset |
| Lizenz, Leitfäden, Self-Hosting, Quellcode-Link | ④ | erledigt bis auf Trockenlauf durch eine fremde Person |
| Öffentliches Repo als gefilterte Ein-Commit-Kopie (`UlrichFrank/teamwerk-oss`), vorerst privat, ohne Deploy/Monitoring | ⑦ Schritt 2 | angelegt und gepusht (13.10.2026) |
| Betrieb, Monitoring, Alerting im privaten Ops-Repo `UlrichFrank/teamwerk-ops`, inaktiv | ⑦ | angelegt (13.10.2026) |
| Repository öffentlich schalten | — | **nur nach ausdrücklicher Freigabe** |

### M2 — 1.0-Ankündigung

| Kriterium | Change |
|---|---|
| Zweisprachig (de/en) | ⑥ |
| Ops-Workflows auf das Basis-Repo umgebaut und aktiviert, erster Prod-Deploy daraus, altes Repo archiviert | ⑦ Schritt 3–5 |
| Fremde Person folgt CONTRIBUTING und SELF_HOSTING erfolgreich | ④ 6.2 |
| Weiterführende Doku | ③ |
