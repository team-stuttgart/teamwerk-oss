import { useState, type ReactNode } from 'react'
import { BookOpen } from 'lucide-react'
import { Button, Sheet } from './ui'
import DayBlock from './DayBlock'
import { OVERLINE } from '../lib/typography'
import { eventTypeAttr } from '../lib/eventColors'
import { dayKindOf } from '../lib/terminDay'
import { errorStatus } from '../lib/errors'
import {
  claimSlot, daysUntil, hoursLabel, weekdayName,
  type DutyNudge, type NudgeResponse, type NudgeSlot,
} from '../lib/dutyNudges'

/** Höchstens so viele Punkte zeigt der Countdown; darüber ein Balken. */
const MAX_DOTS = 24

function shortDate(date: string): string {
  const d = new Date(date.slice(0, 10) + 'T12:00:00')
  return d.toLocaleDateString('de-DE', { weekday: 'short', day: '2-digit', month: '2-digit' })
}

function slotMeta(s: NudgeSlot): string {
  return [shortDate(s.date), s.time && `${s.time} Uhr`, hoursLabel(s.hours)].filter(Boolean).join(' · ')
}

/** Konfetti hinter der Danke-Karte; reine Deko, bei reduzierter Bewegung aus. */
function Confetti() {
  return (
    <div className="ui-confetti" aria-hidden="true">
      {Array.from({ length: 16 }, (_, i) => <span key={i} style={{ ['--i' as string]: i }} />)}
    </div>
  )
}

/** Dunkle Karte im Stil der Ergebnis-Meldung; matchday zeichnet sie als Hallenboden. */
function NudgeCard({ kind, label, children }: { kind: string; label: string; children: ReactNode }) {
  return (
    <section
      className="ui-nudge-card relative overflow-hidden rounded-lg px-5 pt-5 pb-6 text-center bg-brand-ink text-brand-white"
      data-kind={kind}
      aria-label={label}
    >
      {children}
    </section>
  )
}

function Headline({ children }: { children: ReactNode }) {
  return <p className="ui-nudge-headline relative text-2xl font-extrabold uppercase tracking-wide">{children}</p>
}

function Meta({ children, className = '' }: { children: ReactNode; className?: string }) {
  return <p className={`ui-nudge-meta relative text-sm opacity-80 ${className}`.trim()}>{children}</p>
}

function ProgressBar({ filled, total }: { filled: number; total: number }) {
  const pct = total > 0 ? Math.round((filled / total) * 100) : 0
  return (
    <div className="ui-nudge-bar relative h-3 mt-3 mb-1.5 rounded-full bg-brand-white/15 overflow-hidden" role="img" aria-label={`${filled} von ${total} vergeben`}>
      <div className="ui-nudge-bar-fill h-full bg-brand-accent" style={{ width: `${pct}%` }} />
    </div>
  )
}

function Dots({ filled, total }: { filled: number; total: number }) {
  if (total > MAX_DOTS) return <ProgressBar filled={filled} total={total} />
  return (
    <div className="ui-nudge-dots relative flex flex-wrap justify-center gap-1.5 mt-3 mb-1" role="img" aria-label={`${filled} von ${total} Plätzen besetzt`}>
      {Array.from({ length: total }, (_, i) => (
        <span
          key={i}
          data-open={i >= filled ? 'true' : undefined}
          className={`ui-nudge-dot w-4 h-4 rounded-full ${i < filled ? 'bg-brand-accent' : 'border-2 border-dashed border-brand-white/60'}`}
        />
      ))}
    </div>
  )
}

function SlotRow({ slot, busy, onTake }: { slot: NudgeSlot; busy: boolean; onTake: (s: NudgeSlot) => void }) {
  return (
    <li
      className="ui-nudge-slot flex items-center gap-3 rounded-lg border border-brand-border-subtle bg-brand-white px-3 py-2.5"
      data-type={eventTypeAttr(slot.event_type)}
    >
      <DayBlock date={slot.date} kind={dayKindOf(slot.event_type)} />
      <div className="min-w-0 flex-1 text-left">
        <p className="text-sm font-semibold text-brand-text truncate flex items-center gap-1.5">
          {slot.type}
          {slot.has_instruction && <BookOpen className="w-4 h-4 shrink-0 text-brand-text-muted" aria-label="mit Anleitung" />}
        </p>
        <p className="text-xs text-brand-text-muted">{slotMeta(slot)}</p>
      </div>
      <Button variant="small" disabled={busy} onClick={() => onTake(slot)}>Übernehmen</Button>
    </li>
  )
}

