# video-encoding-profile Specification

## Purpose
Der Server bestimmt, in welchem Format das Desktop-Tool Videos encodiert, damit ein Rückfall auf ein überall abspielbares Format reine Konfiguration ist.

## Requirements

### Requirement: Encodier-Profil per Server-Konfiguration

Der Server SHALL das Encodier-Profil über `VIDEO_ENCODE_PROFILE` bestimmen. Zulässig sind `h265-1080p` (Default) und `h264-720p`. Ein anderer Wert MUST den Serverstart mit einer Fehlermeldung verhindern.

#### Scenario: Default
- **WHEN** `VIDEO_ENCODE_PROFILE` nicht gesetzt ist
- **THEN** gilt `h265-1080p`

#### Scenario: Unbekannter Wert
- **WHEN** `VIDEO_ENCODE_PROFILE=h265-720p` gesetzt ist
- **THEN** startet der Server nicht und nennt die zulässigen Werte

### Requirement: Route zur Abfrage des Profils

`GET /api/videos/encoding-profile` SHALL für jeden angemeldeten Nutzer Codec, Zielhöhe, CRF, Preset und Bitrate/Puffer des aktiven Profils als JSON liefern und ohne Anmeldung mit 401 antworten.

#### Scenario: Profil abfragen
- **WHEN** ein angemeldeter Nutzer die Route aufruft
- **THEN** antwortet der Server mit 200 und dem aktiven Profil (`hevc`/1080 bzw. `h264`/720) samt allen Encoder-Parametern

#### Scenario: Ohne Anmeldung
- **WHEN** die Route ohne Token aufgerufen wird
- **THEN** antwortet der Server mit 401

### Requirement: Profilwechsel wirkt nur auf neue Encodes

Ein Wechsel des Profils MUST bereits fertige Videos und bereits encodierte, noch nicht verarbeitete Uploads unverändert lassen; der Server MUST beide Codecs annehmen.

#### Scenario: Wechsel mit Upload in der Warteschlange
- **WHEN** ein HEVC-Video in der Warteschlange liegt und der Betreiber auf `h264-720p` umschaltet
- **THEN** wird das Video trotzdem als HEVC umgepackt und abgespielt

### Requirement: Hinweis an Nutzer älterer Tool-Versionen

Lädt ein Tool ohne den User-Agent `TeamWERK-Video-Encoder/<Version>` ein Video hoch (Anlegen über `POST /api/videos`), während das Profil `h265-1080p` aktiv ist, SHALL der Server dem Uploader eine Meldung „Neue Version des Video-Encoders" mit Sprungziel `/videos` senden (Event-Log, Push je Präferenz). Die Meldung MUST höchstens einmal je Nutzer innerhalb von 7 Tagen entstehen. Bei Profil `h264-720p` oder bei einem Tool mit Tool-User-Agent MUST keine Meldung entstehen. Der Upload selbst MUST unabhängig davon angenommen werden.

#### Scenario: Altes Tool bei HEVC-Profil
- **WHEN** ein Tool mit Standard-User-Agent bei Profil `h265-1080p` ein Video anlegt
- **THEN** erhält der Uploader genau eine Meldung mit Link auf `/videos`, und ein weiterer Upload im Fenster löst keine zweite aus

#### Scenario: Aktuelles Tool
- **WHEN** ein Tool mit User-Agent `TeamWERK-Video-Encoder/1.41.0` ein Video anlegt
- **THEN** entsteht keine Meldung

#### Scenario: Rückfallprofil
- **WHEN** das Profil `h264-720p` aktiv ist
- **THEN** entsteht auch für ältere Tools keine Meldung, weil alte und neue Version dasselbe Format liefern
