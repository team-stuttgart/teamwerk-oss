import { createContext, useContext, useState, useEffect, useRef, useCallback, ReactNode } from 'react'
import axios from 'axios'
import { api, setAccessToken, setPasswordChangeRequiredHandler, setAdminRoleRequiredHandler, refreshAccessToken } from '../lib/api'

// mustChangePassword: Pflicht-Passwortwechsel (Rotation, Modus „force“) aus dem
// Token-Claim pw_change_required. Optional, damit Test-Mocks ohne auskommen.
// clubFunctions sind Daten (Anzeige), nie eine Rechteprüfung; isPlayer und
// hasTeamFunction kommen aus den Eigenschaften der Funktionen (Claims fx, tf).
// canAdmin/adminUntil: Admin-Rolle auf Zeit (Change admin-rolle-auf-zeit).
// canAdmin = Konto darf die Rolle annehmen (Claim can_admin), adminUntil =
// Endzeit der angenommenen Rolle in ms (Claim adm), sonst null. role ist die
// aktive Rolle: „admin“ nur, solange sie angenommen ist.
interface User {
  id: number; email: string; role: string; clubFunctions: string[]; isParent: boolean; mustChangePassword?: boolean
  isPlayer?: boolean; hasTeamFunction?: boolean
  canAdmin?: boolean; adminUntil?: number | null
}

// Rechte-Claims (vereinsfunktionen-rechte): fk Funktionsschlüssel, fx
// Eigenschaften, tf Stufen je mannschaftsgebundener Funktion.
interface TokenPayload {
  uid: number; email: string; role: string; is_parent?: boolean; pw_change_required?: boolean
  fk?: string[]; fx?: string[]; tf?: Record<string, unknown>
  can_admin?: boolean; adm?: number
}

function userFromToken(payload: TokenPayload): User {
  return {
    id: payload.uid,
    email: payload.email,
    role: payload.role,
    clubFunctions: payload.fk ?? [],
    isPlayer: payload.fx?.includes('player') ?? false,
    hasTeamFunction: Object.keys(payload.tf ?? {}).length > 0,
    isParent: payload.is_parent ?? false,
    mustChangePassword: payload.pw_change_required === true,
    canAdmin: payload.can_admin === true,
    adminUntil: payload.role === 'admin' && payload.adm ? payload.adm * 1000 : null,
  }
}

function userFromAccessToken(token: string): User {
  return userFromToken(JSON.parse(atob(token.split('.')[1])))
}
interface Impersonating { userId: number; name: string }
type MapsProvider = 'auto' | 'google' | 'apple'
// Anstehende Passwort-Rotation aus GET /api/me (ab Fälligkeit gesetzt).
interface PasswordRotation { warn_from: string; due_at: string; comment?: string }
interface AuthCtx {
  user: User | null
  loading: boolean
  impersonating: Impersonating | null
  mapsProvider: MapsProvider
  setMapsProvider: (p: MapsProvider) => void
  // Server-computed permissions from GET /api/me. Pages MUST derive feature/button
  // visibility from `capabilities` (or per-item `can.*`), never from user.role/clubFunctions.
  capabilities: string[]
  hasCapability: (cap: string) => boolean
  navRoutes: string[]
  // false, solange GET /api/me für den aktuellen Nutzer noch lädt — Route-Guards
  // warten darauf, statt mit leeren navRoutes umzuleiten. Optional, damit
  // Test-Mocks des Kontexts ohne auskommen (fehlt = geladen).
  rightsLoaded?: boolean
  // Sanfter Hinweis: true, wenn das beim Login verwendete Passwort kürzer als die
  // aktuelle Mindestlänge ist (kein Zwangs-Reset). Nur im Speicher, kein Persist.
  passwordChangeRecommended: boolean
  dismissPasswordChangeHint: () => void
  // Passwort-Rotation ab Beginn der Vorwarnung (warn_from); ab due_at
  // Pflichtwechsel. Optional, damit Test-Mocks des Kontexts ohne auskommen.
  passwordRotation?: PasswordRotation | null
  // Gleicht die Sitzung nach einer neu ausgelösten oder umgestellten Rotation
  // ab (SSE „password-rotation“): neues Token (Pflichtwechsel-Flag) und Hinweis.
  syncPasswordRotation?: () => Promise<void>
  // Gleicht Token und Rechte nach einer Änderung an Vereinsfunktionen ab (SSE
  // „permissions-changed“): neues Token, dann Capabilities und Navigation aus
  // GET /api/me. Optional, damit Test-Mocks des Kontexts ohne auskommen.
  syncPermissions?: () => Promise<void>
  // Setzt den Idle-Timer zurück, ohne eines der IDLE_EVENTS zu erfordern —
  // für Aktivität, die keine Maus-/Tastatur-Events auslöst (Video-Wiedergabe).
  keepAlive: () => void
  login: (email: string, password: string) => Promise<void>
  logout: () => Promise<void>
  startImpersonation: (userId: number, name: string) => Promise<void>
  stopImpersonation: () => Promise<void>
  // Admin-Rolle auf Zeit: annehmen (Passwort), verlassen, und der Dialog zum
  // Annehmen (auch von einer Admin-Route mit 403 admin_role_required
  // geöffnet). Optional, damit Test-Mocks des Kontexts ohne auskommen.
  takeAdminRole?: (password: string) => Promise<void>
  leaveAdminRole?: () => Promise<void>
  adminRoleDialogOpen?: boolean
  // Dauer einer angenommenen Admin-Rolle in Minuten (GET /api/me admin_role.minutes).
  adminRoleMinutes?: number
  openAdminRoleDialog?: () => void
  closeAdminRoleDialog?: () => void
}

