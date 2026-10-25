## ADDED Requirements

### Requirement: Ticker-Token einer Begegnung wird gemerkt

Das System SHALL das Ticker-Token einer BWHV-Begegnung (`gToken`) bei der ersten
Lieferung an der Begegnung speichern und SHALL es nie mit einem leeren oder fehlenden
Wert überschreiben. Handball4All nimmt das Token in der Halbzeitpause zurück; das
gespeicherte Token SHALL bis zum Spielende weiter verwendet werden.

#### Scenario: Token überlebt die Halbzeitpause
- **WHEN** ein Abruf in der Halbzeitpause für eine Begegnung kein Token liefert, das System es aber vorher gespeichert hat
- **THEN** bleibt das gespeicherte Token erhalten und der Ticker dieser Begegnung ist weiter abfragbar

#### Scenario: Begegnung ohne Token
- **WHEN** Handball4All für eine Begegnung nie ein Token geliefert hat
- **THEN** bleibt das Token leer und es entsteht weder ein Link noch eine Ticker-Abfrage

### Requirement: Spielende über den Ticker löst die Ergebnis-Meldung aus

Das System SHALL laufende eigene Begegnungen mit bekanntem Token über den Ticker
abfragen und die Ergebnis-Meldung anlegen, sobald der Ticker das Ende des Spiels nach der
2. Halbzeit anzeigt. Eine Halbzeit-Meldung SHALL kein Spielende sein.

Das System SHALL die Meldung nur anlegen, wenn der gespeicherte Spielstand der Begegnung
dem Endstand des Tickers entspricht; andernfalls versucht es den nächsten Abruf erneut.
Der Spielbericht (`sGID`) SHALL als Rückfall weiter eine Meldung auslösen. Je Begegnung
SHALL es höchstens eine Ergebnis-Meldung geben, unabhängig davon, welcher Auslöser
zuerst greift.

#### Scenario: Abpfiff der 2. Halbzeit
- **WHEN** der Ticker einer eigenen Begegnung nach der 2. Halbzeit das Spielende zeigt und der gespeicherte Stand dem Ticker-Endstand entspricht
- **THEN** entsteht genau eine Ergebnis-Meldung, auch wenn noch kein Spielbericht vorliegt

#### Scenario: Halbzeit ist kein Spielende
- **WHEN** der Ticker die Halbzeit meldet
- **THEN** entsteht keine Ergebnis-Meldung

#### Scenario: Stand noch nicht übernommen
- **WHEN** der Ticker das Spielende zeigt, der gespeicherte Stand der Begegnung aber vom Ticker-Endstand abweicht
- **THEN** entsteht noch keine Meldung und der nächste Abruf prüft erneut; spätestens der Spielbericht löst aus

#### Scenario: Spielbericht nach Ticker-Ende
- **WHEN** nach einer Meldung über das Ticker-Ende später der Spielbericht freigegeben wird
- **THEN** entsteht keine zweite Ergebnis-Meldung

#### Scenario: Ticker nicht erreichbar
- **WHEN** der Ticker bei einer Begegnung nicht antwortet
- **THEN** meldet der Abruf das nicht als Spielende und die Meldung kommt später über den Spielbericht

### Requirement: Link zum Live-Ticker am Termin

Das System SHALL an einem Spieltermin einen Link „Live-Ticker" zur Ticker-Seite der
Vereins-Homepage anbieten, sobald das Spiel gestartet ist (Anwurf erreicht) und ein
Ticker-Token bekannt ist. Das System SHALL KEINE eigene Ticker-Anzeige führen. Ohne
konfigurierte Vereins-Homepage SHALL kein Link erscheinen.

#### Scenario: Spiel läuft
- **WHEN** ein Nutzer den Termin eines Spiels öffnet, dessen Anwurf erreicht ist und dessen Token bekannt ist
- **THEN** zeigt die Detailseite den Link „Live-Ticker" auf die Ticker-Seite der Homepage mit diesem Token

#### Scenario: Vor dem Anpfiff
- **WHEN** ein Nutzer den Termin vor dem Anwurf öffnet
- **THEN** zeigt die Detailseite keinen Link

#### Scenario: Keine Homepage konfiguriert
- **WHEN** die Instanz keine Vereins-Homepage kennt
- **THEN** zeigt die Detailseite keinen Link

### Requirement: Ticker-Fenster für laufende eigene Begegnungen

Das System SHALL für eine Begegnung, die eine eigene Begegnung ist (Vereinsbezug, kein
Spiel zweier eigener Mannschaften), heute angepfiffen wurde und noch keine
Ergebnis-Meldung hat, den Spielplan ihrer Staffel im Minutentakt abrufen (damit das nur
während des Spiels gelieferte Token gemerkt wird) und, sobald ein Ticker-Token bekannt ist,
ihren Ticker abfragen. Das System SHALL beides spätestens fünf Stunden nach dem Anwurf
beenden. Das Fenster SHALL ausschließlich aus den
gespeicherten Begegnungen abgeleitet werden und KEIN eigenes Zustandsfeld führen. Das
Berichts-Fenster (`bwhv-spielberichte`) bleibt unverändert.

#### Scenario: Ticker-Fenster nur für laufende eigene Begegnung
- **WHEN** eine eigene Begegnung angepfiffen wurde, ein Token bekannt ist und noch keine Meldung existiert
- **THEN** wird ihr Spielplan und ihr Ticker bei jedem Minuten-Tick abgefragt

#### Scenario: Fremde Begegnung öffnet kein Ticker-Fenster
- **WHEN** eine Begegnung zweier fremder Vereine ein Token trägt
- **THEN** wird ihr Ticker nicht abgefragt

#### Scenario: Fünf Stunden nach Anwurf
- **WHEN** der Anwurf einer Begegnung mehr als fünf Stunden zurückliegt und das Ende nie erkannt wurde
- **THEN** gilt für sie nur noch das Berichts-Fenster

