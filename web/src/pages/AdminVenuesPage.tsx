import { useEffect, useRef, useState } from 'react'
import { ChevronDown, ExternalLink, Home, MapPin, Pencil, Plus, Trash2 } from 'lucide-react'
import { api } from '../lib/api'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, CARD, HEADER_PRIMARY, HEADER_SPLIT_CARET, HEADER_SPLIT_MAIN, INPUT, LABEL, MODAL, PAGE_HEADER } from '../lib/buttonStyles'
import ActionMenu from '../components/ActionMenu'
import MapsLink from '../components/MapsLink'
import { formatCoordinates, mapsQuery, parseCoordinates } from '../lib/mapsUrl'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { MENU_ITEM, MENU_ITEM_DANGER, MODAL_TITLE, PAGE_TITLE } from '../lib/typography'

interface Venue {
  id: number
  name: string
  street: string
  city: string
  postal_code: string
  country: string
  note: string
  is_home_venue: boolean
  latitude: number | null
  longitude: number | null
}

interface VenueForm {
  name: string
  street: string
  city: string
  postal_code: string
  country: string
  note: string
  is_home_venue: boolean
  // „Breite, Länge“ als Text; leer = Punkt aus der Hallenliste, sonst keine.
  coordinates: string
}

interface ImportResult {
  imported: number
  updated: number
  skipped: number
  errors: { line: number; reason: string }[]
  // Hallennummern-Backfill: die BWHV-Nummer ist der Fremdschlüssel, über den der
  // H4A-Spielimport den Spielort auflöst. Mehrdeutige oder nicht zuordenbare
  // Zeilen bleiben bewusst NULL statt geraten zu werden.
  hall_numbers_assigned: number
  hall_numbers_ambiguous: number
  hall_numbers_unmatched: number
  coordinates_from_hall_list: number
}

// Ergebnis des Koordinaten-Imports (Ausgabe von `geo -hallen`, je Hallennummer).
interface CoordinatesImportResult {
  stored: number
  skipped: number
  applied: number
  protected: number
  review: number
  errors: { line: number; reason: string }[]
}

type ImportKind = 'venues' | 'coordinates'

const emptyForm: VenueForm = {
  name: '', street: '', city: '', postal_code: '', country: 'DE', note: '', is_home_venue: false, coordinates: '',
}

