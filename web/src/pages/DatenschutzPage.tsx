import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowLeft } from 'lucide-react'
import MarkdownRenderer from '../components/MarkdownRenderer'
import { PAGE_TITLE } from '../lib/typography'
import { CARD } from '../lib/buttonStyles'

interface Privacy {
  markdown: string
  configured: boolean
}

// Die Datenschutzerklärung pflegt der Vorstand je Instanz (Einstellungen →
// Datenschutz). Ohne Pflege liefert der Server eine Vorlage, die selbst den
// Hinweis trägt, dass der Verein sie noch nicht ausgefüllt hat. Öffentliche
// Route: bewusst fetch statt api, damit kein Token-Refresh angestoßen wird.
export default function DatenschutzPage() {
  const [privacy, setPrivacy] = useState<Privacy | null>(null)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    let cancelled = false
    fetch('/api/privacy')
      .then(r => (r.ok ? (r.json() as Promise<Privacy>) : Promise.reject(new Error(String(r.status)))))
      .then(p => { if (!cancelled) setPrivacy(p) })
      .catch(() => { if (!cancelled) setFailed(true) })
    return () => { cancelled = true }
  }, [])

  return (
    <div className="min-h-screen bg-brand-gray">
      <div className="max-w-3xl mx-auto px-4 py-8 sm:py-12">
        <Link
          to="/login"
          className="inline-flex items-center gap-2 text-sm text-brand-text-muted hover:text-brand-text mb-6"
        >
          <ArrowLeft className="w-4 h-4" />
          Zurück zur Anmeldung
        </Link>

        <div className={`${CARD} p-6 sm:p-8`}>
          <h1 className={`${PAGE_TITLE} mb-4`}>Datenschutzerklärung</h1>
          {privacy && <MarkdownRenderer markdown={privacy.markdown} />}
          {!privacy && !failed && <p className="text-sm text-brand-text-muted">Wird geladen…</p>}
          {failed && (
            <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
              Die Datenschutzerklärung konnte nicht geladen werden. Bitte später erneut versuchen.
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
