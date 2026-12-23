# Fixtures for internal/bwhv

All tests of this package use these files. **No test calls Handball4All live;** the same rule
applies to `internal/h4aimport/testdata/`.

## Origin

The JSON files are shortened but otherwise literal responses of the public interface
`spo.handball4all.de/service/if_g_json.php`, fetched on 20 September 2026:

| File | Call |
|---|---|
| `catalog_bw.json` | `cmd=po&og=216&p=142` (association level, shortened to 6 divisions) |
| `catalog_srm.json` | `cmd=po&o=251&og=216&p=142` (one district, shortened to 4 divisions) |
| `schedule_mb_rl_bw.json` | `cmd=ps&og=216&p=142&cl=161291&ca=1` (shortened to 3 played and 5 future games) |
| `error_permission_denied.json` | `cmd=po&og=251`: the trap with `og` and `o`, literal |

## Personal data: none

`spielbericht_905272.pdf` is **not** the real report but a synthetic copy with **identical
geometry**: the same text positions, font sizes, column coordinates, match number, division, hall,
final score and timestamps, but invented people throughout. Both files parse to the same structure
(26 squad entries, 18 timeline keys, 0 ambiguous assignments, the same shirt number collisions
`[16, 46]`).

A real report contains the names and years of birth of about 26 people, mostly minors, and must
never enter this repository. The referees' names in `schedule_mb_rl_bw.json` have been replaced for
the same reason.

## Mutated variants for error paths

Two copies of the synthetic report, with one mutation each:

| File | Mutation | Expectation |
|---|---|---|
| `spielbericht_endstand_falsch.pdf` | final score in the header `29:25` → `30:25` | hard failure, no report |
| `spielbericht_liste_abweichend.pdf` | goals of home player 42 set to `99` | report valid, one warning |

They prove both levels of the cross-check: the final score in the header is binding, a deviating
total in the team list is not.

## Creating new ones

The generator is not in the repository. To create a new PDF fixture, extract the text runs with
their coordinates from a real report, replace all names consistently (the same person everywhere,
including squad and timeline), and write the runs back at the same positions.
