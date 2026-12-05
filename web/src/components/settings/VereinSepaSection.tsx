import { useEffect, useState, FormEvent } from 'react'
import { Check } from 'lucide-react'
import { api } from '../../lib/api'
import { useVault } from '../../contexts/VaultContext'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { encryptClubSepa, decryptClubSepa } from '../../lib/bankCrypto'
import { isValidIBAN } from '../../lib/sepa'
import { BTN_PRIMARY, CARD, INPUT, LABEL } from '../../lib/buttonStyles'
import { SUBSECTION_TITLE } from '../../lib/typography'

// Vereins-Stammdaten (Name, Anschrift) und SEPA-Gläubigerdaten. Bereich Finanzen:
// GET/PUT /api/club liegen am Block finanzen: write. (Change menue-einstellungen-system)

const GLAEUBIGER_RE = /^DE\d{2}[A-Z0-9]{3}\d{11}$/

export default function VereinSepaSection() {
  const { isUnlocked, privateKey } = useVault()
  const [name, setName] = useState('')
  const [address, setAddress] = useState('')
  const [glaeubigerId, setGlaeubigerId] = useState('')
  const [iban, setIban] = useState('')
  const [bic, setBic] = useState('')
  const [kontoinhaber, setKontoinhaber] = useState('')
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [loaded, setLoaded] = useState(false)
  // Vereins-SEPA liegt als Zero-Knowledge-Envelope vor; nur bei entsperrtem Tresor
  // entschlüsselt und editierbar.
  const [sepaEnv, setSepaEnv] = useState<{ sepa_ciphertext: string; sepa_dek_enc: string } | null>(null)

  useEffect(() => {
    if (loaded) return
    api.get('/club').then(r => {
      setName(r.data.name ?? '')
      setAddress(r.data.address ?? '')
      setSepaEnv(
        r.data.sepa_ciphertext
          ? { sepa_ciphertext: r.data.sepa_ciphertext, sepa_dek_enc: r.data.sepa_dek_enc ?? '' }
          : null,
      )
      setLoaded(true)
    })
  }, [loaded])

  // Bei entsperrtem Tresor die SEPA-Stammdaten clientseitig entschlüsseln.
  useEffect(() => {
    if (!privateKey || !sepaEnv) return
    let cancelled = false
    decryptClubSepa(sepaEnv, privateKey)
      .then(d => {
        if (cancelled) return
        setGlaeubigerId(d.glaeubiger_id ?? '')
        setIban(d.iban ?? '')
        setBic(d.bic ?? '')
        setKontoinhaber(d.kontoinhaber ?? '')
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [privateKey, sepaEnv])

  useLiveUpdates(event => { if (event === 'settings') setLoaded(false) })

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    const gid = glaeubigerId.replace(/\s/g, '').toUpperCase()
    const ibanNorm = iban.replace(/\s/g, '').toUpperCase()
    try {
      const body: Record<string, unknown> = { name, address }
      // SEPA nur bei entsperrtem Tresor ändern (sonst Stammdaten unangetastet lassen,
      // um den vorhandenen Envelope nicht versehentlich zu überschreiben).
      if (isUnlocked) {
        if (gid && !GLAEUBIGER_RE.test(gid)) {
          setError('Gläubiger-ID hat ein ungültiges Format (z. B. DE98ZZZ09999999999).')
          return
        }
        if (ibanNorm && !isValidIBAN(ibanNorm)) {
          setError('Die IBAN ist ungültig (Prüfsumme/Länge).')
          return
        }
        const hasSepa = !!(gid || ibanNorm || bic || kontoinhaber)
        if (hasSepa) {
          const env = await encryptClubSepa({
            glaeubiger_id: gid,
            iban: ibanNorm,
            bic: bic.replace(/\s/g, '').toUpperCase(),
            kontoinhaber,
          })
          body.sepa_ciphertext = env.sepa_ciphertext
          body.sepa_dek_enc = env.sepa_dek_enc
        } else {
          body.sepa_ciphertext = '' // löschen
        }
      }
      await api.put('/club', body)
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch {
      setError('Speichern fehlgeschlagen – bitte Eingaben prüfen.')
    }
  }

  return (
    <div className={`${CARD} px-5 py-5 max-w-lg`}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className={LABEL}>Vereinsname</label>
          <input value={name} onChange={e => setName(e.target.value)} className={INPUT} />
        </div>
        <div>
          <label className={LABEL}>Adresse</label>
          <input value={address} onChange={e => setAddress(e.target.value)} className={INPUT} />
        </div>

        <div className="pt-2 border-t border-brand-border-subtle">
          <h3 className={`${SUBSECTION_TITLE} mb-3`}>SEPA-Stammdaten</h3>
          {!isUnlocked && (
            <div className="mb-3 p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
              {sepaEnv
                ? 'SEPA-Stammdaten sind verschlüsselt. Zum Anzeigen/Ändern den Bankdaten-Tresor entsperren (Tresor-Seite). Name/Adresse lassen sich auch ohne Tresor speichern.'
                : 'Zum Erfassen der SEPA-Stammdaten den Bankdaten-Tresor entsperren (Tresor-Seite).'}
            </div>
          )}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className={LABEL}>Gläubiger-ID</label>
              <input value={glaeubigerId} onChange={e => setGlaeubigerId(e.target.value)} disabled={!isUnlocked} placeholder="DE98ZZZ09999999999" className={INPUT} />
            </div>
            <div>
              <label className={LABEL}>Kontoinhaber</label>
              <input value={kontoinhaber} onChange={e => setKontoinhaber(e.target.value)} disabled={!isUnlocked} className={INPUT} />
            </div>
            <div>
              <label className={LABEL}>IBAN</label>
              <input value={iban} onChange={e => setIban(e.target.value)} disabled={!isUnlocked} placeholder="DE.." className={INPUT} />
            </div>
            <div>
              <label className={LABEL}>BIC</label>
              <input value={bic} onChange={e => setBic(e.target.value)} disabled={!isUnlocked} className={INPUT} />
            </div>
          </div>
        </div>

        {error && (
          <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
        )}
        <button type="submit" className={BTN_PRIMARY}>
          {saved ? <span className="inline-flex items-center gap-1">Gespeichert <Check className="w-4 h-4" /></span> : 'Speichern'}
        </button>
      </form>
    </div>
  )
}
