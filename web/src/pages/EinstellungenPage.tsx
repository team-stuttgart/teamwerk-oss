import { Link, Navigate, useSearchParams } from 'react-router-dom'
import { Building2, ChevronRight, ClipboardList, KeyRound, Mail, TrendingUp, Wallet } from 'lucide-react'
import type { ReactNode } from 'react'
import { useAuth } from '../contexts/AuthContext'
import { PageHeader } from '../components/ui'
import { CARD } from '../lib/buttonStyles'
import { SECTION_TITLE } from '../lib/typography'
import { LEGACY_SETTINGS_TABS, SETTINGS_AREAS, type SettingsAreaKey } from '../lib/settingsAreas'

const ICONS: Record<SettingsAreaKey, ReactNode> = {
  verein: <Building2 className="w-6 h-6" />,
  mitglieder: <Mail className="w-6 h-6" />,
  funktionen: <KeyRound className="w-6 h-6" />,
  dienste: <ClipboardList className="w-6 h-6" />,
  finanzen: <Wallet className="w-6 h-6" />,
  spielerentwicklung: <TrendingUp className="w-6 h-6" />,
}

/**
 * Übersicht der Einstellungen: je Bereich eine Kachel, nur die Bereiche, die
 * der Server in navRoutes liefert (policy.SettingsAreas). Alte Links
 * `/einstellungen?tab=…` leiten auf den neuen Bereich um.
 */
export default function EinstellungenPage() {
  const { navRoutes } = useAuth()
  const [params] = useSearchParams()
  const legacy = LEGACY_SETTINGS_TABS[params.get('tab') ?? '']
  if (legacy) return <Navigate to={legacy} replace />

  const areas = SETTINGS_AREAS.filter(a => navRoutes.includes(a.route))
  return (
    <div>
      <PageHeader title="Einstellungen" subtitle="Konfiguration des Vereins, je Bereich mit eigenem Recht" />
      <div className="grid gap-4 sm:grid-cols-2 max-w-4xl">
        {areas.map(a => (
          <Link key={a.key} to={a.route} className={`${CARD} p-5 flex items-start gap-4 hover:bg-brand-table-select transition-colors`}>
            <span className="text-brand-text-muted mt-0.5">{ICONS[a.key]}</span>
            <span className="flex-1 min-w-0">
              <h2 className={SECTION_TITLE}>{a.label}</h2>
              <span className="block text-sm text-brand-text-muted mt-1">{a.description}</span>
            </span>
            <ChevronRight className="w-5 h-5 text-brand-text-subtle mt-0.5" />
          </Link>
        ))}
      </div>
    </div>
  )
}
