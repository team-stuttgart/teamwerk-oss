import { useEffect, useState } from 'react'
import { api } from '../lib/api'
import { useAuth } from '../contexts/AuthContext'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import ProfileAccountTab from '../components/profile/ProfileAccountTab'
import ProfileProfilTab from '../components/profile/ProfileProfilTab'
import ProfileMemberTab from '../components/profile/ProfileMemberTab'
import ProfileChildProtectionCard from '../components/profile/ProfileChildProtectionCard'
import ProfileBankTab from '../components/profile/ProfileBankTab'
import ProfileMiscTab from '../components/profile/ProfileMiscTab'
import ProfileKalenderTab from '../components/profile/ProfileKalenderTab'
import ProfileDatenschutzTab from '../components/profile/ProfileDatenschutzTab'
import { ProfilAnwesenheitContent } from './ProfilAnwesenheitPage'
import { ProfilTrainingstagebuchContent } from './ProfilTrainingstagebuchPage'
import { PAGE_HEADER_TABS, TAB, TAB_ACTIVE, TAB_BAR, TAB_INACTIVE } from '../lib/buttonStyles'
import { PAGE_TITLE } from '../lib/typography'
import { useClubFunctions } from '../hooks/useClubFunctions'
import { useUiVariant } from '../lib/uiVariant'

export interface Member {
  id: number; first_name: string; last_name: string
  date_of_birth: string; pass_number: string; handball_360_id?: string
  jersey_number?: number; positions?: string[]; status: string
  street?: string; zip?: string; city?: string
  iban?: string
  account_holder?: string
  club_functions?: string[]
  photo_url?: string
  photo_visible?: boolean
  phones_visible?: boolean
  address_visible?: boolean
  email_visible?: boolean
  cross_team_visible?: boolean
  chat_visible?: boolean
  dsgvo_verarbeitung?: boolean
  dsgvo_verarbeitung_date?: string
  dsgvo_weitergabe?: boolean
  dsgvo_weitergabe_date?: string
  foto_veroeffentlichung?: boolean
  foto_veroeffentlichung_date?: string
  has_bank_data?: boolean
  sepa_mandat?: boolean
  sepa_mandat_date?: string
}

export interface Parent {
  id: number; name: string; email: string
}

export interface Phone {
  id: number; label: string; number: string; sort_order: number
}

export interface Visibility {
  phones_visible: boolean; address_visible: boolean; photo_visible: boolean; email_visible: boolean; whatsapp_visible: boolean
}

export interface ChangeDraft {
  id: number
  field_name: string
  old_value: { iban?: string; account_holder?: string; [k: string]: string | number | undefined } | null
  new_value: { iban?: string; account_holder?: string; [k: string]: string | number | undefined } | null
  created_at: string
}

type TabName = 'account' | 'profile' | 'member' | 'banking' | 'anwesenheit' | 'tagebuch' | 'kalender' | 'datenschutz' | 'misc'

