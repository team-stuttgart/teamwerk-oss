import { AlertTriangle, CheckCircle2, Circle, Clock } from 'lucide-react'
import { STATUS_LABEL, formatDay, type ChildProtectionItem } from '../lib/childProtection'

const ICON = {
  valid: CheckCircle2,
  expiring: Clock,
  expired: AlertTriangle,
  missing: Circle,
} as const

const COLOR = {
  valid: 'text-brand-text',
  expiring: 'text-brand-info',
  expired: 'text-brand-danger',
  missing: 'text-brand-danger',
} as const

/** Status eines Nachweises: Icon, Wort und (falls befristet) Ablaufdatum. */
export default function ChildProtectionStatus({ item, compact = false }: { item: ChildProtectionItem; compact?: boolean }) {
  const Icon = ICON[item.status]
  const until = item.valid_until ? `bis ${formatDay(item.valid_until)}` : item.status === 'valid' ? 'unbefristet' : ''
  return (
    <span className={`inline-flex items-center gap-1.5 text-sm ${COLOR[item.status]}`} data-status={item.status}>
      <Icon className="w-4 h-4 shrink-0" aria-hidden="true" />
      <span>{STATUS_LABEL[item.status]}</span>
      {!compact && until && <span className="text-xs text-brand-text-muted">{until}</span>}
    </span>
  )
}
