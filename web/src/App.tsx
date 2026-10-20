import { lazy, Suspense } from 'react'
import { BrowserRouter, Routes, Route, Navigate, useLocation } from 'react-router-dom'
import { AuthProvider, useAuth } from './contexts/AuthContext'
import { PersonContactProvider } from './contexts/PersonContactContext'
import { VersionProvider } from './contexts/VersionContext'
import { VaultProvider } from './contexts/VaultContext'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import RequestMembershipPage from './pages/RequestMembershipPage'
import ForgotPasswordPage from './pages/ForgotPasswordPage'
import ResetPasswordPage from './pages/ResetPasswordPage'
import DatenschutzPage from './pages/DatenschutzPage'
import AppShell from './components/AppShell'
import PasswordChangeModal from './components/profile/PasswordChangeModal'
import DashboardPage from './pages/DashboardPage'
import MembersPage from './pages/MembersPage'
import MemberDetailPage from './pages/MemberDetailPage'
import ProfilePage from './pages/ProfilePage'
import ChildProfilePage from './pages/ChildProfilePage'
import DutyPage from './pages/DutyPage'
import DienstRanglistePage from './pages/DienstRanglistePage'
const DutyInstructionPage = lazy(() => import('./pages/DutyInstructionPage'))
import AdminSettingsPage from './pages/AdminSettingsPage'
import BeitragslaufPage from './pages/admin/BeitragslaufPage'
import TresorPage from './pages/admin/TresorPage'
import WartungsmodusPage from './pages/admin/WartungsmodusPage'
import AuditLogPage from './pages/admin/AuditLogPage'
import AdminUsersPage from './pages/AdminUsersPage'
import AdminDutyTypesPage from './pages/AdminDutyTypesPage'
import KalenderPage from './pages/KalenderPage'
import AdminDutyTemplatesPage from './pages/AdminDutyTemplatesPage'
import AdminKaderPage from './pages/AdminKaderPage'
import UebungsgruppenPage from './pages/UebungsgruppenPage'
import MitfahrgelegenheitenPage from './pages/MitfahrgelegenheitenPage'
import DocumentsPage from './pages/DocumentsPage'
import DocumentFileLinkPage from './pages/DocumentFileLinkPage'
import FileViewerPage from './pages/FileViewerPage'
import SepaMandatViewerPage from './pages/SepaMandatViewerPage'
import TerminePage from './pages/TerminePage'
import TermineDetailPage from './pages/TermineDetailPage'
import ScoreboardPage from './pages/ScoreboardPage'
import MeinTeamPage from './pages/MeinTeamPage'
import AdminVenuesPage from './pages/AdminVenuesPage'
import ClubFunctionsPage from './pages/ClubFunctionsPage'
import ChatPage from './pages/ChatPage'
import MatchReportListPage from './pages/MatchReportListPage'
import MatchReportFormPage from './pages/MatchReportFormPage'
import MatchReportPendingListPage from './pages/MatchReportPendingListPage'
import VideosPage from './pages/VideosPage'
import StaffelnPage from './pages/StaffelnPage'
import VideoDetailPage from './pages/VideoDetailPage'
import TeamAnwesenheitPage from './pages/TeamAnwesenheitPage'
import ProfilAnwesenheitPage from './pages/ProfilAnwesenheitPage'
import ProfilTrainingstagebuchPage from './pages/ProfilTrainingstagebuchPage'
import TeamTrainingstagebuchPage from './pages/TeamTrainingstagebuchPage'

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


export default function App() {
  return (
    <AuthProvider>
      <VersionProvider>
        <PersonContactProvider>
          <VaultProvider>
          <BrowserRouter>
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
              <Route path="einstellungen" element={<NavRoute route="/einstellungen"><AdminSettingsPage /></NavRoute>} />
              <Route path="beitragslauf" element={<NavRoute route="/beitragslauf"><BeitragslaufPage /></NavRoute>} />
              <Route path="tresor" element={<NavRoute route="/tresor"><TresorPage /></NavRoute>} />
              <Route path="kader" element={<NavRoute route="/kader"><AdminKaderPage /></NavRoute>} />
              <Route path="uebungsgruppen" element={<NavRoute route="/uebungsgruppen"><UebungsgruppenPage /></NavRoute>} />
              <Route path="nutzer" element={<NavRoute route="/nutzer"><AdminUsersPage /></NavRoute>} />
              <Route path="diensttypen" element={<NavRoute route="/diensttypen"><AdminDutyTypesPage /></NavRoute>} />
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
              <Route path="dienstplan-vorlagen" element={<NavRoute route="/dienstplan-vorlagen"><AdminDutyTemplatesPage /></NavRoute>} />
              <Route path="veranstaltungsorte" element={<NavRoute route="/veranstaltungsorte"><AdminVenuesPage /></NavRoute>} />
              <Route path="vereinsfunktionen" element={<NavRoute route="/vereinsfunktionen"><ClubFunctionsPage /></NavRoute>} />
              <Route path="wartung" element={<NavRoute route="/wartung"><WartungsmodusPage /></NavRoute>} />
              <Route path="protokoll" element={<NavRoute route="/protokoll"><AuditLogPage /></NavRoute>} />
            </Route>

            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </BrowserRouter>
          </VaultProvider>
        </PersonContactProvider>
      </VersionProvider>
    </AuthProvider>
  )
}