export default function ProfilePage() {
  const { user, logout } = useAuth()
  const matchday = useUiVariant() === 'matchday'
  const [activeTab, setActiveTab] = useState<TabName>(() => {
    const saved = localStorage.getItem('profileTab')
    return (saved as TabName) || 'account'
  })

  const [ownMember, setOwnMember] = useState<Member | null>(null)
  const [children, setChildren] = useState<Member[]>([])
  const [parents, setParents] = useState<Parent[]>([])
  const [recoveryEmail, setRecoveryEmail] = useState('')
  const [draftRefreshKey, setDraftRefreshKey] = useState(0)

  useEffect(() => {
    localStorage.setItem('profileTab', activeTab)
  }, [activeTab])

  const loadProfile = () => {
    api.get('/profile/me').then(r => {
      setOwnMember(r.data?.own_member ?? null)
      setChildren(r.data?.children ?? [])
      setParents(r.data?.parents ?? [])
      setRecoveryEmail(r.data?.recovery_email ?? '')
    })
  }

  useEffect(() => { loadProfile() }, [])

  useLiveUpdates((event) => { if (event === 'members') loadProfile() })

  const clubFunctions = useClubFunctions()
  const hasPlayerFunction = (m: { club_functions?: string[] } | null | undefined) =>
    clubFunctions.isPlayer(m?.club_functions)

  const showMemberTabs = ownMember !== null
  // Anwesenheit im eigenen /profil NUR für die eigene Spieler-Mitgliedschaft.
  // Die Anwesenheit verlinkter Spieler-Kinder liegt auf deren Kind-Seite
  // (/profil/kind/:memberId), nicht mehr aggregiert im Eltern-Profil.
  const showAttendanceTab = hasPlayerFunction(ownMember)

  const handleDraftWithdrawn = () => {
    setDraftRefreshKey(k => k + 1)
  }

  const tabs: TabName[] = [
    'account',
    'profile',
    ...(showMemberTabs ? (['member', 'banking'] as TabName[]) : []),
    ...(showAttendanceTab ? (['anwesenheit', 'tagebuch'] as TabName[]) : []),
    'kalender',
    ...(showMemberTabs ? (['datenschutz'] as TabName[]) : []),
    'misc',
  ]

  const labels: Record<TabName, string> = {
    account: 'Konto',
    profile: 'Kontakt',
    member: 'Mitgliedsdaten',
    banking: 'Bankdaten',
    anwesenheit: 'Anwesenheit',
    tagebuch: 'Trainingstagebuch',
    kalender: 'Kalender-Abo',
    datenschutz: 'Datenschutz',
    misc: 'Sonstiges',
  }

  return (
    <div>
      {/* Kopfzeile samt Tab-Leiste bleibt stehen, nur der Tab-Inhalt scrollt. */}
      <div className={`${PAGE_HEADER_TABS} mb-4`}>
        <div className="max-w-4xl">
          <h1 className={`${PAGE_TITLE} mb-3`}>Mein Profil</h1>

          {/* Tab Navigation; ihr Unterstrich ist die Trennlinie der Kopfzeile. */}
          <div className={TAB_BAR}>
            {tabs.map(tab => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={`${TAB} ${activeTab === tab ? TAB_ACTIVE : TAB_INACTIVE}`}
              >
                {labels[tab]}
              </button>
            ))}
          </div>
        </div>
      </div>

      <div className="max-w-4xl">
      {/* Nur Variante matchday: Kopf mit Initialen-Kreis und Namen (klassisch ohne diesen Block). */}
      {matchday && ownMember && (
        <div className="ui-profile-head">
          <span className="ui-avatar">{`${ownMember.first_name[0] ?? ''}${ownMember.last_name[0] ?? ''}`}</span>
          <span className="ui-profile-name">{`${ownMember.first_name} ${ownMember.last_name}`}</span>
        </div>
      )}
      {/* Tab Content */}
      {activeTab === 'account' && <ProfileAccountTab user={user} logout={logout} recoveryEmail={recoveryEmail} />}
      {activeTab === 'profile' && (
        <ProfileProfilTab
          children={children}
          parents={parents}
          ownMember={ownMember}
          draftRefreshKey={draftRefreshKey}
        />
      )}
      {showMemberTabs && activeTab === 'member' && (
        <>
          <ProfileMemberTab ownMember={ownMember} children={children} parents={parents} onDraftWithdrawn={handleDraftWithdrawn} />
          <ProfileChildProtectionCard />
        </>
      )}
      {showMemberTabs && activeTab === 'banking' && (
        <ProfileBankTab ownMember={ownMember} />
      )}
      {showAttendanceTab && activeTab === 'anwesenheit' && ownMember && (
        <ProfilAnwesenheitContent forcedMemberId={ownMember.id} />
      )}
      {showAttendanceTab && activeTab === 'tagebuch' && ownMember && (
        <ProfilTrainingstagebuchContent />
      )}
      {activeTab === 'kalender' && <ProfileKalenderTab />}
      {showMemberTabs && activeTab === 'datenschutz' && ownMember && (
        <ProfileDatenschutzTab ownMember={ownMember} onUpdated={loadProfile} />
      )}
      {activeTab === 'misc' && <ProfileMiscTab />}
      </div>
    </div>
  )
}
