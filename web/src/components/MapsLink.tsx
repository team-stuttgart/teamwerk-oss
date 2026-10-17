import { MapPin } from 'lucide-react'
import { useAuth } from '../contexts/AuthContext'
import { buildMapsUrl, type Venue } from '../lib/mapsUrl'

interface MapsLinkProps {
  venue: Venue | null | undefined
  className?: string
}

export default function MapsLink({ venue, className = '' }: MapsLinkProps) {
  const { mapsProvider } = useAuth()
  if (!venue) return null

  const url = buildMapsUrl(venue, mapsProvider)

  return (
    <a
      href={url}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={`Navigation zu ${venue.name}`}
      className={`inline-flex items-center gap-1 text-brand-text-muted hover:text-brand-text transition-colors ${className}`}
    >
      <MapPin className="w-4 h-4 shrink-0" />
      <span className="text-sm">{venue.name}</span>
    </a>
  )
}
