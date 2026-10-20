## MODIFIED Requirements

### Requirement: Oberflächen-Variante pro Instanz
Beta und Prod SHALL dieselbe Binary ausführen. Die Oberflächen-Variante MUSS pro Instanz über die Env wählbar sein: `UI_VARIANT=eckfahne` bzw. `UI_VARIANT=matchday` lässt den Server `index.html` (auch als SPA-Fallback) und `benutzerhandbuch.html` mit `<html data-ui="eckfahne">` bzw. `<html data-ui="matchday">` ausliefern. Ein leerer oder unbekannter Wert MUSS das klassische Design liefern (unbekannt mit Warnung im Log). Die Beta-Env trägt die Variante, die erprobt wird; die Prod-Env trägt keinen Eintrag, bis eine Variante freigegeben ist.

#### Scenario: Beta zeigt die Eckfahne
- **WHEN** die Beta mit `UI_VARIANT=eckfahne` eine beliebige App-Route ausliefert
- **THEN** trägt das `<html>`-Element `data-ui="eckfahne"`

#### Scenario: Beta zeigt Matchday
- **WHEN** die Beta mit `UI_VARIANT=matchday` eine beliebige App-Route ausliefert
- **THEN** trägt das `<html>`-Element `data-ui="matchday"`

#### Scenario: Prod bleibt klassisch
- **WHEN** Prod ohne `UI_VARIANT` oder mit einem Tippfehler darin startet
- **THEN** wird `index.html` unverändert ausgeliefert