function SlotList({ label, slots, busy, onTake }: { label: string; slots: NudgeSlot[]; busy: boolean; onTake: (s: NudgeSlot) => void }) {
  if (slots.length === 0) return null
  return (
    <div>
      <p className={`${OVERLINE} mb-2`}>{label}</p>
      <ul className="space-y-2">
        {slots.map(s => <SlotRow key={s.id} slot={s} busy={busy} onTake={onTake} />)}
      </ul>
    </div>
  )
}

function TeamGoal({ nudge }: { nudge: DutyNudge }) {
  const { filled, total } = nudge.progress ?? { filled: 0, total: 0 }
  const open = Math.max(total - filled, 0)
  const almost = total > 0 && filled / total >= 0.75
  return (
    <NudgeCard kind="teamziel" label={`Teamziel ${nudge.team}`}>
      <Headline>{almost ? 'Fast geschafft!' : 'Gemeinsam schaffen wir’s'}</Headline>
      <Meta>{nudge.team}</Meta>
      <p className="ui-nudge-big relative mt-2 text-4xl font-extrabold tabular-nums text-brand-accent">{filled} / {total}</p>
      <Meta>Dienste sind schon vergeben</Meta>
      <ProgressBar filled={filled} total={total} />
      {open > 0 && <Meta>Noch {open}{open > 1 ? ` – mit dir sind es nur noch ${open - 1}.` : ' – und den schaffst du!'}</Meta>}
    </NudgeCard>
  )
}

function Countdown({ nudge }: { nudge: DutyNudge }) {
  const { filled, total } = nudge.progress ?? { filled: 0, total: 0 }
  const open = Math.max(total - filled, 0)
  const days = daysUntil(nudge.day)
  const when = days <= 0 ? 'heute' : days === 1 ? 'morgen' : `in ${days} Tagen`
  return (
    <NudgeCard kind="countdown" label={`Heimspieltag ${when}`}>
      <Headline>Heimspieltag {when}</Headline>
      <Meta>{weekdayName(nudge.day)} · {nudge.team}</Meta>
      {total > 0 && <Dots filled={filled} total={total} />}
      {total > 0 && <Meta>{filled} von {total} Helfer-Plätzen besetzt</Meta>}
      {open > 0 && (
        <p className="ui-nudge-accent relative mt-2 text-sm font-bold text-brand-accent">
          {open === 1 ? 'Der letzte Platz macht den Tag komplett.' : `Die letzten ${open} Plätze machen den Tag komplett.`}
        </p>
      )}
    </NudgeCard>
  )
}

function Invitation({ nudge }: { nudge: DutyNudge }) {
  const slot = nudge.slots[0]
  const game = nudge.game
  return (
    <NudgeCard kind="einladung" label={`Einladung: ${slot.type}`}>
      <Headline>Wir brauchen dich</Headline>
      <Meta>Heimspiel {nudge.team}</Meta>
      <div className="relative mt-4 flex items-center justify-center gap-3 text-left">
        <div className="ui-nudge-date shrink-0 w-14 rounded bg-brand-accent text-brand-ink text-center py-1">
          <span className="block text-xs font-bold uppercase">{weekdayName(slot.date).slice(0, 2)}</span>
          <span className="block text-2xl font-extrabold leading-none tabular-nums">{slot.date.slice(8, 10)}</span>
        </div>
        <div className="min-w-0">
          <p className="ui-nudge-slot-title text-lg font-extrabold">{slot.type}</p>
          <Meta>{[slot.time && `${slot.time} Uhr`, hoursLabel(slot.hours), game?.venue].filter(Boolean).join(' · ')}</Meta>
          {game?.opponent && <Meta>gegen {game.opponent}</Meta>}
        </div>
      </div>
      <Meta className="mt-3">
        {slot.has_instruction ? 'Die Anleitung liegt bereit – du musst nichts vorher wissen.' : 'Kurz mit anpacken, das Team freut sich.'}
      </Meta>
    </NudgeCard>
  )
}

