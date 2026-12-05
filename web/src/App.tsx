import { lazy, Suspense } from 'react'
import { BrowserRouter, Routes, Route, Navigate, useLocation, useParams } from 'react-router-dom'
import { AuthProvider, useAuth } from './contexts/AuthContext'
import { PersonContactProvider } from './contexts/PersonContactContext'
import { VersionProvider } from './contexts/VersionContext'
import { VaultProvider } from './contexts/VaultContext'
import LoginPage from './pages/LoginPage'
import AppShell from './components/AppShell'
import PasswordChangeModal from './components/profile/PasswordChangeModal'
import DashboardPage from './pages/DashboardPage'
import { LEGACY_ROUTES } from './lib/settingsAreas'
import LegacyRedirect from './components/LegacyRedirect'

// Seiten laden als eigene Chunks: der Kaltstart parst nur Anmeldung, Hülle
// und Startseite statt aller Seiten (Haupt-Chunk vorher 1,6 MB), und ein
// Release lädt nur die geänderten Chunks neu statt des ganzen Bundles.
const RegisterPage = lazy(() => import('./pages/RegisterPage'))
const RequestMembershipPage = lazy(() => import('./pages/RequestMembershipPage'))
const ForgotPasswordPage = lazy(() => import('./pages/ForgotPasswordPage'))
const ResetPasswordPage = lazy(() => import('./pages/ResetPasswordPage'))
const DatenschutzPage = lazy(() => import('./pages/DatenschutzPage'))
const MembersPage = lazy(() => import('./pages/MembersPage'))
const MemberDetailPage = lazy(() => import('./pages/MemberDetailPage'))
const ProfilePage = lazy(() => import('./pages/ProfilePage'))
const ChildProfilePage = lazy(() => import('./pages/ChildProfilePage'))
const DutyPage = lazy(() => import('./pages/DutyPage'))
const DienstRanglistePage = lazy(() => import('./pages/DienstRanglistePage'))
const DutyInstructionPage = lazy(() => import('./pages/DutyInstructionPage'))
const EinstellungenPage = lazy(() => import('./pages/EinstellungenPage'))
const EinstellungenBereichPage = lazy(() => import('./pages/EinstellungenBereichPage'))
const BeitragslaufPage = lazy(() => import('./pages/admin/BeitragslaufPage'))
const WartungsmodusPage = lazy(() => import('./pages/admin/WartungsmodusPage'))
const AuditLogPage = lazy(() => import('./pages/admin/AuditLogPage'))
const AdminUsersPage = lazy(() => import('./pages/AdminUsersPage'))
const KalenderPage = lazy(() => import('./pages/KalenderPage'))
const AdminKaderPage = lazy(() => import('./pages/AdminKaderPage'))
const UebungsgruppenPage = lazy(() => import('./pages/UebungsgruppenPage'))
const MitfahrgelegenheitenPage = lazy(() => import('./pages/MitfahrgelegenheitenPage'))
const DocumentsPage = lazy(() => import('./pages/DocumentsPage'))
const DocumentFileLinkPage = lazy(() => import('./pages/DocumentFileLinkPage'))
const FileViewerPage = lazy(() => import('./pages/FileViewerPage'))
const SepaMandatViewerPage = lazy(() => import('./pages/SepaMandatViewerPage'))
const TerminePage = lazy(() => import('./pages/TerminePage'))
const TermineDetailPage = lazy(() => import('./pages/TermineDetailPage'))
const ScoreboardPage = lazy(() => import('./pages/ScoreboardPage'))
const MeinTeamPage = lazy(() => import('./pages/MeinTeamPage'))
const ClubFunctionsPage = lazy(() => import('./pages/ClubFunctionsPage'))
const KinderschutzPage = lazy(() => import('./pages/KinderschutzPage'))
const SpielerAktePage = lazy(() => import('./pages/SpielerAktePage'))
const ChatPage = lazy(() => import('./pages/ChatPage'))
const MatchReportListPage = lazy(() => import('./pages/MatchReportListPage'))
const MatchReportFormPage = lazy(() => import('./pages/MatchReportFormPage'))
const MatchReportPendingListPage = lazy(() => import('./pages/MatchReportPendingListPage'))
const VideosPage = lazy(() => import('./pages/VideosPage'))
const StaffelnPage = lazy(() => import('./pages/StaffelnPage'))
const VideoDetailPage = lazy(() => import('./pages/VideoDetailPage'))
const TeamAnwesenheitPage = lazy(() => import('./pages/TeamAnwesenheitPage'))
const ProfilAnwesenheitPage = lazy(() => import('./pages/ProfilAnwesenheitPage'))
const ProfilTrainingstagebuchPage = lazy(() => import('./pages/ProfilTrainingstagebuchPage'))
const TeamTrainingstagebuchPage = lazy(() => import('./pages/TeamTrainingstagebuchPage'))

