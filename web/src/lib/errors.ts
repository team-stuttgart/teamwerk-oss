import { isAxiosError } from 'axios'

/**
 * Übersetzung der maschinenlesbaren Fehlercodes, die das Backend seit der
 * httpx-Migration (`internal/httpx`) als `{"error": "<code>"}` liefert.
 *
 * Zweistufig: oben die generischen Codes aus `httpx`, unten die fachlichen aus
 * `games`/`trainings`/`kader`. Codes, die hier fehlen, werden unverändert
 * durchgereicht — Komponenten mit eigener, genauerer Zuordnung
 * (DutyBulkRegenModal, GameDayHostPicker, H4AImportModal) prüfen ohnehin vorher
 * selbst und rufen `errorMessage` nur als Fallback.
 */
const CODE_MESSAGES: Record<string, string> = {
  // Generisch (httpx)
  internal: 'Interner Fehler, bitte später erneut versuchen',
  invalid_id: 'Ungültige ID',
  invalid_body: 'Ungültige Anfrage',
  not_found: 'Nicht gefunden',
  forbidden: 'Keine Berechtigung',
  conflict: 'Der Datensatz existiert bereits',
  validation: 'Eingabe ungültig',
  unauthorized: 'Nicht angemeldet',
  invalid_credentials: 'Passwort falsch',
  too_many_attempts: 'Zu viele Fehlversuche. Bitte später erneut versuchen.',
  admin_role_required: 'Dafür die Admin-Rolle annehmen',

  // Chat-Verschlüsselung
  devices_stale: 'Der Chat hat sich gerade geändert. Bitte erneut senden.',
  encryption_required: 'Dieser Chat ist verschlüsselt. Bitte die App neu laden.',
  encryption_off: 'Die Verschlüsselung ist auf diesem Server nicht eingeschaltet.',
  identity_exists: 'Für dieses Konto gibt es schon einen Schlüssel. Bitte neu laden.',
  impersonated: 'In der Ansicht einer anderen Person nicht möglich',
  no_report_recipient: 'Noch keine zuständige Person hat die Verschlüsselung eingerichtet. Bitte wende dich direkt an den Verein.',
  already_reported: 'Du hast diese Nachricht schon gemeldet.',

  // Fachlich (games / trainings / kader)
  no_active_season: 'Keine aktive Saison eingestellt',
  no_member_record: 'Dieser Account ist keinem Mitglied zugeordnet',
  attendance_window: 'Anwesenheit lässt sich erst ab dem Termintag erfassen',
  rsvp_locked_absence: 'Die Rückmeldung ist durch eine Abwesenheit gesperrt',
  reason_required: 'Bitte einen Grund angeben',
  series_unavailable: 'Für diese Terminserie abgemeldet',
  note_too_long: 'Die Notiz ist zu lang',
  meet_after_start: 'Die Treffzeit muss vor dem Anwurf liegen',
  meet_offset_out_of_range: 'Die Treffzeit darf höchstens 12 Stunden vor dem Anwurf liegen',
  meet_place_too_long: 'Der Treffpunkt ist zu lang (max. 100 Zeichen)',
  meet_place_without_time: 'Ein Treffpunkt braucht eine Treffzeit',
  kader_not_found: 'Der Kader existiert nicht (mehr)',
  unknown_member: 'Das Mitglied existiert nicht (mehr)',
  target_season_not_found: 'Die Ziel-Saison existiert nicht (mehr)',
  season_id_required: 'Bitte eine Saison wählen',
  season_ids_required: 'Bitte Quell- und Ziel-Saison wählen',
  kader_ids_required: 'Bitte mindestens einen Kader wählen',
  team_ids_required: 'Bitte mindestens eine Mannschaft wählen',
  member_id_required: 'Bitte ein Mitglied wählen',
  date_required: 'Bitte ein Datum angeben',
  time_required: 'Bitte eine Uhrzeit angeben',
  from_date_required: 'Bitte ein Startdatum angeben',
  invalid_from_date: 'Ungültiges Startdatum',
  invalid_valid_from: 'Ungültiges Datum „gültig ab"',
  invalid_valid_until: 'Ungültiges Datum „gültig bis"',
  files_quota_exceeded: 'Dein Speicher für Dokumente ist voll. Lösche alte Dateien oder frag den Vorstand.',
  rotation_admin_only: 'Die Tresor-Passphrase ändert nur ein Admin.',
  too_many_open_uploads: 'Du hast schon zwei Video-Uploads offen. Warte, bis einer fertig ist.',
  invalid_series_period: 'Der Zeitraum der Serie ist ungültig (Ende vor Beginn oder länger als zwei Jahre).',
  invalid_rsvp_default: 'Ungültige Rückmelde-Voreinstellung',
  invalid_rsvp_default_players: 'Ungültige Rückmelde-Voreinstellung für Spieler',
  invalid_rsvp_default_extended: 'Ungültige Rückmelde-Voreinstellung für den erweiterten Kader',
  invalid_template_id: 'Ungültige Vorlage',
  invalid_template_type: 'Ungültiger Vorlagentyp',
  invalid_event_type: 'Ungültige Terminart',
  invalid_duty_type_id: 'Ungültiger Diensttyp',

  // Anzeigetafel (scoreboard)
  scoreboard_closed: 'Der Spieltag ist vorbei, die Tafel ist abgeschlossen',
  operator_busy: 'Ein anderer Zeitnehmer bedient die Tafel gerade',
  scoreboard_missing: 'Die Tafel ist noch nicht eingerichtet',
  period_has_events: 'Dieser Abschnitt hat schon Ereignisse und bleibt',
  not_latest_event: 'Nur das jüngste Ereignis lässt sich zurücknehmen',
  last_period: 'Das war der letzte Abschnitt',
  invalid_period: 'Ungültiger Abschnitt',
  training_not_for_generic: 'Ein Termin vom Typ „Sonstiges“ kann kein Trainingsspiel sein',

  // Passwort-Richtlinie (auth, passwort-rotation)
  password_too_short: 'Das Passwort ist zu kurz (mindestens 12 Zeichen)',
  password_too_long: 'Das Passwort ist zu lang (höchstens 72 Byte)',
  password_reused: 'Dieses Passwort hast du kürzlich schon verwendet – bitte ein neues wählen',
  password_common: 'Dieses Passwort ist zu verbreitet und leicht zu erraten',
  password_personal: 'Das Passwort darf weder deinen Namen, deine E-Mail-Adresse noch den Vereinsnamen enthalten',
  password_expired: 'Dein Zugang ist gesperrt, bitte setze dein Passwort neu',
  comment_too_long: 'Der Kommentar ist zu lang (max. 500 Zeichen)',
  invalid_max_age_days: 'Fälligkeit: bitte 0 bis 3650 Tage',
  invalid_warn_days: 'Vorwarnzeit: bitte 0 bis 365 Tage und kürzer als die Fälligkeit',
  invalid_rotation_mode: 'Unbekannte Frist für die Passwort-Rotation',
  password_change_required: 'Bitte ändere zuerst dein Passwort',

  // Vereinsfunktionen (clubfunctions, members)
  own_function: 'Eine Funktion, die du selbst innehast, kann nur ein anderes Vorstandsmitglied oder der Admin ändern',
  own_functions: 'Deine eigenen Vereinsfunktionen kann nur ein anderes Vorstandsmitglied oder der Admin ändern',
  sensitive_block: 'Finanzen, Nutzer und „Mitglieder bearbeiten“ vergibt nur der Admin',
  properties_admin_only: 'Geltungsbereich und Eigenschaften ändert nur der Admin',
  system_function: 'Bei Systemfunktionen sind Geltungsbereich und „zählt als Spieler“ fest, archivieren geht nicht',
  key_reserved: 'Dieser Name ist reserviert, bitte einen anderen wählen',
  invalid_level: 'Diese Stufe gibt es für den Bereich nicht',
  unknown_block: 'Unbekannter Rechte-Bereich',
  invalid_function: 'Diese Funktion lässt sich hier nicht zuordnen',
  function_exceeds_rights: 'Diese Funktion hat mehr Rechte, als du in der Mannschaft selbst hast',
  account_closed: 'Dieses Konto ist bereits geschlossen',
  account_not_closed: 'Dieses Konto ist noch nicht geschlossen',
  anonymization_not_higher: 'Die Daten sind schon so weit oder weiter reduziert',
  cannot_close_self: 'Das eigene Konto lässt sich nicht schließen',
  function_not_extern: 'Diese Funktion ist für externe Mitglieder nicht vorgesehen',

  // Spielerentwicklung (development)
  round_closed: 'Die Bewertungsrunde ist abgeschlossen – zum Bewerten bitte wieder öffnen',
  competency_in_use: 'Die Kompetenz wird in einer Bewertungsrunde verwendet – bitte archivieren statt löschen',
  competency_duplicate: 'Eine Kompetenz mit dieser Bezeichnung gibt es schon',
  no_competencies: 'Es gibt keine aktive Kompetenz – bitte zuerst das Kompetenzprofil pflegen',
  practice_group: 'Für Übungsgruppen gibt es keine Bewertungsrunden',
}

