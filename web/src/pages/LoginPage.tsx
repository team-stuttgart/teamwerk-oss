import { useState, FormEvent } from 'react'
import { useNavigate, useSearchParams, Link } from 'react-router-dom'
import { useAuth } from '../contexts/AuthContext'
import PasswordInput from '../components/forms/PasswordInput'
import { BTN_PRIMARY, CARD, INPUT, LABEL } from '../lib/buttonStyles'
import { ENTRY_TITLE, PAGE_TITLE } from '../lib/typography'
import { useInstance } from '../lib/instance'
import { errorData } from '../lib/errors'
import HowtoDetails from '../components/HowtoDetails'
import { PASSWORD_ROTATION_REASON } from '../lib/passwordTexts'

export default function LoginPage() {
  const { login } = useAuth()
  const instance = useInstance()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState(
    searchParams.get('error') === 'invalid_token'
      ? 'Der Bestätigungslink ist ungültig oder abgelaufen.'
      : ''
  )

  // Gesperrt durch eine sofortige Passwort-Rotation: Login verweigert, Weg über „Passwort vergessen".
  const [expired, setExpired] = useState<{ comment: string } | null>(null)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setExpired(null)
    try {
      await login(email, password)
      const next = searchParams.get('next')
      navigate(next && next.startsWith('/') && !next.startsWith('//') ? next : '/')
    } catch (err) {
      const data = errorData<{ error?: string; comment?: string }>(err)
      if (data?.error === 'password_expired') {
        setExpired({ comment: data.comment ?? '' })
        return
      }
      setError('E-Mail/Spielername oder Passwort ungültig.')
    }
  }

  return (
    <div className="min-h-screen flex flex-col sm:flex-row bg-brand-gray ui-entry">
      {/* Logo Section - Hidden on Mobile */}
      <div className="hidden sm:flex flex-col justify-center items-center sm:w-56 shrink-0 px-8 py-12 text-brand-ink">
        <img src={instance.logo_url} alt={instance.name} className="h-20 w-20 mb-6 ui-entry-logo" />
        <h1 className={`${PAGE_TITLE} mb-1`}>TeamWERK</h1>
        <p className="text-brand-ink/50 text-sm">{instance.name}</p>
      </div>

      {/* Login Form */}
      <div className="flex-1 flex items-center justify-center bg-brand-white sm:rounded-l-3xl sm:border-l-4 sm:border-brand-accent inhalt-rahmen inhalt-rahmen-bg">
        <div className="w-full max-w-sm px-4 sm:px-8 py-8 sm:py-0">
          {/* Mobile Logo */}
          <div className="sm:hidden flex flex-col items-center mb-8">
            <img src={instance.logo_url} alt={instance.name} className="h-16 w-16 mb-4 ui-entry-logo" />
            <h1 className={`${PAGE_TITLE} mb-1`}>TeamWERK</h1>
            <p className="text-brand-ink/50 text-sm">{instance.name}</p>
          </div>

          <div className={`${CARD} p-8 ui-entry-box`}>
            <h2 className={`${ENTRY_TITLE} mb-6`}>Anmelden</h2>
            <form onSubmit={handleSubmit} className="space-y-4">
              {error && <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>}
              {expired && (
                <div role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger space-y-2">
                  <p>
                    Dein Zugang ist gesperrt, alle Passwörter müssen neu gesetzt werden. Setze deines über{' '}
                    <Link to="/passwort-vergessen" className="underline font-medium">Passwort vergessen</Link>{' '}
                    neu, danach kannst du dich wieder anmelden.
                  </p>
                  <HowtoDetails summary="Warum?">{expired.comment || PASSWORD_ROTATION_REASON}</HowtoDetails>
                </div>
              )}
              <div>
                <label className={LABEL}>E-Mail oder Spielername</label>
                <input
                  type="text"
                  value={email}
                  onChange={e => setEmail(e.target.value)}
                  autoComplete="username"
                  required
                  className={INPUT}
                />
              </div>
              <div>
                <label className={LABEL}>Passwort</label>
                <PasswordInput
                  value={password}
                  onChange={setPassword}
                  autoComplete="current-password"
                  required
                />
              </div>
              <button
                type="submit"
                className={`w-full ${BTN_PRIMARY}`}
              >
                Anmelden
              </button>
            </form>
            <div className="mt-4 text-center text-sm space-y-1">
              <div>
                <Link
                  to="/passwort-vergessen"
                  className="text-brand-ink hover:text-brand-accent transition-colors"
                >
                  Passwort vergessen?
                </Link>
              </div>
              <div>
                <Link
                  to="/join"
                  className="text-brand-ink hover:text-brand-accent transition-colors"
                >
                  Beitrittsantrag stellen
                </Link>
              </div>
              <div>
                <Link
                  to="/datenschutz"
                  className="text-brand-text-muted hover:text-brand-text transition-colors"
                >
                  Datenschutz
                </Link>
                <span className="text-brand-text-muted"> · </span>
                <a
                  href={instance.source_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-brand-text-muted hover:text-brand-text transition-colors"
                >
                  Quellcode (AGPL)
                </a>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
