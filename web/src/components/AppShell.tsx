import { useLiveUpdates } from '../hooks/useLiveUpdates'
import HowtoDetails from './HowtoDetails'
import { PASSWORD_ROTATION_REASON } from '../lib/passwordTexts'
import { Suspense, useState, useEffect, useCallback, useRef } from 'react'
import { Outlet, NavLink, useNavigate, useLocation } from 'react-router-dom'
import { createPortal } from 'react-dom'
import { useRegisterSW } from 'virtual:pwa-register/react'
import { Menu, X, Eye, RefreshCw, ChevronDown, ChevronRight, ChevronLeft, AlertTriangle, Home, CalendarDays, ClipboardList, MessageSquare, ShieldCheck, ShieldOff } from 'lucide-react'
import { BottomNav, type BottomNavItem } from './ui'
import { useUiVariant } from '../lib/uiVariant'
import ChangelogModal from './ChangelogModal'
import GameResultsModal from './GameResultsModal'
import { useGameResults } from '../hooks/useGameResults'
import DutyNudgeModal from './DutyNudgeModal'
import { useDutyNudges } from '../hooks/useDutyNudges'
import RouteErrorBoundary from './RouteErrorBoundary'
import MaintenanceBanner from './MaintenanceBanner'
import AdminRoleDialog from './AdminRoleDialog'
import { useAuth } from '../contexts/AuthContext'
import { useMediaQuery } from '../lib/useMediaQuery'
import { usePushSubscription } from '../hooks/usePushSubscription'
import { useChatEvents } from '../hooks/useChatEvents'
import { useScrollRestoration } from '../hooks/useScrollRestoration'
import { installScrollForward } from '../lib/scrollForward'
import { HistoryBaseContext, historyIdx } from '../hooks/useGoBack'
import { useVersion } from '../contexts/VersionContext'
import { reloadWithSwActivation } from '../lib/reload'
import { api, setMaintenanceHandler } from '../lib/api'
import { useInstance } from '../lib/instance'
import { seenMode } from '../lib/chatE2ee/seen'
import { chatUnreadCounts } from '../lib/chatUnread'
import {
  setChannelDimension,
  setTeamSlugDimension,
  setRoleDimension,
  slugifyTeam,
  trackPageview,
} from '../lib/telemetry'

interface NavModule {
  label: string
  // `cap`: Eintrag erscheint zusätzlich nur mit dieser Capability — für Seiten,
  // deren Route breiter offen ist als ihr Menüplatz.
  items: { to: string; label: string; end?: boolean; indent?: boolean; cap?: string }[]
}

// Static layout descriptor — defines grouping, labels, and ordering.
// Visibility is determined server-side via GET /api/me → nav routes.
const navModules: NavModule[] = [
  {
    label: 'Nutzer',
    items: [
      { to: '/', label: 'Dashboard', end: true },
      { to: '/profil', label: 'Mein Profil' },
      { to: '/profil/trainingstagebuch', label: 'Mein Trainingstagebuch' },
    ],
  },
  {
    label: 'Spielbetrieb',
    items: [
      { to: '/kalender', label: 'Kalender' },
      { to: '/termine', label: 'Termine' },
      { to: '/videos', label: 'Videos' },
      { to: '/staffeln', label: 'Staffeln' },
      { to: '/anwesenheit', label: 'Anwesenheit' },
      { to: '/trainingstagebuch', label: 'Trainingstagebuch' },
    ],
  },
  {
    label: 'Verein',
    items: [
      { to: '/mein-team', label: 'Mein Team' },
      { to: '/dokumente', label: 'Dokumente' },
      { to: '/dienste', label: 'Dienste' },
      { to: '/dienste/rangliste', label: 'Dienst-Rangliste' },
      { to: '/mitfahrgelegenheiten', label: 'Mitfahrten' },
      { to: '/chat', label: 'Nachrichten' },
      { to: '/spielberichte', label: 'Spielberichte' },
      { to: '/spielberichte/pruefen', label: 'Spielbericht prüfen' },
    ],
  },
  // Verwaltung: laufende Arbeit an Daten. Konfiguration steht unter
  // Einstellungen, Systemfunktionen unter System (Change menue-einstellungen-system).
  {
    label: 'Verwaltung',
    items: [
      { to: '/mitglieder', label: 'Mitglieder' },
      { to: '/nutzer', label: 'Nutzerverwaltung' },
      { to: '/kader', label: 'Kader' },
      { to: '/uebungsgruppen', label: 'Übungsgruppen' },
      { to: '/kinderschutz', label: 'Kinderschutz' },
      { to: '/beitragslauf', label: 'Beitragslauf' },
    ],
  },
  {
    label: 'Einstellungen',
    items: [
      { to: '/einstellungen/verein', label: 'Verein' },
      { to: '/einstellungen/mitglieder', label: 'Mitglieder' },
      { to: '/einstellungen/funktionen', label: 'Funktionen und Rechte' },
      { to: '/einstellungen/dienste', label: 'Dienste' },
      { to: '/einstellungen/finanzen', label: 'Finanzen' },
      { to: '/einstellungen/spielerentwicklung', label: 'Spielerentwicklung' },
    ],
  },
  {
    label: 'System',
    items: [
      { to: '/system/wartung', label: 'Wartungsmodus' },
      { to: '/system/protokoll', label: 'Aktivitätsprotokoll' },
    ],
  },
]

