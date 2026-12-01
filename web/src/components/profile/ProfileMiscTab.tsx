import { useState, useEffect, FormEvent } from 'react'
import { api } from '../../lib/api'
import Toggle from '../Toggle'
import { useAuth, MapsProvider } from '../../contexts/AuthContext'
import { BTN_PRIMARY, CARD } from '../../lib/buttonStyles'
import { SECTION_TITLE } from '../../lib/typography'

type Category = 'games' | 'trainings' | 'duties' | 'carpooling' | 'chat' | 'operativ' | 'sonstiges'

interface Pref {
  push: boolean
  email: boolean
}

type Prefs = Record<Category, Pref>

// Ergebnis-Meldungen (Change ergebnis-meldung) und Dienst-Einladungen (Change
// dienst-motivation): je Kategorie Push und Anzeige (Sheet in der App), kein
// E-Mail-Schalter.
type ResultCategory = 'ergebnisse_eigene' | 'ergebnisse_verein' | 'dienst_einladungen'
interface ResultPref {
  push: boolean
  display: boolean
}
type ResultPrefs = Record<ResultCategory, ResultPref>

const resultDefaults: ResultPrefs = {
  ergebnisse_eigene: { push: true, display: true },
  ergebnisse_verein: { push: true, display: true },
  dienst_einladungen: { push: true, display: true },
}

const resultGroup: ResultCategory[] = ['ergebnisse_eigene', 'ergebnisse_verein']

const resultLabels: Record<ResultCategory, string> = {
  ergebnisse_eigene: 'Meine Mannschaft',
  ergebnisse_verein: 'Alle Mannschaften',
  dienst_einladungen: 'Dienst-Einladungen',
}

const resultDescriptions: Record<ResultCategory, string> = {
  ergebnisse_eigene: 'Endstand und Platzierung am Saisonende der Mannschaften, in denen du oder dein Kind spielt oder die du trainierst.',
  ergebnisse_verein: 'Endstände und Meisterschaften aller anderen Mannschaften des Vereins.',
  dienst_einladungen: 'Freundliche Einladung zu einem freien Dienst bei der Mannschaft deines Kindes, höchstens alle zwei Wochen.',
}

const defaults: Prefs = {
  games: { push: true, email: false },
  trainings: { push: true, email: false },
  duties: { push: true, email: false },
  carpooling: { push: true, email: false },
  chat: { push: true, email: false },
  operativ: { push: true, email: false },
  sonstiges: { push: true, email: false },
}

const categoryLabels: Record<Category, string> = {
  games: 'Spiele',
  trainings: 'Trainings',
  duties: 'Dienste',
  carpooling: 'Fahrgemeinschaften',
  chat: 'Nachrichten',
  operativ: 'Vereinsaufgaben',
  sonstiges: 'Sonstige Events',
}

// Kurzbeschreibung unter dem Label (nur wo hilfreich).
const categoryDescriptions: Record<Category, string> = {
  games: 'Erinnerungen 24 h und 3 h vor Spielen, Turnieren und sonstigen Terminen deines Teams.',
  trainings: 'Erinnerungen 24 h und 3 h vor Trainingseinheiten deines Teams.',
  duties: 'Neue offene Dienste in der Dienstbörse sowie Benachrichtigung bei einer direkten Dienstzuweisung.',
  carpooling: 'Anfragen und Zusagen in Fahrgemeinschaften zu Spielen und Terminen.',
  chat: 'Neue Nachrichten in Mannschafts- und Direktchats.',
  operativ: 'Meldungen zu deinen Vereinsaufgaben, z. B. Anwesenheiten nachtragen, Spielberichte freigeben oder kurzfristige Umentscheidungen deiner Spieler.',
  sonstiges: 'Technische Ereignisse rund um Vereinsinhalte, z. B. wenn ein hochgeladenes Video fertig verarbeitet ist oder ein Video bald gelöscht wird.',
}