function PrivateRoute({ children }: { children: React.ReactNode }) {
  const { user, loading, logout, passwordRotation } = useAuth()
  const location = useLocation()
  if (loading) return <div className="flex items-center justify-center h-screen">Laden…</div>
  if (!user) {
    const next = location.pathname + location.search
    const target = next && next !== '/' ? `/login?next=${encodeURIComponent(next)}` : '/login'
    return <Navigate to={target} replace />
  }
  // Pflicht-Passwortwechsel (Rotation, Modus „force“): statt der App nur der
  // Dialog — der Server weist ohnehin alles außer dem Wechsel mit 403 ab.
  if (user.mustChangePassword) {
    return (
      <div className="min-h-screen bg-brand-surface-card">
        <PasswordChangeModal forced={{ comment: passwordRotation?.comment }} onClose={() => {}} logout={() => { logout() }} />
      </div>
    )
  }
  return <>{children}</>
}

// NavRoute öffnet eine Seite genau dann, wenn GET /api/me den zugehörigen
// Navigationseintrag liefert (policy.NavFor, aus den Rechte-Blöcken
// abgeleitet) — Route-Guard und Menü können nicht auseinanderlaufen, und das
// Frontend prüft keine Funktionsnamen (vereinsfunktionen-rechte).
export function NavRoute({ route, children }: { route: string; children: React.ReactNode }) {
  const { user, loading, navRoutes, rightsLoaded } = useAuth()
  if (loading || (user && rightsLoaded === false)) return <div className="flex items-center justify-center h-screen">Laden…</div>
  if (!user || !navRoutes.includes(route)) return <Navigate to="/" replace />
  return <>{children}</>
}

// CapRoute öffnet eine Seite, die keinen eigenen Menüeintrag hat, an einer
// Capability aus GET /api/me (Spielerakte: player_development_read).
export function CapRoute({ cap, children }: { cap: string; children: React.ReactNode }) {
  const { user, loading, hasCapability, rightsLoaded } = useAuth()
  if (loading || (user && rightsLoaded === false)) return <div className="flex items-center justify-center h-screen">Laden…</div>
  if (!user || !hasCapability(cap)) return <Navigate to="/" replace />
  return <>{children}</>
}

// Alte Detailseite der Spielerentwicklung → Reiter der Spielerakte.
function AkteRedirect() {
  const { memberId } = useParams()
  return <Navigate to={`/spieler/${memberId}?tab=entwicklung`} replace />
}