// Label des Moduls, das die aktuelle Route enthält (für Akkordeon-Default + aktive Hervorhebung).
function activeModuleLabel(pathname: string): string | null {
  for (const m of navModules) {
    if (m.items.some(item => (item.end ? pathname === item.to : pathname.startsWith(item.to)))) {
      return m.label
    }
  }
  return null
}

// Akkordeon: genau ein offenes Modul ('' = alle zu). Beim Start das Modul der aktuellen
// Route öffnen, sonst den zuletzt gemerkten Zustand, sonst das erste Modul.
function initOpenModule(): string {
  const stored = localStorage.getItem('nav-open-module')
  if (stored !== null) return stored
  return activeModuleLabel(window.location.pathname) ?? navModules[0].label
}

interface ChildEntry { id: number; first_name: string; last_name: string }

// Fälligkeit der Passwort-Rotation als Datum (die API liefert RFC3339 mit Zone).
function fmtRotationDeadline(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

// Uhrzeit der Endzeit der Admin-Rolle, z. B. „19:40“.
function adminUntilTime(ms: number): string {
  return new Date(ms).toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
}

export default function AppShell() {
  const { user, loading, logout, impersonating, stopImpersonation, navRoutes: navRouteList, capabilities, passwordChangeRecommended, dismissPasswordChangeHint, passwordRotation, syncPasswordRotation, syncPermissions, takeAdminRole, leaveAdminRole, adminRoleDialogOpen, adminRoleMinutes, openAdminRoleDialog, closeAdminRoleDialog } = useAuth()
  // Admin-Rolle auf Zeit (Change admin-rolle-auf-zeit): angenommen, solange adminUntil gesetzt ist.
  const adminUntil = !impersonating && user?.role === 'admin' && user.adminUntil ? user.adminUntil : null
  const canTakeAdmin = !impersonating && !!user?.canAdmin && !adminUntil
  // Neu ausgelöste oder umgestellte Passwort-Rotation sofort sichtbar machen.
  useLiveUpdates(event => {
    if (event === 'password-rotation') syncPasswordRotation?.()
    // Vereinsfunktionen oder Zuweisungen geändert: neues Token, neue Navigation.
    if (event === 'permissions-changed') syncPermissions?.()
  })
  const navigate = useNavigate()
  const location = useLocation()
  const isPhone = useMediaQuery('(max-width: 639px)')
  // Touch-Geräte unter 1024 px (Tablet, Handy quer) bekommen in matchday die Handy-Shell (Change ui-matchday-regeln).
  const isTouchTablet = useMediaQuery('(max-width: 1023px) and (pointer: coarse)')
  const instance = useInstance()
  usePushSubscription()
  const gameResults = useGameResults()
  const dutyNudges = useDutyNudges()
  const { version, updateAvailable: sseUpdateAvailable } = useVersion()
  const [swUpdateAvailable, setSwUpdateAvailable] = useState(false)
  useRegisterSW({ onNeedRefresh() { setSwUpdateAvailable(true) } })
  const showUpdateBanner = sseUpdateAvailable || swUpdateAvailable
  // Rotations-Hinweis gilt bis zum Neuladen als gelesen; die Frist selbst bleibt.
  const [rotationHintDismissed, setRotationHintDismissed] = useState(false)
  // Baseline: History-Index beim AppShell-Mount. „Zurück" darf nur weiter
  // zurück gehen, als wir bei Session-Start standen — sonst landet der erste
  // Klick nach Login auf /login (führt zum Ausloggen).
  // Seiten mit eigenem Zurück-Knopf lesen denselben Wert über `useGoBack`.
  const [initialHistoryIdx] = useState<number>(historyIdx)
  // Scroll-Container der App ist dieses <main> (overflow-auto), nicht das Dokument.
  // Die iOS-Homescreen-PWA stellt dessen Position beim Zurück nicht selbst wieder her.
  const mainRef = useRef<HTMLElement>(null)
  useScrollRestoration(mainRef)
  // Scrollen auf nicht scrollbaren Rändern (Polster, Kartenrahmen, Kopfleisten)
  // erreicht die Scrollfläche der Seite, siehe lib/scrollForward.ts.
  useEffect(() => (mainRef.current ? installScrollForward(mainRef.current) : undefined), [])
  const [canGoBack, setCanGoBack] = useState(false)
  // Variante „matchday“: Der Zurück-Knopf sitzt im gelben Seitenkopf statt als
  // Leiste darüber. Die Seiten rendern ihren Kopf selbst; AppShell hängt den
  // Knopf per Portal hinein und sucht den Kopf nach jeder DOM-Änderung neu
  // (Seiten laden asynchron). Ohne Kopf bleibt die bisherige Leiste.
  const [backTarget, setBackTarget] = useState<Element | null>(null)
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [showChangelog, setShowChangelog] = useState(false)
  const [openModule, setOpenModule] = useState<string>(initOpenModule)
  const [navChildren, setNavChildren] = useState<ChildEntry[]>([])
  const navRoutes = new Set(navRouteList)
  const [chatUnread, setChatUnread] = useState(0)
  // „Noch nie geladen" ist etwas anderes als „nichts ungelesen" — beides wäre
  // sonst die 0. Vor dem ersten Erfolg zeigt keine Anzeigestelle einen Badge,
  // und ein gescheiterter Ladeversuch lässt den zuletzt bekannten Wert stehen,
  // statt ihn auf 0 zurückzusetzen.
  const [chatUnreadLoaded, setChatUnreadLoaded] = useState(false)
  // Kurzer Overlay-Hinweis, wenn ein Mutations-Request durch die
  // Maintenance-Middleware mit 503 abgewiesen wurde. Der Banner (persistent
  // oben) bleibt getrennt sichtbar — dieser Toast reagiert auf den konkreten
  // Klick, damit der Nutzer die Wartungssperre in Verbindung mit seiner
  // Aktion sieht.
  const [maintenanceToast, setMaintenanceToast] = useState(false)
  useEffect(() => {
    let timer: number | undefined
    setMaintenanceHandler(() => {
      setMaintenanceToast(true)
      window.clearTimeout(timer)
      timer = window.setTimeout(() => setMaintenanceToast(false), 5000)
    })
    return () => {
      setMaintenanceHandler(null)
      window.clearTimeout(timer)
    }
  }, [])
  // Matomo team_slug Custom Dimension. 'none' = kein Team; 'unknown' = Endpoint-Fehler; 'mixed' = mehrere Teams.
  const [teamSlug, setTeamSlug] = useState<string>('none')

  const loadChatUnread = useCallback(async () => {
    if (!user) return
    try {
      const [convs, bcs] = await Promise.all([
        api.get('/chat/conversations'),
        api.get('/chat/broadcasts'),
      ])
      setChatUnread(chatUnreadCounts(convs.data, bcs.data).total)
      setChatUnreadLoaded(true)
    } catch {
      // Bewusst still für die Anzeige: kein Dialog, kein Sprung auf 0 — der
      // zuletzt bekannte Wert bleibt stehen. Für den Zustand ist der Fehlschlag
      // aber nicht folgenlos: `chatUnreadLoaded` bleibt false, und der nächste
      // Auslöser (Sichtbarwerden, `online`, Live-Ereignis) holt den Versuch
      // nach. Ein Kaltstart ohne Netz darf den Zähler nicht dauerhaft auf 0
      // festschreiben.
    }
  }, [user])

  useEffect(() => {
    if (!user) return
    api.get('/profile/me').then(r => {
      const kids: ChildEntry[] = (r.data?.children ?? [])
        .slice()
        .sort((a: ChildEntry, b: ChildEntry) => a.first_name.localeCompare(b.first_name, 'de'))
      setNavChildren(kids)
    }).catch(() => {})
    // Identitätswechsel: die Zahl des Vorgängers darf nicht kurz stehen bleiben.
    // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
    setChatUnreadLoaded(false)
    loadChatUnread()
    // Effekt soll nur bei Wechsel der Nutzer-Identität laufen (user?.id), nicht bei jeder user-Objektreferenz
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user?.id, loadChatUnread])

  // Chat-Verschlüsselung: läuft app-weit, damit dieses Gerät anderen Mitgliedern
  // ausstehende Chat-Schlüssel auch dann nachreicht, wenn der Chat zu ist.
  const e2eeUser = user && (instance.chat_e2ee || seenMode(user.id)) ? user.id : null
  useEffect(() => {
    if (e2eeUser === null) return
    void import('../lib/chatE2ee/session').then(s => s.start(e2eeUser))
    return () => { void import('../lib/chatE2ee/session').then(s => s.stop()) }
  }, [e2eeUser])

  useChatEvents((event) => {
    if (e2eeUser !== null && event.startsWith('chat:keys-changed')) {
      void import('../lib/chatE2ee/session').then(s => s.sharePending())
    }
    if (event.startsWith('chat:new-message') || event === 'chat:new-broadcast' || event === 'chat:conversation-read') {
      loadChatUnread()
    }
  })

  // Zweiter Weg zur Wahrheit, unabhängig vom Live-Kanal. Eine Homescreen-PWA
  // wird beim Wechsel in den Hintergrund eingefroren und später FORTGESETZT,
  // nicht neu geladen — ohne diesen Effekt gäbe es dort keinen Auslöser mehr,
  // sobald der SSE-Kanal einmal weg war. Der Refetch hängt bewusst nicht am
  // Reconnect-Erfolg: er ist der Sicherheitsgurt für genau den Fall, dass mit
  // dem Kanal etwas nicht stimmt.
  useEffect(() => {
    if (!user) return
    const onVisible = () => {
      if (document.visibilityState === 'visible') loadChatUnread()
    }
    const onOnline = () => loadChatUnread()
    document.addEventListener('visibilitychange', onVisible)
    window.addEventListener('online', onOnline)
    return () => {
      document.removeEventListener('visibilitychange', onVisible)
      window.removeEventListener('online', onOnline)
    }
  }, [user, loadChatUnread])

  useEffect(() => {
    if (!user) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
      setTeamSlug('none')
      return
    }
    let cancelled = false
    api.get('/teams/my')
      .then(r => {
        if (cancelled) return
        const teams = (r.data ?? []) as { name?: string }[]
        if (teams.length === 0) setTeamSlug('none')
        else if (teams.length === 1 && teams[0].name) setTeamSlug(slugifyTeam(teams[0].name))
        else setTeamSlug('mixed')
      })
      .catch(() => {
        if (!cancelled) setTeamSlug('unknown')
      })
    return () => { cancelled = true }
    // Wie der Profil-Loader oben: nur bei Wechsel der Nutzer-Identität neu laden.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user?.id])

  useEffect(() => {
    if (loading || !user) return
    setChannelDimension()
    setTeamSlugDimension(teamSlug)
    setRoleDimension(user.role)
    trackPageview(window.location.href, document.title)
  }, [location.pathname, location.search, loading, user, teamSlug])

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
    setCanGoBack(historyIdx() > initialHistoryIdx)
  }, [location, initialHistoryIdx])

  useEffect(() => {
    const nav = navigator as Navigator & {
      setAppBadge?: (n?: number) => Promise<void>
      clearAppBadge?: () => Promise<void>
    }
    if (!('setAppBadge' in nav)) return
    if (chatUnread > 0) {
      nav.setAppBadge?.(chatUnread).catch(() => {})
    } else {
      nav.clearAppBadge?.().catch(() => {})
    }
  }, [chatUnread])

  useEffect(() => {
    if (user) return
    const nav = navigator as Navigator & { clearAppBadge?: () => Promise<void> }
    if ('clearAppBadge' in nav) {
      nav.clearAppBadge?.().catch(() => {})
    }
  }, [user])

  const handleLogout = async () => {
    await logout()
    navigate('/login')
  }

  // Akkordeon: das geklickte Modul öffnen und alle anderen schließen; ein erneuter Klick
  // auf das offene Modul klappt es zu ('').
  const toggleModule = (label: string) => {
    setOpenModule(prev => {
      const next = prev === label ? '' : label
      localStorage.setItem('nav-open-module', next)
      return next
    })
  }

  // Bei Navigation (auch per Direktlink/navigate) das Modul der aktiven Route aufklappen,
  // damit der aktive Eintrag sichtbar ist und die Akkordeon-Auswahl der Seite folgt.
  useEffect(() => {
    const active = activeModuleLabel(location.pathname)
    if (active) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Sync an die Route (Akkordeon folgt der aktiven Seite)
      setOpenModule(active)
      localStorage.setItem('nav-open-module', active)
    }
  }, [location.pathname])

  const closeSidebar = () => setSidebarOpen(false)

  // Badge-Werte pro Route. Heute ein Eintrag — die Map ist die Naht, an der
  // weitere Zähler andocken, ohne dass Nav-Item und Modul-Header erneut je
  // einen Sonderfall bekommen.
  const navBadges: Record<string, number> = { '/chat': chatUnreadLoaded ? chatUnread : 0 }

  // Sichtbare Module samt Badge-Summe, bewusst VOR dem Render berechnet:
  // ein eingeklapptes Modul rendert seine Items gar nicht, und der Hamburger
  // im mobilen Header steht außerhalb der Sidebar, braucht die Summen aber
  // ebenfalls. Die Summe läuft über die bereits gegen `navRoutes` gefilterten
  // Items — dadurch erbt der Header die Sichtbarkeitsprüfung ohne zweiten Check.
  const visibleModules = navModules
    .map(mod => {
      const visibleItems = mod.items.filter(item => {
        if (!user) return false
        // While /api/me is loading, fall back to showing all items to avoid flash
        if (navRoutes.size === 0) return true
        if (item.cap && !capabilities.includes(item.cap)) return false
        return navRoutes.has(item.to)
      })
      return {
        mod,
        visibleItems,
        badge: visibleItems.reduce((s, item) => s + (navBadges[item.to] ?? 0), 0),
      }
    })
    .filter(m => m.visibleItems.length > 0)

  // Der Hamburger steht für das gesamte Menü, nicht für eine einzelne Route —
  // deshalb nur ein Punkt, keine Zahl (die wäre mit einem zweiten navBadges-
  // Eintrag nicht mehr sinnvoll summierbar). `navBadges` roh auszuwerten würde
  // die navRoutes-Filterung umgehen, daher der Weg über die Modul-Summen.
  const navBadgeTotal = visibleModules.reduce((s, m) => s + m.badge, 0)

  // Variante „matchday“ auf dem Handy: Tab-Leiste unten statt Hamburger
  // (Change ui-matchday, mobile-navigation). Einträge nur, wenn die Route nach
  // Rechten sichtbar ist; „Mehr“ öffnet die volle Navigation.
  const matchday = useUiVariant() === 'matchday'
  // Shell wie auf dem Handy: klassisch nur unter 640 px, in matchday auch auf Touch-Geräten bis 1023 px.
  const touchShell = matchday && isTouchTablet && !isPhone
  const isMobile = isPhone || touchShell
  const matchdayNav = matchday && isMobile
  useEffect(() => {
    const main = mainRef.current
    if (!matchday || !main) return
    const find = () => setBackTarget(main.querySelector('.ui-page-header, .ui-hero'))
    find()
    const mo = new MutationObserver(find)
    mo.observe(main, { childList: true, subtree: true })
    return () => mo.disconnect()
  }, [matchday, location.pathname])
  const canSee = (to: string) => navRoutes.size === 0 || navRoutes.has(to)
  const bottomItems: BottomNavItem[] = [
    { key: 'start', label: 'Start', to: '/', icon: <Home className="w-5 h-5" />, match: ['/'] },
    ...(canSee('/termine') ? [{ key: 'termine', label: matchday ? 'Termine' : 'Kalender', to: '/termine', icon: <CalendarDays className="w-5 h-5" />, match: ['/termine', '/kalender'] }] : []),
    ...(canSee('/dienste') ? [{ key: 'dienste', label: 'Dienste', to: '/dienste', icon: <ClipboardList className="w-5 h-5" />, match: ['/dienste'] }] : []),
    ...(canSee('/chat') ? [{ key: 'chat', label: 'Chat', to: '/chat', icon: <MessageSquare className="w-5 h-5" />, match: ['/chat'], badge: navBadges['/chat'] }] : []),
    { key: 'mehr', label: 'Mehr', icon: <Menu className="w-5 h-5" />, onClick: () => setSidebarOpen(true) },
  ]

  const sidebar = (
    <aside className="w-56 bg-brand-gray text-brand-ink flex flex-col overflow-y-auto ui-sidebar">
      <div className="px-4 py-5 border-b border-brand-ink/10 flex items-center justify-between">
        <NavLink to="/" onClick={closeSidebar} className="flex items-center gap-3 hover:opacity-80 transition-opacity">
          <img src={instance.logo_url} alt={instance.name} className="h-8 w-8" />
          {/* matchday: derselbe Absender wie die App-Leiste (Kurzname der Instanz) */}
          <span className="font-bold text-lg">{matchday ? instance.short_name : 'TeamWERK'}</span>
        </NavLink>
        {isMobile && (
          <button onClick={closeSidebar} aria-label="Schließen" className="text-brand-ink/60 hover:text-brand-ink transition-colors">
            <X className="w-5 h-5" />
          </button>
        )}
      </div>
      <nav className="flex-1 py-4">
        {visibleModules.map(({ mod, visibleItems, badge }) => {
          const isModuleActive = visibleItems.some(item => location.pathname.startsWith(item.to))
          const isOpen = openModule === mod.label
          return (
            <div key={mod.label}>
              <button
                onClick={() => toggleModule(mod.label)}
                className={`px-4 py-2 w-full text-left flex items-center justify-between text-xs font-semibold uppercase tracking-wider ${isModuleActive ? 'text-brand-ink' : 'text-brand-ink/40'}`}
              >
                {mod.label}
                <span className="flex items-center gap-2">
                  {badge > 0 && (
                    <span className="bg-brand-accent text-brand-ink text-xs font-bold rounded-full px-1.5 py-0.5 leading-none">
                      {badge}
                    </span>
                  )}
                  {isOpen
                    ? <ChevronDown className="w-4 h-4" />
                    : <ChevronRight className="w-4 h-4" />
                  }
                </span>
              </button>
              {isOpen && visibleItems.map(item => (
                <NavLink
                  key={item.to}
                  to={item.to}
                  end={item.end}
                  onClick={closeSidebar}
                  className={({ isActive }) =>
                    `flex items-center justify-between ${item.indent ? 'pl-10' : 'pl-7'} pr-4 py-2 text-sm transition-colors ${isActive ? 'bg-brand-accent text-brand-ink font-medium' : 'text-brand-ink/60 hover:bg-brand-ink hover:text-brand-accent'}`
                  }
                >
                  <span>{item.label}</span>
                  {(navBadges[item.to] ?? 0) > 0 && (
                    <span className="bg-brand-accent text-brand-ink text-xs font-bold rounded-full px-1.5 py-0.5 leading-none">
                      {navBadges[item.to]}
                    </span>
                  )}
                </NavLink>
              ))}
              {isOpen && mod.label === 'Nutzer' && navChildren.map(child => (
                <NavLink
                  key={`kind-${child.id}`}
                  to={`/profil/kind/${child.id}`}
                  onClick={closeSidebar}
                  className={({ isActive }) =>
                    `block pl-10 pr-4 py-2 text-sm transition-colors ${isActive ? 'bg-brand-accent text-brand-ink font-medium' : 'text-brand-ink/60 hover:bg-brand-ink hover:text-brand-accent'}`
                  }
                >
                  {child.first_name}
                </NavLink>
              ))}
            </div>
          )
        })}
      </nav>
      <div className="px-4 py-4 border-t border-brand-ink/10 text-xs">
        <div className="truncate mb-2 text-brand-ink/40">{user?.email}</div>
        {canTakeAdmin && (
          <button
            onClick={() => { closeSidebar(); openAdminRoleDialog?.() }}
            className="flex items-center gap-1.5 mb-2 font-semibold text-brand-ink/60 hover:text-brand-ink transition-colors"
          >
            <ShieldCheck className="w-4 h-4" />
            Admin-Rolle annehmen
          </button>
        )}
        {adminUntil && (
          <div className="mb-2">
            <div className="flex items-center gap-1.5 font-bold text-brand-danger">
              <ShieldCheck className="w-4 h-4" />
              Admin aktiv bis {adminUntilTime(adminUntil)}
            </div>
            <button
              onClick={() => { leaveAdminRole?.() }}
              className="flex items-center gap-1.5 mt-1.5 text-brand-ink/60 hover:text-brand-ink transition-colors"
            >
              <ShieldOff className="w-4 h-4" />
              Admin-Rolle verlassen
            </button>
          </div>
        )}
        <button onClick={handleLogout} className="text-brand-ink/40 hover:text-brand-ink transition-colors">
          Abmelden
        </button>
      </div>
      <div className="px-4 py-3 border-t border-brand-ink/10">
        <a
          href="/benutzerhandbuch.html"
          target="_blank"
          rel="noopener"
          onClick={closeSidebar}
          className="text-xs text-brand-ink/40 hover:text-brand-ink/70 transition-colors"
        >
          Anleitung
        </a>
        <span className="text-xs text-brand-ink/40"> · </span>
        <a
          href={instance.source_url}
          target="_blank"
          rel="noopener noreferrer"
          className="text-xs text-brand-ink/40 hover:text-brand-ink/70 transition-colors"
        >
          Quellcode
        </a>
      </div>
      {version && (
        <div className="px-4 py-3 border-t border-brand-ink/10">
          <button
            onClick={() => setShowChangelog(true)}
            className="text-xs text-brand-ink/40 hover:text-brand-ink/70 transition-colors"
          >
            {version}
          </button>
        </div>
      )}
    </aside>
  )

  return (
    <div className="h-screen h-dvh overflow-hidden flex flex-col" data-shell={touchShell ? 'touch' : undefined}>
      <MaintenanceBanner />
      <div className="flex-1 min-h-0 overflow-hidden flex bg-brand-gray">
      {/* Desktop sidebar (in der Touch-Shell per data-shell ausgeblendet) */}
      <div className="hidden sm:flex ui-sidebar-col">
        {sidebar}
      </div>

      {/* Mobile sidebar overlay */}
      {isMobile && sidebarOpen && (
        <>
          <div
            className="fixed inset-0 z-40 bg-brand-ink/40"
            onClick={closeSidebar}
          />
          <div className="fixed inset-y-0 left-0 z-50 w-56">
            {sidebar}
          </div>
        </>
      )}

      <div className="flex-1 flex flex-col min-h-0 min-w-0">
        {/* Mobile header */}
        <header className={`sm:hidden bg-brand-white border-b border-brand-ink/10 px-4 flex items-center gap-3 ${matchdayNav ? 'py-2.5 ui-appbar' : 'py-4'}`}>
          {!matchdayNav && <button
            onClick={() => setSidebarOpen(!sidebarOpen)}
            aria-label={navBadgeTotal > 0
              ? `Menü öffnen, ${navBadgeTotal} ungelesene ${navBadgeTotal === 1 ? 'Nachricht' : 'Nachrichten'}`
              : 'Menü öffnen'}
            className="relative text-brand-ink/60 hover:text-brand-ink transition-colors"
          >
            <Menu className="w-6 h-6" />
            {/* Punkt statt Zahl: der Button steht für das ganze Menü, die Zahl
                selbst trägt das aria-label. brand-accent wie alle übrigen
                Badges; der dünne brand-ink-Ring hält ihn auf dem weißen
                Header abgegrenzt, wo Gelb allein zerfließen würde. */}
            {navBadgeTotal > 0 && (
              <span
                aria-hidden="true"
                className="absolute top-0 right-0 w-2.5 h-2.5 rounded-full bg-brand-accent ring-1 ring-brand-ink/30"
              />
            )}
          </button>}
          {canGoBack && !(matchday && backTarget) && (
            <button
              onClick={() => navigate(-1)}
              aria-label="Zurück"
              className="text-brand-ink/60 hover:text-brand-ink transition-colors flex items-center gap-0.5"
            >
              <ChevronLeft className="w-5 h-5" />
              <span className="text-sm">Zurück</span>
            </button>
          )}
          {matchdayNav
            ? <span className="flex items-center gap-2 min-w-0"><img src={instance.logo_url} alt="" className="w-8 h-8 shrink-0" /><span className="ui-appbar-name truncate">{instance.short_name}</span></span>
            : <span className="font-bold text-lg">TeamWERK</span>}
        </header>

        {/* Update banner */}
        {showUpdateBanner && (
          <div className="bg-brand-accent text-brand-ink text-sm font-medium shrink-0">
            <div className="px-4 py-2 flex items-center gap-2">
              <RefreshCw className="w-4 h-4 shrink-0" />
              <span className="flex-1">Neue Version verfügbar</span>
              <button
                onClick={() => setShowChangelog(true)}
                className="text-xs text-brand-ink/60 hover:text-brand-ink transition-colors"
              >
                Details
              </button>
              <button
                onClick={reloadWithSwActivation}
                className="bg-brand-ink text-brand-accent rounded-sm px-2 py-0.5 text-xs font-semibold hover:bg-brand-ink/80 transition-colors"
              >
                Jetzt laden
              </button>
            </div>
          </div>
        )}

        {/* Impersonation banner */}
        {impersonating && (
          <div className="bg-brand-accent px-4 py-2 flex items-center gap-2 text-brand-ink text-sm font-medium shrink-0">
            <Eye className="w-4 h-4 shrink-0" />
            <span className="flex-1">Admin-Vorschau: <strong>{impersonating.name}</strong></span>
            <button
              onClick={stopImpersonation}
              className="flex items-center gap-1 bg-brand-ink text-brand-accent rounded-sm px-2 py-0.5 text-xs font-semibold hover:bg-brand-ink/80 transition-colors"
            >
              <X className="w-3 h-3" />
              Beenden
            </button>
          </div>
        )}

        {/* Admin-Rolle aktiv (admin-rolle-auf-zeit): unübersehbar, mit Endzeit */}
        {adminUntil && (
          <div role="status" className="bg-brand-danger text-brand-white px-4 py-2 flex items-center gap-2 text-sm font-medium shrink-0">
            <ShieldCheck className="w-4 h-4 shrink-0" />
            <span className="flex-1">
              Admin-Rolle aktiv bis <strong>{adminUntilTime(adminUntil)}</strong>
              <span className="hidden sm:inline"> · alle Änderungen werden protokolliert</span>
            </span>
            <button
              onClick={() => { leaveAdminRole?.() }}
              className="bg-brand-white text-brand-danger rounded-sm px-2 py-0.5 text-xs font-semibold hover:bg-brand-white/90 transition-colors"
            >
              Verlassen
            </button>
          </div>
        )}

        {/* Main content */}
        {/* Rahmen um den Scroll-Container: die große Eckfahne (nur UI_VARIANT=eckfahne,
            sonst `hidden`) sitzt hier statt als Hintergrund von <main> — als
            Hintergrund lief gescrollter Inhalt (Kalender, lange Listen) darüber. */}
        <div className="relative flex-1 flex flex-col min-h-0">
        <div aria-hidden="true" className="hidden pointer-events-none absolute top-0 left-[3px] z-30 w-11 h-11 inhalt-fahne" />
        <main ref={mainRef} className="flex-1 min-h-0 px-4 py-4 sm:p-8 overflow-auto bg-brand-white text-brand-text sm:rounded-tl-3xl sm:rounded-bl-3xl sm:border-l-4 sm:border-brand-accent inhalt-rahmen">
          {canGoBack && !(matchday && backTarget) && (
            <div className="hidden sm:block -mt-2 mb-3">
              <button
                onClick={() => navigate(-1)}
                className="flex items-center gap-1 text-sm text-brand-text-muted hover:text-brand-text transition-colors"
              >
                <ChevronLeft className="w-4 h-4" /> Zurück
              </button>
            </div>
          )}
          {matchday && canGoBack && backTarget && createPortal(
            <button type="button" onClick={() => navigate(-1)} aria-label="Zurück" className="ui-back-btn">
              <ChevronLeft className="w-5 h-5" />
            </button>,
            backTarget,
          )}
          {passwordRotation && !rotationHintDismissed && (
            <div role="status" className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-text flex items-start gap-2">
              <AlertTriangle className="w-4 h-4 mt-0.5 shrink-0 text-brand-danger" />
              <div className="flex-1">
                Bitte ändere dein Passwort bis {fmtRotationDeadline(passwordRotation.due_at)}. Danach musst du es bei der Anmeldung ändern, bevor du weitermachen kannst.{' '}
                <button
                  onClick={() => { setRotationHintDismissed(true); navigate('/profil') }}
                  className="underline font-medium hover:text-brand-danger"
                >
                  Jetzt ändern
                </button>
                <HowtoDetails summary="Warum?" className="mt-2">
                  {passwordRotation.comment || PASSWORD_ROTATION_REASON}
                </HowtoDetails>
              </div>
              <button
                onClick={() => setRotationHintDismissed(true)}
                aria-label="Hinweis schließen"
                className="text-brand-text-muted hover:text-brand-text shrink-0"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
          )}
          {passwordChangeRecommended && (
            <div className="mb-4 p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text flex items-start gap-2">
              <AlertTriangle className="w-4 h-4 mt-0.5 shrink-0 text-brand-info" />
              <div className="flex-1">
                Dein Passwort ist kürzer als die empfohlenen 12 Zeichen.{' '}
                <button
                  onClick={() => { dismissPasswordChangeHint(); navigate('/profil') }}
                  className="underline font-medium hover:text-brand-info"
                >
                  Jetzt ändern
                </button>
              </div>
              <button
                onClick={dismissPasswordChangeHint}
                aria-label="Hinweis schließen"
                className="text-brand-text-muted hover:text-brand-text shrink-0"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
          )}
          <HistoryBaseContext.Provider value={initialHistoryIdx}>
            {/* Seiten werden nachgeladen (React.lazy in App.tsx). Ein Fehler beim
                Laden zeigt einen Hinweis statt einer weißen App; der key setzt
                die Fehlergrenze beim Seitenwechsel zurück. Suspense steht bewusst
                außerhalb davon: eine bestehende Grenze lässt React während der
                Navigation (Transition) die alte Seite zeigen, bis die neue geladen
                ist. Eine je Pfad neue Grenze zeigte stattdessen jedes Mal „Laden…“
                und hielt die Seite danach 300 ms zurück (Reveal-Drosselung). */}
            <Suspense fallback={<p className="text-sm text-brand-text-muted">Laden…</p>}>
              <RouteErrorBoundary key={location.pathname}>
                <Outlet />
              </RouteErrorBoundary>
            </Suspense>
          </HistoryBaseContext.Provider>
        </main>
        </div>
        {matchdayNav && <BottomNav items={bottomItems} fallbackActive="mehr" />}
      </div>

      {showChangelog && <ChangelogModal onClose={() => setShowChangelog(false)} />}
      {takeAdminRole && (
        <AdminRoleDialog
          isOpen={!!adminRoleDialogOpen && !!user?.canAdmin && !impersonating}
          minutes={adminRoleMinutes ?? 720}
          onClose={() => closeAdminRoleDialog?.()}
          onSubmit={takeAdminRole}
        />
      )}
      {!showChangelog && <GameResultsModal items={gameResults.items} onClose={gameResults.dismiss} />}
      {/* Dienst-Einladung erst, wenn nichts anderes offen ist — nie zwei Sheets übereinander. */}
      {!showChangelog && gameResults.items.length === 0 && (
        <DutyNudgeModal items={dutyNudges.items} thanksEnabled={dutyNudges.thanksEnabled} onRespond={dutyNudges.respond} />
      )}
      {maintenanceToast && (
        <div
          role="alert"
          className="fixed bottom-4 left-1/2 -translate-x-1/2 z-50 max-w-md bg-brand-danger-light border border-brand-danger/30 text-brand-text text-sm rounded-lg shadow-lg px-4 py-3 flex items-start gap-2"
        >
          <AlertTriangle className="w-5 h-5 shrink-0 text-brand-danger" />
          <p>Wartungsmodus aktiv — Änderungen sind gerade nicht möglich. Bitte gleich noch einmal versuchen.</p>
        </div>
      )}
      </div>
    </div>
  )
}
