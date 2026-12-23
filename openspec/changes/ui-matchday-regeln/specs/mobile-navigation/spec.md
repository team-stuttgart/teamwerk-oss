# Spec Delta

## ADDED Requirements

### Requirement: Touch-Shell bis 1023 px in der Variante Matchday
Unter `<html data-ui="matchday">` MUST die App auf Touch-Geräten (grober Zeiger) mit einer Viewport-Breite unter 1024 px dieselbe Shell wie auf dem Handy zeigen: App-Leiste oben, Tab-Leiste unten, Navigation hinter „Mehr“, keine dauerhafte Seitenleiste. Header-Controls SHALL in dieser Shell ab 640 px Breite 40 px hoch sein. Geräte mit feinem Zeiger ab 640 px und alle Geräte ab 1024 px behalten die Seitenleiste; ohne Variante bleibt die Navigation unverändert.

#### Scenario: Tablet hochkant
- **WHEN** ein Nutzer unter matchday auf einem Touch-Gerät mit 768 px Breite `/termine` öffnet
- **THEN** zeigt die App die Tab-Leiste unten und keine Seitenleiste

#### Scenario: Tablet quer
- **WHEN** dieselbe Seite auf einem Touch-Gerät mit 1024 px Breite geöffnet wird
- **THEN** zeigt die App die Seitenleiste wie auf dem Desktop

#### Scenario: Schmales Fenster mit Maus
- **WHEN** ein Desktop-Fenster mit Maus auf 800 px verkleinert wird
- **THEN** bleibt die Seitenleiste sichtbar

### Requirement: Kompakte Shell im Querformat
Unter matchday MUST bei einer Viewport-Höhe von höchstens 500 px die Tab-Leiste höchstens 48 px hoch sein (Symbol und Beschriftung nebeneinander) und der Hero kompakt, damit Inhalt im ersten Bild steht.

#### Scenario: Handy quer
- **WHEN** die Startseite unter matchday auf einem Touch-Gerät mit 844 × 390 px geöffnet wird
- **THEN** ist die Tab-Leiste höchstens 48 px hoch und der erste Abschnitt unter dem Hero im ersten Bild sichtbar

### Requirement: Benennung und Absender der Navigation in der Variante Matchday
Unter matchday MUST der Tab-Eintrag, der zur Terminliste führt, „Termine“ heißen; er MUST auf `/termine` und `/kalender` hervorgehoben sein. Die Seitenleiste MUST neben dem Logo den Kurznamen der Instanz zeigen, wie die App-Leiste, nicht den Produktnamen.

#### Scenario: Tab-Beschriftung
- **WHEN** ein Nutzer unter matchday auf dem Handy die Tab-Leiste sieht
- **THEN** heißt der zweite Eintrag „Termine“ und ist auf `/kalender` hervorgehoben

#### Scenario: Instanzname in der Seitenleiste
- **WHEN** eine Instanz mit Kurzname „SV Musterstadt“ unter matchday am Desktop geöffnet wird
- **THEN** zeigt die Seitenleiste „SV Musterstadt“ neben dem Logo