export default function AdminVenuesPage() {
  const [venues, setVenues] = useState<Venue[]>([])
  const [loading, setLoading] = useState(true)
  const [showModal, setShowModal] = useState(false)
  const [editVenue, setEditVenue] = useState<Venue | null>(null)
  const [form, setForm] = useState<VenueForm>(emptyForm)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [deleteConfirm, setDeleteConfirm] = useState<number | null>(null)

  const [showActionsMenu, setShowActionsMenu] = useState(false)
  const [showImport, setShowImport] = useState(false)
  const [importKind, setImportKind] = useState<ImportKind>('venues')
  const [coordResult, setCoordResult] = useState<CoordinatesImportResult | null>(null)
  const [importFile, setImportFile] = useState<File | null>(null)
  const [importing, setImporting] = useState(false)
  const [importResult, setImportResult] = useState<ImportResult | null>(null)
  const [showDeleteAll, setShowDeleteAll] = useState(false)
  const [onlyMissing, setOnlyMissing] = useState(false)

  const actionsMenuRef = useRef<HTMLDivElement>(null)

  function load() {
    api.get<Venue[]>('/venues').then(r => {
      setVenues(r.data)
      setLoading(false)
    }).catch(() => setLoading(false))
  }

  useEffect(() => { load() }, [])
  useLiveUpdates((event: string) => { if (event === 'venues') load() })

  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (actionsMenuRef.current && !actionsMenuRef.current.contains(e.target as Node)) {
        setShowActionsMenu(false)
      }
    }
    if (showActionsMenu) document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [showActionsMenu])

  function openCreate() {
    setEditVenue(null)
    setForm(emptyForm)
    setError('')
    setShowModal(true)
  }

  function openEdit(v: Venue) {
    setEditVenue(v)
    setForm({ name: v.name, street: v.street, city: v.city, postal_code: v.postal_code, country: v.country, note: v.note, is_home_venue: v.is_home_venue, coordinates: formatCoordinates(v) })
    setError('')
    setShowModal(true)
  }

  async function handleSave() {
    if (!form.name || !form.street || !form.city || !form.postal_code) {
      setError('Name, Straße, Stadt und PLZ sind Pflichtfelder.')
      return
    }
    const coords = parseCoordinates(form.coordinates)
    if (coords === undefined) {
      setError('Koordinaten bitte als „Breite, Länge“ angeben, z.B. 50.07161, 9.72753.')
      return
    }
    const { coordinates: _coordinates, ...fields } = form
    const body = { ...fields, latitude: coords?.latitude ?? null, longitude: coords?.longitude ?? null }
    setSaving(true)
    setError('')
    try {
      if (editVenue) {
        await api.put(`/venues/${editVenue.id}`, body)
      } else {
        await api.post('/venues', body)
      }
      setShowModal(false)
      load()
    } catch {
      setError('Fehler beim Speichern.')
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete(id: number) {
    try {
      await api.delete(`/venues/${id}`)
      setDeleteConfirm(null)
      load()
    } catch {
      setError('Fehler beim Löschen.')
    }
  }

  async function handleImport() {
    if (!importFile) return
    setImporting(true)
    try {
      const fd = new FormData()
      fd.append('file', importFile)
      if (importKind === 'coordinates') {
        const res = await api.post<CoordinatesImportResult>('/venues/coordinates/import', fd)
        setCoordResult(res.data)
      } else {
        const res = await api.post<ImportResult>('/venues/import', fd)
        setImportResult(res.data)
      }
      load()
    } catch {
      alert('Import fehlgeschlagen. Bitte CSV-Format prüfen.')
    } finally {
      setImporting(false)
    }
  }

  function resetImport() {
    setShowImport(false)
    setImportFile(null)
    setImportResult(null)
    setCoordResult(null)
  }

  function openImport(kind: ImportKind) {
    setShowActionsMenu(false)
    setImportKind(kind)
    setShowImport(true)
  }

  async function handleDeleteAll() {
    try {
      await api.delete('/venues')
      setShowDeleteAll(false)
      load()
    } catch {
      alert('Fehler beim Löschen.')
    }
  }

  // Ohne Koordinaten sucht der Apple-Link per Text und kann im Nachbarort
  // landen; die Liste macht diese Orte zum Nachtragen sichtbar.
  const missingCount = venues.filter(v => v.latitude === null).length
  const shown = onlyMissing && missingCount > 0 ? venues.filter(v => v.latitude === null) : venues
  const googleSearchUrl = `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(mapsQuery(form))}`

  return (
    <div className="space-y-6">
      {/* Kopfzeile samt Koordinaten-Filter bleibt stehen, nur die Liste scrollt. */}
      <div className={PAGE_HEADER}>
      <div className={`flex flex-wrap items-center justify-between gap-3 ${missingCount > 0 ? 'mb-3' : ''}`}>
        <h1 className={PAGE_TITLE}>Veranstaltungsorte</h1>
        <div ref={actionsMenuRef} className="relative">
          <div className="flex">
            <button
              onClick={openCreate}
              className={`${HEADER_SPLIT_MAIN} ${HEADER_PRIMARY}`}
            >
              <Plus className="w-4 h-4" />
              Neuer Ort
            </button>
            <button
              onClick={() => setShowActionsMenu(v => !v)}
              aria-label="Weitere Aktionen"
              className={`${HEADER_SPLIT_CARET} ${HEADER_PRIMARY}`}
            >
              <ChevronDown className="w-4 h-4" />
            </button>
          </div>
          {showActionsMenu && (
            <div role="menu" className="absolute right-0 mt-1 w-44 bg-white border border-brand-border rounded-md shadow-lg z-20 overflow-hidden">
              <button
                onClick={() => openImport('venues')}
                role="menuitem"
                className={MENU_ITEM}
              >
                Import CSV
              </button>
              <button
                onClick={() => openImport('coordinates')}
                role="menuitem"
                className={MENU_ITEM}
              >
                Koordinaten importieren
              </button>
              <button
                onClick={() => { setShowActionsMenu(false); setShowDeleteAll(true) }}
                role="menuitem"
                className={MENU_ITEM_DANGER}
              >
                Alle löschen
              </button>
            </div>
          )}
        </div>
      </div>

      {missingCount > 0 && (
        <label className="flex items-center gap-2 text-sm text-brand-text cursor-pointer">
          <input
            type="checkbox"
            checked={onlyMissing}
            onChange={e => setOnlyMissing(e.target.checked)}
            className="w-4 h-4 accent-brand-yellow"
          />
          Nur Orte ohne Koordinaten ({missingCount})
        </label>
      )}
      </div>

      {loading ? (
        <p className="text-brand-text-muted text-sm">Lade...</p>
      ) : venues.length === 0 ? (
        <div className={`${CARD} p-8 text-center`}>
          <MapPin className="w-10 h-10 text-brand-text-muted mx-auto mb-3" />
          <p className="text-brand-text-muted text-sm">Noch keine Veranstaltungsorte angelegt.</p>
        </div>
      ) : (
        <>
          {/* Desktop table */}
          <div className={`hidden sm:block ${CARD} overflow-hidden ui-admtable`}>
            <table className="w-full">
              <thead>
                <tr>
                  <th className="bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left">Name</th>
                  <th className="bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left">Adresse</th>
                  <th className="bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left">Hinweis</th>
                  <th className="bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left"></th>
                </tr>
              </thead>
              <tbody className="divide-y divide-brand-border-subtle">
                {shown.map(v => (
                  <tr key={v.id} className="hover:bg-brand-table-select transition-colors">
                    <td className="px-4 py-3 text-sm text-brand-text">
                      <div className="flex items-center gap-2">
                        {v.is_home_venue && <Home className="w-4 h-4 text-brand-accent shrink-0" aria-label="Heimhalle" />}
                        <span className="font-medium">{v.name}</span>
                      </div>
                    </td>
                    <td className="px-4 py-3 text-sm text-brand-text">
                      <MapsLink venue={v} />
                      <span className="block text-xs text-brand-text-muted">{v.street}, {v.postal_code} {v.city}</span>
                      {v.latitude === null && <span className="block text-xs text-brand-text-subtle">ohne Koordinaten</span>}
                    </td>
                    <td className="px-4 py-3 text-sm text-brand-text-muted">{v.note}</td>
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-1 justify-end">
                        <button onClick={() => openEdit(v)} aria-label="Bearbeiten" className="p-1.5 text-brand-text-muted hover:text-brand-text transition-colors">
                          <Pencil className="w-4 h-4" />
                        </button>
                        <button onClick={() => setDeleteConfirm(v.id)} aria-label="Löschen" className="p-1.5 text-brand-text-muted hover:text-brand-danger transition-colors">
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Mobile cards */}
          <div className="sm:hidden space-y-3">
            {shown.map(v => (
              <div key={v.id} className={`${CARD} p-4 ui-admtable`}>
                <div className="flex items-start justify-between">
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2 mb-1">
                      {v.is_home_venue && <Home className="w-4 h-4 text-brand-accent shrink-0" />}
                      <span className="font-semibold text-brand-text">{v.name}</span>
                    </div>
                    <MapsLink venue={v} className="mb-1" />
                    <p className="text-xs text-brand-text-muted">{v.street}, {v.postal_code} {v.city}</p>
                    {v.latitude === null && <p className="text-xs text-brand-text-subtle">ohne Koordinaten</p>}
                    {v.note && <p className="text-xs text-brand-text-muted mt-1">{v.note}</p>}
                  </div>
                  <ActionMenu actions={[
                    { label: 'Bearbeiten', onClick: () => openEdit(v) },
                    { label: 'Löschen', onClick: () => setDeleteConfirm(v.id), variant: 'danger' },
                  ]} />
                </div>
              </div>
            ))}
          </div>
        </>
      )}

      {/* Create/Edit Modal */}
      {showModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
          <div className={`${MODAL} p-6 w-full max-w-md max-h-[90vh] overflow-y-auto`}>
            <h2 className={`${MODAL_TITLE} mb-4`}>
              {editVenue ? 'Ort bearbeiten' : 'Neuer Veranstaltungsort'}
            </h2>
            {error && (
              <p className="mb-3 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p>
            )}
            <div className="space-y-3">
              <div>
                <label className={LABEL}>Name *</label>
                <input
                  type="text"
                  value={form.name}
                  onChange={e => setForm(f => ({ ...f, name: e.target.value }))}
                  className={INPUT}
                />
              </div>
              <div>
                <label className={LABEL}>Straße *</label>
                <input
                  type="text"
                  value={form.street}
                  onChange={e => setForm(f => ({ ...f, street: e.target.value }))}
                  className={INPUT}
                />
              </div>
              <div className="grid grid-cols-3 gap-2">
                <div>
                  <label className={LABEL}>PLZ *</label>
                  <input
                    type="text"
                    value={form.postal_code}
                    onChange={e => setForm(f => ({ ...f, postal_code: e.target.value }))}
                    className={INPUT}
                  />
                </div>
                <div className="col-span-2">
                  <label className={LABEL}>Stadt *</label>
                  <input
                    type="text"
                    value={form.city}
                    onChange={e => setForm(f => ({ ...f, city: e.target.value }))}
                    className={INPUT}
                  />
                </div>
              </div>
              <div>
                <label className={LABEL}>Land</label>
                <input
                  type="text"
                  value={form.country}
                  onChange={e => setForm(f => ({ ...f, country: e.target.value }))}
                  className={INPUT}
                />
              </div>
              <div>
                <label className={LABEL}>Koordinaten</label>
                <input
                  type="text"
                  inputMode="decimal"
                  value={form.coordinates}
                  onChange={e => setForm(f => ({ ...f, coordinates: e.target.value }))}
                  placeholder="z.B. 50.07161, 9.72753"
                  className={INPUT}
                />
                <p className="mt-1 text-xs text-brand-text-muted">
                  Breite, Länge – in Google Maps per Rechtsklick auf die Halle kopieren. Damit führt der Apple-Karten-Link genau dorthin.
                  Leer: Punkt aus der Hallenliste, falls vorhanden.
                </p>
                {(form.street || form.name) && (
                  <a
                    href={googleSearchUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="mt-1 inline-flex items-center gap-1 text-xs text-brand-info underline underline-offset-2 hover:text-brand-text"
                  >
                    <ExternalLink className="w-3 h-3" />
                    In Google Maps suchen
                  </a>
                )}
              </div>
              <div>
                <label className={LABEL}>Hinweis</label>
                <input
                  type="text"
                  value={form.note}
                  onChange={e => setForm(f => ({ ...f, note: e.target.value }))}
                  placeholder="z.B. Parkhaus P3 empfohlen"
                  className={INPUT}
                />
              </div>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={form.is_home_venue}
                  onChange={e => setForm(f => ({ ...f, is_home_venue: e.target.checked }))}
                  className="w-4 h-4 accent-brand-accent"
                />
                <span className="text-sm text-brand-text flex items-center gap-1">
                  <Home className="w-4 h-4" /> Als Heimhalle markieren
                </span>
              </label>
            </div>
            <div className="flex justify-end gap-2 mt-5">
              <button
                type="button"
                onClick={() => setShowModal(false)}
                className={BTN_SECONDARY}
              >
                Abbrechen
              </button>
              <button
                type="button"
                onClick={handleSave}
                disabled={saving}
                className={BTN_PRIMARY}
              >
                {saving ? 'Speichern...' : 'Speichern'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Import Modal */}
      {showImport && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
          <div className={`${MODAL} p-6 w-full max-w-md`}>
            <h2 className={`${MODAL_TITLE} mb-4`}>
              {importKind === 'coordinates' ? 'Koordinaten importieren' : 'CSV importieren'}
            </h2>

            {!importResult && !coordResult ? (
              <>
                <p className="text-sm text-brand-text-muted mb-4">
                  {importKind === 'coordinates'
                    ? 'Hallen-Koordinaten (geo -hallen) hochladen. Sie gelten je Hallennummer und Adresse und ersetzen ermittelte Koordinaten; von Hand gepflegte bleiben.'
                    : 'BWHV-Hallenliste hochladen. Bestehende Orte (gleicher Name) werden aktualisiert, neue werden angelegt.'}
                </p>
                <label className="block w-full border-2 border-dashed border-brand-border rounded-lg p-6 text-center cursor-pointer hover:border-brand-accent transition-colors">
                  <input
                    type="file"
                    accept=".csv"
                    className="sr-only"
                    onChange={e => setImportFile(e.target.files?.[0] ?? null)}
                  />
                  {importFile ? (
                    <span className="text-sm text-brand-text font-medium">{importFile.name}</span>
                  ) : (
                    <span className="text-sm text-brand-text-muted">CSV-Datei auswählen</span>
                  )}
                </label>
                <div className="flex justify-end gap-2 mt-5">
                  <button
                    type="button"
                    onClick={resetImport}
                    className={BTN_SECONDARY}
                  >
                    Abbrechen
                  </button>
                  <button
                    type="button"
                    onClick={handleImport}
                    disabled={!importFile || importing}
                    className={BTN_PRIMARY}
                  >
                    {importing ? 'Importiere...' : 'Importieren'}
                  </button>
                </div>
              </>
            ) : coordResult ? (
              <>
                <div className="space-y-2 mb-5">
                  <p className="text-sm text-brand-text">
                    <span className="font-semibold text-brand-text">{coordResult.stored}</span> Hallen gespeichert
                    {' · '}
                    <span className="font-semibold text-brand-text">{coordResult.skipped}</span> übersprungen
                  </p>
                  <p className="text-sm text-brand-text-muted">
                    Orte:{' '}
                    <span className="font-semibold text-brand-text">{coordResult.applied}</span> mit neuen Koordinaten
                    {' · '}
                    <span className="font-semibold text-brand-text">{coordResult.protected}</span> von Hand gepflegt, beibehalten
                  </p>
                  {coordResult.review > 0 && (
                    <p className="text-xs text-brand-text-muted">
                      {coordResult.review} Hallen sind in der Datei zum Prüfen markiert (nur Straße oder abweichende Quellen).
                    </p>
                  )}
                  {coordResult.errors.length > 0 && (
                    <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg">
                      <p className="text-xs font-medium text-brand-danger mb-1">{coordResult.errors.length} Fehler:</p>
                      <ul className="text-xs text-brand-danger space-y-0.5 max-h-32 overflow-y-auto">
                        {coordResult.errors.map((e, i) => (
                          <li key={i}>Zeile {e.line}: {e.reason}</li>
                        ))}
                      </ul>
                    </div>
                  )}
                </div>
                <div className="flex justify-end">
                  <button type="button" onClick={resetImport} className={BTN_PRIMARY}>
                    Schließen
                  </button>
                </div>
              </>
            ) : importResult && (
              <>
                <div className="space-y-2 mb-5">
                  <p className="text-sm text-brand-text">
                    <span className="font-semibold text-brand-text">{importResult.imported}</span> neu importiert
                    {' · '}
                    <span className="font-semibold text-brand-text">{importResult.updated}</span> aktualisiert
                    {' · '}
                    <span className="font-semibold text-brand-text">{importResult.skipped}</span> übersprungen
                  </p>
                  <p className="text-sm text-brand-text-muted">
                    Hallennummern:{' '}
                    <span className="font-semibold text-brand-text">{importResult.hall_numbers_assigned}</span> zugeordnet
                    {' · '}
                    <span className="font-semibold text-brand-text">{importResult.hall_numbers_ambiguous}</span> mehrdeutig
                    {' · '}
                    <span className="font-semibold text-brand-text">{importResult.hall_numbers_unmatched}</span> ohne Treffer
                  </p>
                  {importResult.coordinates_from_hall_list > 0 && (
                    <p className="text-sm text-brand-text-muted">
                      <span className="font-semibold text-brand-text">{importResult.coordinates_from_hall_list}</span> Orte mit Koordinaten aus der Hallenliste
                    </p>
                  )}
                  {(importResult.hall_numbers_ambiguous > 0 || importResult.hall_numbers_unmatched > 0) && (
                    <p className="text-xs text-brand-text-muted">
                      Ohne Hallennummer kann der H4A-Spielimport den Spielort nicht automatisch
                      zuordnen — betroffene Spiele lassen sich im Import-Dialog manuell zuweisen.
                    </p>
                  )}
                  {importResult.errors.length > 0 && (
                    <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg">
                      <p className="text-xs font-medium text-brand-danger mb-1">{importResult.errors.length} Fehler:</p>
                      <ul className="text-xs text-brand-danger space-y-0.5 max-h-32 overflow-y-auto">
                        {importResult.errors.map((e, i) => (
                          <li key={i}>Zeile {e.line}: {e.reason}</li>
                        ))}
                      </ul>
                    </div>
                  )}
                </div>
                <div className="flex justify-end">
                  <button
                    type="button"
                    onClick={resetImport}
                    className={BTN_PRIMARY}
                  >
                    Schließen
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
      )}

      {/* Delete all confirmation */}
      {showDeleteAll && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
          <div className={`${MODAL} p-6 w-full max-w-sm`}>
            <h2 className={`${MODAL_TITLE} mb-2`}>Alle Orte löschen?</h2>
            <p className="text-sm text-brand-text-muted mb-5">Alle Veranstaltungsorte außer der Heimhalle werden unwiderruflich gelöscht.</p>
            <div className="flex justify-end gap-2">
              <button onClick={() => setShowDeleteAll(false)} className={BTN_SECONDARY}>Abbrechen</button>
              <button onClick={handleDeleteAll} className={BTN_DANGER}>
                Alle löschen
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Delete confirmation */}
      {deleteConfirm !== null && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
          <div className={`${MODAL} p-6 w-full max-w-sm`}>
            <h2 className={`${MODAL_TITLE} mb-2`}>Ort löschen?</h2>
            <p className="text-sm text-brand-text-muted mb-5">Events die diesem Ort zugeordnet sind, verlieren ihre Ortsangabe.</p>
            <div className="flex justify-end gap-2">
              <button onClick={() => setDeleteConfirm(null)} className={BTN_SECONDARY}>Abbrechen</button>
              <button onClick={() => handleDelete(deleteConfirm)} className={BTN_DANGER}>
                Löschen
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