export default function App() {
  return (
    <AuthProvider>
      <VersionProvider>
        <PersonContactProvider>
          <VaultProvider>
          <BrowserRouter>
          <Suspense fallback={<div className="flex items-center justify-center h-screen">Laden…</div>}>
          <Routes>
            {/* Public */}
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/join" element={<RequestMembershipPage />} />
            <Route path="/passwort-vergessen" element={<ForgotPasswordPage />} />
            <Route path="/reset-password" element={<ResetPasswordPage />} />
            <Route path="/datenschutz" element={<DatenschutzPage />} />

            {/* Anzeigetafel eines Trainingsspiels: Vollbild ohne App-Hülle (trainingsspiel-scoreboard) */}
            <Route path="/termine/spiel/:id/tafel" element={<PrivateRoute><ScoreboardPage /></PrivateRoute>} />

            {/* Protected */}
            <Route path="/" element={<PrivateRoute><AppShell /></PrivateRoute>}>
              <Route index element={<DashboardPage />} />
              <Route path="mitglieder" element={<NavRoute route="/mitglieder"><MembersPage /></NavRoute>} />
              <Route path="mitglieder/:id" element={<NavRoute route="/mitglieder"><MemberDetailPage /></NavRoute>} />
              <Route path="profil" element={<ProfilePage />} />
              <Route path="profil/anwesenheit" element={<ProfilAnwesenheitPage />} />
              <Route path="profil/kind/:memberId" element={<ChildProfilePage />} />
              <Route path="anwesenheit" element={<NavRoute route="/anwesenheit"><TeamAnwesenheitPage /></NavRoute>} />
              <Route path="team/:id/anwesenheit" element={<NavRoute route="/anwesenheit"><TeamAnwesenheitPage /></NavRoute>} />
              <Route path="uebungsgruppe/:id/anwesenheit" element={<NavRoute route="/anwesenheit"><TeamAnwesenheitPage kind="group" /></NavRoute>} />
              {/* Eigenes Tagebuch: nur Spieler. Eltern erreichen die Tagebücher
                  ihrer Kinder über den Tab auf der Kind-Profilseite. */}
              <Route path="profil/trainingstagebuch" element={<NavRoute route="/profil/trainingstagebuch"><ProfilTrainingstagebuchPage /></NavRoute>} />
              <Route path="trainingstagebuch" element={<NavRoute route="/trainingstagebuch"><TeamTrainingstagebuchPage /></NavRoute>} />
              <Route path="team/:id/trainingstagebuch" element={<NavRoute route="/trainingstagebuch"><TeamTrainingstagebuchPage /></NavRoute>} />
              <Route path="dokumente" element={<DocumentsPage />} />
              <Route path="dokumente/datei/:fileId" element={<DocumentFileLinkPage />} />
              <Route path="dokumente/anzeigen/:fileId" element={<FileViewerPage />} />
              <Route path="dokumente/:folderId" element={<DocumentsPage />} />
              <Route path="mitglieder/:memberId/sepa-mandat/anzeigen" element={<NavRoute route="/mitglieder"><SepaMandatViewerPage /></NavRoute>} />
              <Route path="dienste" element={<DutyPage />} />
              <Route path="dienste/rangliste" element={<DienstRanglistePage />} />
              <Route path="dienste/anleitung/:typeId" element={
                <Suspense fallback={<p className="text-sm text-brand-text-muted">Lade Anleitung…</p>}>
                  <DutyInstructionPage />
                </Suspense>
              } />
              <Route path="mitfahrgelegenheiten" element={<MitfahrgelegenheitenPage />} />
              <Route path="anfragen" element={<NavRoute route="/nutzer"><AdminUsersPage /></NavRoute>} />
              <Route path="einstellungen" element={<NavRoute route="/einstellungen"><EinstellungenPage /></NavRoute>} />
              <Route path="einstellungen/verein" element={<NavRoute route="/einstellungen/verein"><EinstellungenBereichPage key="verein" area="verein" /></NavRoute>} />
              <Route path="einstellungen/mitglieder" element={<NavRoute route="/einstellungen/mitglieder"><EinstellungenBereichPage key="mitglieder" area="mitglieder" /></NavRoute>} />
              <Route path="einstellungen/funktionen" element={<NavRoute route="/einstellungen/funktionen"><ClubFunctionsPage /></NavRoute>} />
              <Route path="einstellungen/dienste" element={<NavRoute route="/einstellungen/dienste"><EinstellungenBereichPage key="dienste" area="dienste" /></NavRoute>} />
              <Route path="einstellungen/finanzen" element={<NavRoute route="/einstellungen/finanzen"><EinstellungenBereichPage key="finanzen" area="finanzen" /></NavRoute>} />
              <Route path="einstellungen/spielerentwicklung" element={<NavRoute route="/einstellungen/spielerentwicklung"><EinstellungenBereichPage key="spielerentwicklung" area="spielerentwicklung" /></NavRoute>} />
              <Route path="system/wartung" element={<NavRoute route="/system/wartung"><WartungsmodusPage /></NavRoute>} />
              <Route path="system/protokoll" element={<NavRoute route="/system/protokoll"><AuditLogPage /></NavRoute>} />
              <Route path="beitragslauf" element={<NavRoute route="/beitragslauf"><BeitragslaufPage /></NavRoute>} />
              <Route path="kader" element={<NavRoute route="/kader"><AdminKaderPage /></NavRoute>} />
              <Route path="uebungsgruppen" element={<NavRoute route="/uebungsgruppen"><UebungsgruppenPage /></NavRoute>} />
              <Route path="nutzer" element={<NavRoute route="/nutzer"><AdminUsersPage /></NavRoute>} />
              <Route path="kalender" element={<KalenderPage />} />
              <Route path="termine" element={<TerminePage />} />
              <Route path="termine/:type/:id" element={<TermineDetailPage />} />
              <Route path="mein-team" element={<MeinTeamPage />} />
              <Route path="chat" element={<ChatPage />} />
              <Route path="spielberichte" element={<MatchReportListPage />} />
              <Route path="spielberichte/pruefen" element={<NavRoute route="/spielberichte/pruefen"><MatchReportPendingListPage /></NavRoute>} />
              <Route path="spielberichte/:id" element={<MatchReportFormPage />} />
              <Route path="videos" element={<VideosPage />} />
              <Route path="staffeln" element={<StaffelnPage />} />
              <Route path="videos/:id" element={<VideoDetailPage />} />
              <Route path="trainings" element={<Navigate to="/termine" replace />} />
              <Route path="trainings/:id" element={<Navigate to="/termine" replace />} />
              <Route path="kinderschutz" element={<NavRoute route="/kinderschutz"><KinderschutzPage /></NavRoute>} />
              <Route path="spielerentwicklung/spieler/:memberId" element={<AkteRedirect />} />
              {Object.entries(LEGACY_ROUTES).map(([from, to]) => (
                <Route key={from} path={from.slice(1)} element={<LegacyRedirect to={to} />} />
              ))}
              <Route path="spieler/:memberId" element={<CapRoute cap="player_development_read"><SpielerAktePage /></CapRoute>} />
            </Route>

            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
          </Suspense>
        </BrowserRouter>
          </VaultProvider>
        </PersonContactProvider>
      </VersionProvider>
    </AuthProvider>
  )
}
