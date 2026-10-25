import { useEffect, useState } from 'react'
import { CheckCircle, Mail } from 'lucide-react'
import { api } from '../../lib/api'
import { errorData, errorStatus } from '../../lib/errors'
import { isLikelyNameMatch } from '../../lib/nameMatch'
import SearchableSelect from '../SearchableSelect'
import { BTN_PRIMARY, CARD, LABEL } from '../../lib/buttonStyles'
import { SECTION_TITLE } from '../../lib/typography'

interface WelcomeRecipient {
  user_id: number
  name: string
  email: string
  relation: 'member' | 'parent'
}

interface User {
  id: number
  first_name: string
  last_name: string
  email: string
}

interface PendingInvitation {
  id: number
  email: string
  member_id?: number | null
}

interface Props {
  isNew: boolean
  memberId?: number
  memberName: { first_name: string; last_name: string }
  users: User[]
  invitations: PendingInvitation[]
  currentUserId: number | null
  welcomeEmailSentAt: string | null
  onWelcomeEmailSent: (sentAt: string) => void
  onLinkUser: (userId: number | null) => Promise<void>
  onLinkInvitation: (invitationId: number | null) => Promise<void>
  saving: boolean
  saved: boolean
  error: string
}

function formatSentAt(iso: string) {
  const d = new Date(iso)
  return d.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

export default function MemberAdminTab({
  isNew, memberId, memberName, users, invitations, currentUserId, welcomeEmailSentAt, onWelcomeEmailSent,
  onLinkUser, onLinkInvitation, saving, saved, error,
}: Props) {
  const linkedInvitation = memberId != null
    ? invitations.find(i => i.member_id === memberId) ?? null
    : null

  const initialValue = currentUserId
    ? `u:${currentUserId}`
    : linkedInvitation
      ? `i:${linkedInvitation.id}`
      : ''

  const [selected, setSelected] = useState<string>(initialValue)
  const [sending, setSending] = useState(false)
  const [sendError, setSendError] = useState('')
  // Mögliche Empfänger der Begrüßungsmail (Mitglied und Eltern) und die Auswahl.
  const [recipients, setRecipients] = useState<WelcomeRecipient[]>([])
  const [recipientsLoaded, setRecipientsLoaded] = useState(false)
  const [chosen, setChosen] = useState<number[]>([])

  // currentUserId steht mit in den Abhängigkeiten: nach dem Verknüpfen eines
  // Kontos ändert sich die Empfängerliste.
  useEffect(() => {
    if (memberId == null || welcomeEmailSentAt) return
    let alive = true
    api.get<{ recipients: WelcomeRecipient[] }>(`/members/${memberId}/welcome-email/recipients`)
      .then(r => {
        if (!alive) return
        setRecipients(r.data.recipients)
        setChosen(r.data.recipients.map(x => x.user_id))
        setRecipientsLoaded(true)
      })
      .catch(() => { if (alive) { setRecipients([]); setChosen([]); setRecipientsLoaded(true) } })
    return () => { alive = false }
  }, [memberId, currentUserId, welcomeEmailSentAt])

  const currentUser = currentUserId ? users.find(u => u.id === currentUserId) : null

  const userItems = users
    .slice()
    .sort((a, b) => (a.last_name + a.first_name).localeCompare(b.last_name + b.first_name))
    .map(u => ({
      value: `u:${u.id}`,
      label: `${u.first_name} ${u.last_name} (${u.email})`,
      searchText: `${u.first_name} ${u.last_name} ${u.email}`.toLowerCase(),
      likely: isLikelyNameMatch(u, memberName),
    }))
  const invitationItems = invitations
    .slice()
    .sort((a, b) => a.email.localeCompare(b.email))
    .map(i => ({
      value: `i:${i.id}`,
      label: `${i.email} (Einladung ausstehend)`,
      searchText: i.email.toLowerCase(),
      likely: false,
    }))
  const linkItems = [...userItems, ...invitationItems]

  const handleSave = async () => {
    if (!selected) {
      if (currentUserId) await onLinkUser(null)
      else if (linkedInvitation) await onLinkInvitation(null)
      return
    }
    const [type, rawId] = selected.split(':')
    if (type === 'u') await onLinkUser(Number(rawId))
    else await onLinkInvitation(Number(rawId))
  }

  const handleSendWelcome = async () => {
    if (!memberId) return
    setSending(true)
    setSendError('')
    try {
      const res = await api.post<{ sent_at: string }>(`/members/${memberId}/welcome-email`, { recipient_user_ids: chosen })
      onWelcomeEmailSent(res.data.sent_at)
    } catch (e) {
      setSendError(
        errorStatus(e) === 409 && errorData<{ error?: string }>(e)?.error === 'welcome_attachments_too_large'
          ? 'Die Begrüßungs-Anhänge sind zusammen größer als 15 MB. Bitte im Dokumente-Bereich weniger Dateien markieren.'
          : 'Fehler beim Senden der Willkommensmail. Bitte erneut versuchen.',
      )
    } finally {
      setSending(false)
    }
  }

  if (isNew) {
    return <div className="text-brand-text-muted">Nutzer-Verknüpfung kann nach dem Erstellen vorgenommen werden.</div>
  }

  return (
    <div className="space-y-6">
      {/* Nutzer verknüpfen */}
      <div className={`${CARD} p-6`}>
        <h2 className={`${SECTION_TITLE} mb-4`}>Nutzer verknüpfen</h2>

        {(currentUser || linkedInvitation) && (
          <div className="mb-4 p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm">
            <p className="font-medium text-brand-text">Aktuell verknüpft:</p>
            {currentUser
              ? <p className="text-brand-text-muted">{currentUser.first_name} {currentUser.last_name} ({currentUser.email})</p>
              : <p className="text-brand-text-muted">{linkedInvitation!.email} <span className="italic">(Einladung ausstehend)</span></p>
            }
          </div>
        )}

        <div>
          <label className={LABEL}>Nutzer ändern</label>
          <SearchableSelect
            items={linkItems}
            value={selected}
            onChange={setSelected}
            placeholder="– Keine Verknüpfung –"
            clearLabel="– Keine Verknüpfung –"
            className="mb-3"
          />

          <button
            onClick={handleSave}
            disabled={saving}
            className={BTN_PRIMARY}
          >
            {saving ? 'Speichern…' : 'Speichern'}
          </button>
        </div>

        {saved && <p className="text-sm text-brand-success mt-3">Gespeichert</p>}
        {error && <p className="text-sm text-brand-danger mt-3">{error}</p>}
      </div>

      {/* Willkommensmail */}
      <div className={`${CARD} p-6`}>
        <h2 className={`${SECTION_TITLE} mb-4`}>Willkommensmail</h2>

        {welcomeEmailSentAt ? (
          <div className="flex items-center gap-2 p-3 bg-brand-success-light border border-brand-success/30 rounded-lg text-sm">
            <CheckCircle className="w-4 h-4 text-brand-success shrink-0" />
            <span className="text-brand-success">
              Mail wurde am {formatSentAt(welcomeEmailSentAt)} versendet.
            </span>
          </div>
        ) : (
          <div className="space-y-3">
            <p className="text-sm text-brand-text-muted">
              Sendet die Willkommensmail mit den markierten Dokumenten an das Mitglied und die verknüpften Eltern.
            </p>
            {recipientsLoaded && recipients.length === 0 && (
              <p className="text-sm text-brand-text-subtle italic">
                Weder ein Nutzeraccount des Mitglieds noch ein Elternkonto mit E-Mail-Adresse ist verknüpft.
              </p>
            )}
            {recipients.length > 0 && (
              <fieldset className="space-y-2">
                <legend className={LABEL}>Empfänger</legend>
                {recipients.map(rc => (
                  <label key={rc.user_id} className="flex items-start gap-2 text-sm text-brand-text">
                    <input
                      type="checkbox"
                      className="mt-1"
                      checked={chosen.includes(rc.user_id)}
                      onChange={e => setChosen(prev => e.target.checked
                        ? [...prev, rc.user_id]
                        : prev.filter(id => id !== rc.user_id))}
                    />
                    <span>
                      {rc.name || rc.email} ({rc.email}) – {rc.relation === 'member' ? 'Mitglied' : 'Elternteil'}
                    </span>
                  </label>
                ))}
              </fieldset>
            )}
            <button
              onClick={handleSendWelcome}
              disabled={chosen.length === 0 || sending}
              className={`${BTN_PRIMARY} inline-flex items-center gap-2`}
            >
              <Mail className="w-4 h-4" />
              {sending ? 'Wird gesendet…' : 'Willkommensmail senden'}
            </button>
            {sendError && <p className="text-sm text-brand-danger">{sendError}</p>}
          </div>
        )}
      </div>
    </div>
  )
}