export type { MapsProvider, User, AuthCtx, PasswordRotation }


const WARN_MS = 25 * 60 * 1000
const LOGOUT_MS = 30 * 60 * 1000
const COUNTDOWN_SECS = 5 * 60
const IDLE_EVENTS = ['mousemove', 'keydown', 'click', 'touchstart', 'scroll'] as const

// eslint-disable-next-line react-refresh/only-export-components -- Context-Export neben Provider; betrifft nur Dev-HMR
export const AuthContext = createContext<AuthCtx | null>(null)

function fmtCountdown(s: number): string {
  const m = Math.floor(s / 60)
  const sec = s % 60
  return `${m}:${sec.toString().padStart(2, '0')}`
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)
  const [impersonating, setImpersonating] = useState<Impersonating | null>(null)
  const [showWarning, setShowWarning] = useState(false)
  const [countdown, setCountdown] = useState(COUNTDOWN_SECS)
  const [mapsProvider, setMapsProvider] = useState<MapsProvider>('auto')
  const [capabilities, setCapabilities] = useState<string[]>([])
  const [navRoutes, setNavRoutes] = useState<string[]>([])
  const [rightsLoaded, setRightsLoaded] = useState(false)
  const [passwordChangeRecommended, setPasswordChangeRecommended] = useState(false)
  const [passwordRotation, setPasswordRotation] = useState<PasswordRotation | null>(null)
  const [adminRoleDialogOpen, setAdminRoleDialogOpen] = useState(false)
  const [adminRoleMinutes, setAdminRoleMinutes] = useState(720)

  // Nach SSE „password-rotation“: Token erneuern, damit ein Pflichtwechsel
  // sofort greift (sonst erst beim nächsten Refresh, bis zu 15 Minuten), und
  // den Hinweis neu laden. Scheitert der Refresh (Modus „sofort“: Frist
  // abgelaufen), geht es zur Anmeldung, die den Grund nennt. Beim „Testen als“
  // nur den Hinweis laden — ein Refresh holte das Token des Admins zurück.
  async function syncPermissions() {
    // Bei „Testen als“ gehört das Refresh-Cookie dem Admin — ein Refresh
    // beendete die Impersonation. Die Rechte gelten dann ab dem nächsten Token.
    if (impersonating) return
    try {
      const token = await refreshAccessToken()
      setUser(userFromToken(JSON.parse(atob(token.split('.')[1]))))
    } catch {
      return
    }
    try {
      const r = await api.get('/me')
      setCapabilities(r.data?.capabilities ?? [])
      setNavRoutes((r.data?.nav ?? []).map((n: { route: string }) => n.route))
    } catch {
      // Der nächste Ladevorgang holt sie.
    }
  }

  async function syncPasswordRotation() {
    if (!impersonating) {
      try {
        const token = await refreshAccessToken()
        setUser(userFromToken(JSON.parse(atob(token.split('.')[1]))))
      } catch {
        setAccessToken(null)
        window.location.href = '/login'
        return
      }
    }
    try {
      const r = await api.get('/me')
      setPasswordRotation(r.data?.password_rotation ?? null)
    } catch {
      // Pflichtwechsel: /me bleibt erlaubt; sonst greift der nächste Ladevorgang.
    }
  }

  // Admin-Route ohne angenommene Admin-Rolle: Passwortabfrage anbieten.
  useEffect(() => {
    setAdminRoleRequiredHandler(() => setAdminRoleDialogOpen(true))
    return () => setAdminRoleRequiredHandler(null)
  }, [])

  async function takeAdminRole(password: string) {
    const res = await api.post('/auth/admin-role', { password })
    const token: string = res.data.access_token
    setAccessToken(token)
    setUser(userFromAccessToken(token))
    setAdminRoleDialogOpen(false)
  }

  async function leaveAdminRole() {
    const res = await api.delete('/auth/admin-role')
    const token: string = res.data.access_token
    setAccessToken(token)
    setUser(userFromAccessToken(token))
  }

  // Ablauf der Admin-Rolle: zur Endzeit ein neues Token holen — der Server
  // stellt dann role=standard aus, Navigation und Capabilities folgen über
  // den /me-Abgleich unten.
  const adminUntil = user?.adminUntil ?? null
  useEffect(() => {
    if (!adminUntil || impersonating) return
    const ms = Math.max(0, adminUntil - Date.now()) + 1000
    const t = setTimeout(() => {
      refreshAccessToken()
        .then(token => setUser(userFromAccessToken(token)))
        .catch(() => {})
    }, ms)
    return () => clearTimeout(t)
  }, [adminUntil, impersonating])

  // Ein während der Sitzung erneuertes Token kann den Pflichtwechsel verlangen;
  // der Server antwortet dann mit 403 password_change_required.
  useEffect(() => {
    setPasswordChangeRequiredHandler(() => {
      setUser(u => (u && !u.mustChangePassword ? { ...u, mustChangePassword: true } : u))
    })
    return () => setPasswordChangeRequiredHandler(null)
  }, [])

  async function loadMapsProvider() {
    try {
      const res = await api.get('/profile/me')
      const p = res.data.maps_provider
      if (p === 'google' || p === 'apple' || p === 'auto') setMapsProvider(p)
    } catch {
      // keep default 'auto'
    }
  }

  const warnTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const logoutTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const countdownInterval = useRef<ReturnType<typeof setInterval> | null>(null)

  function clearTimers() {
    if (warnTimer.current) { clearTimeout(warnTimer.current); warnTimer.current = null }
    if (logoutTimer.current) { clearTimeout(logoutTimer.current); logoutTimer.current = null }
    if (countdownInterval.current) { clearInterval(countdownInterval.current); countdownInterval.current = null }
  }

  async function logout() {
    clearTimers()
    setShowWarning(false)
    await axios.post('/api/auth/logout', {}, { withCredentials: true })
    setAccessToken(null)
    setUser(null)
    setPasswordChangeRecommended(false)
  }

  function resetTimer() {
    clearTimers()
    setShowWarning(false)
    setCountdown(COUNTDOWN_SECS)

    warnTimer.current = setTimeout(() => {
      setShowWarning(true)
      setCountdown(COUNTDOWN_SECS)
      countdownInterval.current = setInterval(() => {
        setCountdown(c => Math.max(0, c - 1))
      }, 1000)
    }, WARN_MS)

    logoutTimer.current = setTimeout(logout, LOGOUT_MS)
  }

  // Für Aktivität ohne Maus-/Tastatur-Events (z. B. laufende Video-Wiedergabe) —
  // no-op, solange niemand eingeloggt ist, statt versehentlich Timer aufzuziehen.
  // useCallback hält die Identität über Renders stabil (sonst würde sie z. B. den
  // Video-Player-Effekt, der sie als Dependency führt, unnötig neu triggern).
  const keepAlive = useCallback(() => {
    if (user) resetTimer()
    // eslint-disable-next-line react-hooks/exhaustive-deps -- resetTimer ist eine stabile Closure über Refs/Setter, keine Dependency nötig
  }, [user])

  const bootstrapped = useRef(false)
  useEffect(() => {
    // StrictMode (Dev) ruft Effects doppelt auf. Ohne Gate würden zwei
    // parallele /auth/refresh laufen — der zweite trifft auf einen bereits
    // rotierten Token → 401 → setUser(null) gewinnt → Endlos-Login-Loop.
    if (bootstrapped.current) return
    bootstrapped.current = true
    axios.post('/api/auth/refresh', {}, { withCredentials: true })
      .then(res => {
        const token: string = res.data.access_token
        setAccessToken(token)
        const payload = JSON.parse(atob(token.split('.')[1]))
        setUser(userFromToken(payload))
        loadMapsProvider()
      })
      .catch(() => setUser(null))
      .finally(() => setLoading(false))
  }, [])

  // Start idle timer only when logged in; clean up on logout or unmount
  useEffect(() => {
    if (!user) {
      clearTimers()
      // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
      setShowWarning(false)
      return
    }

    IDLE_EVENTS.forEach(e => window.addEventListener(e, resetTimer))
    resetTimer()

    return () => {
      IDLE_EVENTS.forEach(e => window.removeEventListener(e, resetTimer))
      clearTimers()
    }
  }, [user]) // eslint-disable-line react-hooks/exhaustive-deps

  // Server-computed capabilities + nav routes. Recomputed whenever the user changes
  // (login, refresh, impersonation), so role changes take effect after the next refresh.
  useEffect(() => {
    if (!user) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
      setCapabilities([])
      setNavRoutes([])
      setPasswordRotation(null)
      setRightsLoaded(false)
      return
    }
    setRightsLoaded(false)
    api.get('/me')
      .then(r => {
        setCapabilities(r.data?.capabilities ?? [])
        setNavRoutes((r.data?.nav ?? []).map((n: { route: string }) => n.route))
        setPasswordRotation(r.data?.password_rotation ?? null)
        if (r.data?.admin_role?.minutes) setAdminRoleMinutes(r.data.admin_role.minutes)
      })
      .catch(() => {})
      .finally(() => setRightsLoaded(true))
    // role: Annehmen/Verlassen der Admin-Rolle ändert Navigation und Capabilities.
  }, [user?.id, user?.role]) // eslint-disable-line react-hooks/exhaustive-deps

  async function login(email: string, password: string) {
    // Umschließende Whitespaces (Autofill/Copy-Paste) abschneiden — Backend trimmt ebenso.
    const res = await axios.post('/api/auth/login', { email: email.trim(), password: password.trim() }, { withCredentials: true })
    const token: string = res.data.access_token
    setAccessToken(token)
    setPasswordChangeRecommended(res.data.password_change_recommended === true)
    const payload = JSON.parse(atob(token.split('.')[1]))
    setUser(userFromToken(payload))
    loadMapsProvider()
  }

  async function startImpersonation(userId: number, name: string) {
    const res = await api.post(`/impersonate/${userId}`)
    const token: string = res.data.access_token
    setAccessToken(token)
    const payload = JSON.parse(atob(token.split('.')[1]))
    setUser(userFromToken(payload))
    setImpersonating({ userId, name })
    loadMapsProvider()
  }

  async function stopImpersonation() {
    const res = await axios.post('/api/auth/refresh', {}, { withCredentials: true })
    const token: string = res.data.access_token
    setAccessToken(token)
    const payload = JSON.parse(atob(token.split('.')[1]))
    setUser(userFromToken(payload))
    setImpersonating(null)
    loadMapsProvider()
  }

  return (
    <AuthContext.Provider value={{ user, loading, impersonating, mapsProvider, setMapsProvider, capabilities, hasCapability: (cap: string) => capabilities.includes(cap), navRoutes, rightsLoaded, passwordChangeRecommended, dismissPasswordChangeHint: () => setPasswordChangeRecommended(false), passwordRotation, syncPasswordRotation, syncPermissions, keepAlive, login, logout, startImpersonation, stopImpersonation, takeAdminRole, leaveAdminRole, adminRoleDialogOpen, adminRoleMinutes, openAdminRoleDialog: () => setAdminRoleDialogOpen(true), closeAdminRoleDialog: () => setAdminRoleDialogOpen(false) }}>
      {children}
      {showWarning && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
          <div className="bg-white rounded-xl shadow-2xl p-6 max-w-sm w-full mx-4">
            <h2 className="text-lg font-bold text-gray-900 mb-2">Sitzung läuft ab</h2>
            <p className="text-gray-600 mb-1">Sie werden automatisch abgemeldet.</p>
            <p className="text-4xl font-mono font-bold text-center my-4">{fmtCountdown(countdown)}</p>
            <div className="flex gap-3 mt-4">
              <button
                onClick={resetTimer}
                className="flex-1 bg-brand-accent hover:bg-black hover:text-white text-black font-semibold py-2.5 px-4 rounded-lg transition-colors"
              >
                Angemeldet bleiben
              </button>
              <button
                onClick={logout}
                className="flex-1 bg-gray-100 hover:bg-gray-200 text-gray-700 font-semibold py-2.5 px-4 rounded-lg transition-colors"
              >
                Jetzt abmelden
              </button>
            </div>
          </div>
        </div>
      )}
    </AuthContext.Provider>
  )
}

// eslint-disable-next-line react-refresh/only-export-components -- Hook-Export neben Provider; betrifft nur Dev-HMR
export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be inside AuthProvider')
  return ctx
}

// Für Provider, die auch ohne AuthProvider laufen (Tests, isolierte Seiten):
// null statt Fehler.
// eslint-disable-next-line react-refresh/only-export-components
export function useOptionalAuth() {
  return useContext(AuthContext)
}