/**
 * Liefert eine menschenlesbare Fehlermeldung aus einem unbekannten Catch-Wert
 * (axios-Fehler oder generisch). Ersetzt das frühere `catch (e: any)` +
 * `e.response?.data`-Muster typsicher.
 *
 * Bevorzugt wird `data.error` — das Backend antwortet dort mit einem
 * maschinenlesbaren Code, der über CODE_MESSAGES übersetzt wird. Unbekannte
 * Codes und Plain-Text-Bodies (noch nicht migrierte Domänen) bleiben
 * unverändert.
 */
export function errorMessage(e: unknown, fallback = 'Ein Fehler ist aufgetreten'): string {
  if (isAxiosError(e)) {
    const data = e.response?.data
    if (data && typeof data === 'object') {
      const obj = data as { error?: string; message?: string }
      if (obj.error) return CODE_MESSAGES[obj.error] ?? obj.error
      if (obj.message) return obj.message
    }
    if (typeof data === 'string' && data) return data
    return e.message || fallback
  }
  if (e instanceof Error) return e.message || fallback
  return fallback
}

/** Übersetzt einen Backend-Fehlercode, sofern bekannt; sonst undefined. */
export function errorCodeMessage(code: string | undefined): string | undefined {
  return code ? CODE_MESSAGES[code] : undefined
}

/**
 * Meldung zu einem Verstoß gegen die Passwort-Richtlinie (`password_*`-Codes),
 * sonst undefined — für Formulare, die andere Fehler selbst formulieren.
 */
export function passwordPolicyMessage(e: unknown): string | undefined {
  if (!isAxiosError(e)) return undefined
  const code = (e.response?.data as { error?: string } | undefined)?.error
  return code?.startsWith('password_') ? CODE_MESSAGES[code] : undefined
}

/** HTTP-Status eines axios-Fehlers, sonst undefined. */
export function errorStatus(e: unknown): number | undefined {
  return isAxiosError(e) ? e.response?.status : undefined
}

/** Response-`data` eines axios-Fehlers als locker typisiertes Objekt, sonst undefined. */
export function errorData<T = Record<string, unknown>>(e: unknown): T | undefined {
  return isAxiosError(e) ? (e.response?.data as T | undefined) : undefined
}
