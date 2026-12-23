import type { ReactNode } from 'react'
import type { AppOffer } from '../lib/appDownloads'
import { fmtBytes } from '../lib/videoFormat'

// Ein Abschnitt im Aufklapp-Panel „Apps“ (Variante C, ein Dialog mit Links, kein Menü aus
// gleichförmigen Einträgen): Name, ein Satz, ein Hauptknopf mit der
// Version für das System dieses Rechners und die übrigen Systeme als Links.
export default function AppDownloadSection({
  offer,
  icon,
  error,
  loaded,
  onPick,
}: {
  offer: AppOffer
  icon: ReactNode
  /** die Liste kam nicht vom Server */
  error: boolean
  /** die Liste ist da (sonst lädt sie noch) */
  loaded: boolean
  onPick: () => void
}) {
  const none = !offer.primary && offer.others.length === 0
  return (
    <section aria-label={offer.name} className="py-1">
      <p className="px-4 pt-2 text-sm font-semibold text-brand-text">{offer.name}</p>
      <p className="px-4 pb-1.5 text-xs text-brand-text-muted">{offer.description}</p>
      {error && (
        <p role="alert" className="px-4 pb-1.5 text-xs text-brand-danger">
          Download-Links konnten nicht geladen werden.
        </p>
      )}
      {offer.primary && (
        <a
          href={offer.primary.url}
          onClick={onPick}
          className="mx-4 my-1 flex items-center gap-2 rounded-md bg-brand-accent px-3 py-2 text-sm font-semibold text-brand-ink transition-colors hover:bg-brand-ink hover:text-brand-accent"
        >
          {icon}
          <span className="flex-1">{offer.primaryText}</span>
          <span className="text-xs font-normal opacity-80">{fmtBytes(offer.primary.size)}</span>
        </a>
      )}
      {offer.others.length > 0 && (
        <p className="px-4 pt-1 pb-2 text-xs text-brand-text-muted">
          {offer.othersText}{' '}
          {offer.others.map((c, i) => (
            <span key={c.key}>
              {i > 0 && ' · '}
              <a href={c.url} onClick={onPick} title={fmtBytes(c.size)} className="text-brand-text underline hover:text-brand-ink">
                {c.label}
              </a>
            </span>
          ))}
        </p>
      )}
      {none && !error && loaded && (
        <p className="px-4 pb-2 text-xs text-brand-text-muted">
          derzeit nicht verfügbar
        </p>
      )}
    </section>
  )
}
