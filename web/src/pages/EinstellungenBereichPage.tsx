import { lazy, Suspense, type ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { ChevronLeft } from 'lucide-react'
import { useAuth } from '../contexts/AuthContext'
import { PageHeader, Tabs } from '../components/ui'
import { settingsArea, type SettingsAreaKey } from '../lib/settingsAreas'

// Abschnitte und eingebettete Seiten laden erst mit ihrem Reiter.
const SaisonsSection = lazy(() => import('../components/settings/SaisonsSection'))
const AltersklassenSection = lazy(() => import('../components/settings/AltersklassenSection'))
const StammvereineSection = lazy(() => import('../components/settings/StammvereineSection'))
const VerbandsnamenSection = lazy(() => import('../components/settings/VerbandsnamenSection'))
const DatenschutzSection = lazy(() => import('../components/settings/DatenschutzSection'))
const BegruessungsmailSection = lazy(() => import('../components/settings/BegruessungsmailSection'))
const HeimspieltageSection = lazy(() => import('../components/settings/HeimspieltageSection'))
const VereinSepaSection = lazy(() => import('../components/settings/VereinSepaSection'))
const BeitraegeSection = lazy(() => import('../components/settings/BeitraegeSection'))
const DutyNudgeSettings = lazy(() => import('../components/DutyNudgeSettings'))
const CompetencyManager = lazy(() => import('../components/development/CompetencyManager'))
const AdminVenuesPage = lazy(() => import('./AdminVenuesPage'))
const AdminDutyTypesPage = lazy(() => import('./AdminDutyTypesPage'))
const AdminDutyTemplatesPage = lazy(() => import('./AdminDutyTemplatesPage'))
const TresorPage = lazy(() => import('./admin/TresorPage'))

function content(tab: string): ReactNode {
  switch (tab) {
    case 'saisons': return <SaisonsSection />
    case 'altersklassen': return <AltersklassenSection />
    case 'stammvereine': return <StammvereineSection />
    case 'orte': return <AdminVenuesPage embedded />
    case 'verbandsname': return <VerbandsnamenSection />
    case 'datenschutz': return <DatenschutzSection />
    case 'begruessungsmail': return <BegruessungsmailSection />
    case 'diensttypen': return <AdminDutyTypesPage embedded />
    case 'vorlagen': return <AdminDutyTemplatesPage embedded />
    case 'heimspieltage': return <HeimspieltageSection />
    case 'motivation': return <DutyNudgeSettings />
    case 'stammdaten': return <VereinSepaSection />
    case 'beitraege': return <BeitraegeSection />
    case 'tresor': return <TresorPage embedded />
    case 'kompetenzen': return <CompetencyManager />
    default: return null
  }
}

// Breite Tabellen-Seiten brauchen mehr Platz als die Formular-Abschnitte.
const WIDE = new Set(['orte', 'diensttypen', 'vorlagen'])

/**
 * Ein Bereich der Einstellungen (Change menue-einstellungen-system). Der
 * Route-Guard (NavRoute) prüft den Bereich, die Reiter mit eigener Capability
 * filtert die Seite — so erscheint kein Abschnitt, dessen Speichern 403 gäbe.
 */
export default function EinstellungenBereichPage({ area: key }: { area: SettingsAreaKey }) {
  const { hasCapability } = useAuth()
  const [params, setParams] = useSearchParams()
  const area = settingsArea(key)
  const tabs = area.tabs.filter(t => !t.cap || hasCapability(t.cap))
  const active = tabs.find(t => t.key === params.get('tab'))?.key ?? tabs[0]?.key ?? ''

  return (
    <div>
      <PageHeader
        title={area.label}
        subtitle={(
          <Link to="/einstellungen" className="inline-flex items-center gap-1 hover:text-brand-text">
            <ChevronLeft className="w-4 h-4" />Einstellungen
          </Link>
        )}
        tabs={tabs.length > 1 ? (
          <Tabs label="Abschnitt" items={tabs} value={active} onChange={k => setParams({ tab: k }, { replace: true })} />
        ) : undefined}
      />
      <div className={WIDE.has(active) ? '' : 'max-w-3xl'}>
        {tabs.length === 0 && (
          <p className="text-sm text-brand-text-muted">In diesem Bereich gibt es für dich nichts zu ändern.</p>
        )}
        <Suspense fallback={<p className="text-sm text-brand-text-muted">Laden…</p>}>
          {content(active)}
        </Suspense>
      </div>
    </div>
  )
}