function Thanks({ nudge, slot }: { nudge: DutyNudge; slot: NudgeSlot }) {
  return (
    <NudgeCard kind="danke" label="Danke">
      <Confetti />
      <Headline>Danke!</Headline>
      <Meta>Du bist dabei: {slot.type} am {weekdayName(slot.date)}{slot.time ? `, ${slot.time} Uhr` : ''}.</Meta>
      {nudge.helpers > 0 && (
        <Meta className="mt-2">
          {nudge.helpers === 1
            ? `Gemeinsam mit dir trägt jetzt eine weitere Familie die ${nudge.team}.`
            : `Mit dir haben schon ${nudge.helpers} Familien der ${nudge.team} mitgeholfen.`}
        </Meta>
      )}
    </NudgeCard>
  )
}

const TITLE: Record<DutyNudge['kind'], string> = {
  teamziel: 'Teamziel',
  einladung: 'Einladung',
  countdown: 'Heimspieltag',
}

/**
 * Einladungs-Sheet der Dienst-Motivation (Change dienst-motivation): zeigt die
 * erste offene Einladung, trägt über den Dienstbörsen-Claim ein und bedankt
 * sich danach. Nie eine persönliche Bilanz, kein Vergleich.
 */
export default function DutyNudgeModal({ items, thanksEnabled, onRespond }: {
  items: DutyNudge[]
  thanksEnabled: boolean
  onRespond: (id: number, response: NudgeResponse) => Promise<void> | void
}) {
  const [thanks, setThanks] = useState<{ nudge: DutyNudge; slot: NudgeSlot } | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  if (thanks) {
    return (
      <Sheet open title="Dienst eingetragen" onClose={() => setThanks(null)} maxWidthClass="max-w-lg" footer={<Button onClick={() => setThanks(null)}>Weiter</Button>}>
        <Thanks nudge={thanks.nudge} slot={thanks.slot} />
      </Sheet>
    )
  }
  const nudge = items[0]
  if (!nudge || nudge.slots.length === 0) return null

  const take = async (slot: NudgeSlot) => {
    setBusy(true)
    setError('')
    try {
      await claimSlot(slot.id)
      await onRespond(nudge.id, 'accepted')
      if (thanksEnabled) setThanks({ nudge, slot })
    } catch (e) {
      setError(errorStatus(e) === 409
        ? 'Der Platz ist inzwischen vergeben – schau gern nach einem anderen.'
        : 'Das hat nicht geklappt. Bitte versuch es noch einmal.')
    } finally {
      setBusy(false)
    }
  }
  const close = () => { setError(''); onRespond(nudge.id, 'seen') }
  const decline = () => { setError(''); onRespond(nudge.id, 'declined') }

  const isInvite = nudge.kind === 'einladung'
  return (
    <Sheet
      open
      title={TITLE[nudge.kind]}
      onClose={close}
      maxWidthClass="max-w-lg"
      footer={isInvite ? (
        <>
          <Button variant="secondary" disabled={busy} onClick={decline}>Diesmal nicht</Button>
          <Button variant="primary" disabled={busy} onClick={() => take(nudge.slots[0])}>Ich bin dabei</Button>
        </>
      ) : <Button variant="secondary" onClick={close}>Später</Button>}
    >
      {nudge.kind === 'teamziel' && <TeamGoal nudge={nudge} />}
      {nudge.kind === 'countdown' && <Countdown nudge={nudge} />}
      {isInvite && <Invitation nudge={nudge} />}
      {error && (
        <p role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p>
      )}
      {isInvite ? (
        <p className="ui-nudge-note text-xs text-brand-text-muted text-center">
          „Diesmal nicht“ ist völlig okay – wir fragen erst später wieder.
        </p>
      ) : (
        <SlotList
          label={nudge.kind === 'countdown' ? 'Freie Plätze' : 'Passt vielleicht zu dir'}
          slots={nudge.slots}
          busy={busy}
          onTake={take}
        />
      )}
    </Sheet>
  )
}