export default function ProfileMiscTab() {
  const { user, mapsProvider: ctxMapsProvider, setMapsProvider: setCtxMapsProvider } = useAuth()
  // Eigenschaft „zählt als Spieler“ aus dem Token (Claim fx), kein Funktionsname.
  const isSpieler = user?.isPlayer === true
  const [prefs, setPrefs] = useState<Prefs>(defaults)
  const [resultPrefs, setResultPrefs] = useState<ResultPrefs>(resultDefaults)
  const [changed, setChanged] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState('')
  const [absencesPublic, setAbsencesPublic] = useState(false)
  const [absenceSaving, setAbsenceSaving] = useState(false)
  const [mapsProvider, setMapsProvider] = useState<MapsProvider>(ctxMapsProvider)
  const [mapsSaving, setMapsSaving] = useState(false)
  const [mapsSaved, setMapsSaved] = useState(false)
  const [mapsError, setMapsError] = useState('')

  useEffect(() => {
    if (isSpieler) {
      api.get('/profile/me').then(r => {
        setAbsencesPublic(r.data?.own_member?.absences_public === 1 || r.data?.own_member?.absences_public === true)
      }).catch(() => {})
    }
    api.get('/profile/notification-preferences').then(r => {
      const loaded: Prefs = { ...defaults }
      for (const cat of Object.keys(defaults) as Category[]) {
        if (r.data?.[cat]) {
          loaded[cat] = { push: r.data[cat].push ?? true, email: r.data[cat].email ?? false }
        }
      }
      setPrefs(loaded)
      const loadedResults: ResultPrefs = { ...resultDefaults }
      for (const cat of Object.keys(resultDefaults) as ResultCategory[]) {
        if (r.data?.[cat]) {
          loadedResults[cat] = { push: r.data[cat].push ?? true, display: r.data[cat].display ?? true }
        }
      }
      setResultPrefs(loadedResults)
    }).catch(() => {})
    // Einmaliger Initial-Load (nur Mount).
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const toggleAbsenceVisibility = async () => {
    const newValue = !absencesPublic
    setAbsencesPublic(newValue)
    setAbsenceSaving(true)
    try {
      await api.put('/profile/absence-visibility', { public: newValue })
    } catch {
      setAbsencesPublic(!newValue)
    } finally {
      setAbsenceSaving(false)
    }
  }

  const togglePush = (cat: Category) => {
    setPrefs(p => ({ ...p, [cat]: { ...p[cat], push: !p[cat].push } }))
    setChanged(true)
  }

  const toggleResult = (cat: ResultCategory, field: keyof ResultPref) => {
    setResultPrefs(p => ({ ...p, [cat]: { ...p[cat], [field]: !p[cat][field] } }))
    setChanged(true)
  }

  const toggleEmail = (cat: Category) => {
    setPrefs(p => ({ ...p, [cat]: { ...p[cat], email: !p[cat].email } }))
    setChanged(true)
  }

  const handleMapsProviderChange = async (p: MapsProvider) => {
    setMapsProvider(p)
    setMapsSaving(true)
    setMapsError('')
    setMapsSaved(false)
    try {
      await api.put('/profile/me', { maps_provider: p })
      setCtxMapsProvider(p)
      setMapsSaved(true)
      setTimeout(() => setMapsSaved(false), 2000)
    } catch {
      setMapsError('Speichern fehlgeschlagen')
      setMapsProvider(ctxMapsProvider)
    } finally {
      setMapsSaving(false)
    }
  }

  const handleSave = async (e: FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      await api.put('/profile/notification-preferences', { ...prefs, ...resultPrefs })
      setSaved(true)
      setChanged(false)
      setTimeout(() => setSaved(false), 2000)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className={`${CARD} overflow-hidden`}>
        <div className="p-6 pb-2">
          <h2 className={`${SECTION_TITLE} mb-4`}>Benachrichtigungen</h2>
          <div className="grid grid-cols-[1fr_auto_auto] items-center gap-x-6 gap-y-0 text-xs text-brand-text-muted uppercase mb-2 px-0">
            <span />
            <span className="text-center w-11">Push</span>
            <span className="text-center w-11">E-Mail</span>
          </div>
        </div>
        <div className="divide-y divide-brand-border-subtle">
          {(Object.keys(defaults) as Category[]).map(cat => (
            <div key={cat} className="grid grid-cols-[1fr_auto_auto] items-center gap-x-6 px-6 py-3">
              <div>
                <p className="text-sm font-medium text-brand-text">{categoryLabels[cat]}</p>
                {categoryDescriptions[cat] && (
                  <p className="text-xs text-brand-text-subtle mt-0.5">{categoryDescriptions[cat]}</p>
                )}
              </div>
              <Toggle
                enabled={prefs[cat].push}
                onToggle={() => togglePush(cat)}
                label={`Push ${categoryLabels[cat]}`}
              />
              <Toggle
                enabled={prefs[cat].email}
                onToggle={() => toggleEmail(cat)}
                label={`E-Mail ${categoryLabels[cat]}`}
              />
            </div>
          ))}
        </div>
      </div>

      <div className={`${CARD} overflow-hidden`} data-card="ergebnisse">
        <div className="p-6 pb-2">
          <h2 className={`${SECTION_TITLE} mb-1`}>Ergebnisse</h2>
          <p className="text-xs text-brand-text-subtle mb-3">Push aufs Handy und Anzeige beim Öffnen der App, sobald ein Endstand feststeht.</p>
          <div className="grid grid-cols-[1fr_auto_auto] items-center gap-x-6 gap-y-0 text-xs text-brand-text-muted uppercase mb-2 px-0">
            <span />
            <span className="text-center w-11">Push</span>
            <span className="text-center w-11">Anzeige</span>
          </div>
        </div>
        <div className="divide-y divide-brand-border-subtle">
          {resultGroup.map(cat => (
            <div key={cat} className="grid grid-cols-[1fr_auto_auto] items-center gap-x-6 px-6 py-3">
              <div>
                <p className="text-sm font-medium text-brand-text">{resultLabels[cat]}</p>
                <p className="text-xs text-brand-text-subtle mt-0.5">{resultDescriptions[cat]}</p>
              </div>
              <Toggle
                enabled={resultPrefs[cat].push}
                onToggle={() => toggleResult(cat, 'push')}
                label={`Push Ergebnisse ${resultLabels[cat]}`}
              />
              <Toggle
                enabled={resultPrefs[cat].display}
                onToggle={() => toggleResult(cat, 'display')}
                label={`Anzeige Ergebnisse ${resultLabels[cat]}`}
              />
            </div>
          ))}
        </div>
      </div>

      <div className={`${CARD} overflow-hidden`} data-card="dienst-einladungen">
        <div className="p-6 pb-2">
          <h2 className={`${SECTION_TITLE} mb-1`}>Dienste</h2>
          <p className="text-xs text-brand-text-subtle mb-3">Einladungen, wenn bei deiner Mannschaft noch Helfer gesucht werden.</p>
          <div className="grid grid-cols-[1fr_auto_auto] items-center gap-x-6 gap-y-0 text-xs text-brand-text-muted uppercase mb-2 px-0">
            <span />
            <span className="text-center w-11">Push</span>
            <span className="text-center w-11">Anzeige</span>
          </div>
        </div>
        <div className="divide-y divide-brand-border-subtle">
          <div className="grid grid-cols-[1fr_auto_auto] items-center gap-x-6 px-6 py-3">
            <div>
              <p className="text-sm font-medium text-brand-text">{resultLabels.dienst_einladungen}</p>
              <p className="text-xs text-brand-text-subtle mt-0.5">{resultDescriptions.dienst_einladungen}</p>
            </div>
            <Toggle
              enabled={resultPrefs.dienst_einladungen.push}
              onToggle={() => toggleResult('dienst_einladungen', 'push')}
              label="Push Dienst-Einladungen"
            />
            <Toggle
              enabled={resultPrefs.dienst_einladungen.display}
              onToggle={() => toggleResult('dienst_einladungen', 'display')}
              label="Anzeige Dienst-Einladungen"
            />
          </div>
        </div>
      </div>

      {isSpieler && (
        <div className={`${CARD} overflow-hidden`}>
          <div className="p-6 pb-2">
            <h2 className={`${SECTION_TITLE} mb-1`}>Sichtbarkeit für Mitglieder</h2>
            <p className="text-xs text-brand-text-subtle mb-3">Wenn aktiv, sehen Trainer deine Abwesenheiten im Kalender.</p>
          </div>
          <div className="divide-y divide-brand-border-subtle">
            <div className="flex items-center justify-between px-6 py-3">
              <p className="text-sm font-medium text-brand-text">Abwesenheiten für Trainer sichtbar</p>
              <Toggle
                enabled={absencesPublic}
                onToggle={absenceSaving ? () => {} : toggleAbsenceVisibility}
                label="Abwesenheiten für Trainer sichtbar"
              />
            </div>
          </div>
        </div>
      )}

      <div className={`${CARD} overflow-hidden`}>
        <div className="p-6 pb-2">
          <h2 className={`${SECTION_TITLE} mb-1`}>Kartendienst</h2>
          <p className="text-xs text-brand-text-subtle mb-3">Welche Karten-App beim Klick auf einen Ort geöffnet werden soll.</p>
        </div>
        <div className="divide-y divide-brand-border-subtle">
          <div className="flex items-center justify-between px-6 py-3 gap-4">
            <label htmlFor="maps-provider" className="text-sm font-medium text-brand-text shrink-0">Karten-App</label>
            <div className="flex items-center gap-3">
              <select
                id="maps-provider"
                value={mapsProvider}
                disabled={mapsSaving}
                onChange={e => handleMapsProviderChange(e.target.value as MapsProvider)}
                className="border border-brand-border rounded-md px-3 py-2 text-sm text-brand-text focus:outline-hidden focus:ring-2 focus:ring-brand-accent focus:border-brand-accent disabled:opacity-50"
              >
                <option value="auto">Automatisch</option>
                <option value="google">Google Maps</option>
                <option value="apple">Apple Maps</option>
              </select>
              {mapsSaved && <span className="text-sm text-brand-text-muted">Gespeichert</span>}
              {mapsError && <span className="text-sm text-brand-danger">{mapsError}</span>}
            </div>
          </div>
        </div>
      </div>

      <div className="flex items-center gap-3">
        <button
          onClick={handleSave}
          disabled={!changed || saving}
          className={BTN_PRIMARY}
        >
          {saving ? 'Speichern…' : 'Speichern'}
        </button>
        {saved && <span className="text-sm text-brand-text-muted">Gespeichert</span>}
        {error && <span className="text-sm text-brand-danger">{error}</span>}
      </div>
    </div>
  )
}

