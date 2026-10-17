export interface Venue {
  name: string
  street: string
  city: string
  postal_code: string
  latitude?: number | null
  longitude?: number | null
}

export type MapsProvider = 'auto' | 'google' | 'apple'

// Suchtext „Hallenname, Straße, PLZ Ort“. Google findet damit die Halle selbst.
export function mapsQuery(venue: Venue): string {
  const place = [venue.postal_code, venue.city].map(s => s?.trim()).filter(Boolean).join(' ')
  return [venue.name?.trim(), venue.street?.trim(), place].filter(Boolean).join(', ')
}

function hasCoordinates(venue: Venue): venue is Venue & { latitude: number; longitude: number } {
  return typeof venue.latitude === 'number' && typeof venue.longitude === 'number'
}

// Google: offizielles Schema Maps URLs (api=1, query), Suche per Text.
//
// Apple: Mit Koordinaten die Route genau zu diesem Punkt (?daddr=lat,lon).
// Jede Adress- oder Textsuche läuft bei Apple über dessen Geocoder, der eine
// existierende Hausnummer über die PLZ stellt: „Lindenstraße 7, 54321
// Musterbach“ landete wechselnd in Drittbach und Nachbarbach. Deshalb auch kein
// Name- oder q-Parameter neben den Koordinaten: Apple behandelt ihn als
// Suche, die das Ziel ersetzen kann (ein q= führte nach München). Ohne
// Koordinaten bleibt nur die Suche.
export function buildMapsUrl(
  venue: Venue,
  provider: MapsProvider,
  userAgent: string = navigator.userAgent,
): string {
  const useApple =
    provider === 'apple' ||
    (provider === 'auto' && /iPhone|iPad|iPod|Macintosh/.test(userAgent))
  const query = encodeURIComponent(mapsQuery(venue))
  if (!useApple) return `https://www.google.com/maps/search/?api=1&query=${query}`
  if (hasCoordinates(venue)) {
    return `https://maps.apple.com/?daddr=${venue.latitude},${venue.longitude}&dirflg=d`
  }
  return `https://maps.apple.com/?q=${query}`
}

// parseCoordinates liest „50.07161, 9.72753“ (so kopiert man es aus Google
// Maps) und auch Leerzeichen-getrennt. Leer → null (ermitteln lassen);
// ungültig → undefined.
export function parseCoordinates(text: string): { latitude: number; longitude: number } | null | undefined {
  const t = text.trim()
  if (t === '') return null
  const m = t.match(/^(-?\d{1,2}(?:\.\d+)?)\s*[,;\s]\s*(-?\d{1,3}(?:\.\d+)?)$/)
  if (!m) return undefined
  const latitude = Number(m[1])
  const longitude = Number(m[2])
  if (Math.abs(latitude) > 90 || Math.abs(longitude) > 180 || (latitude === 0 && longitude === 0)) return undefined
  return { latitude, longitude }
}

export function formatCoordinates(venue: Pick<Venue, 'latitude' | 'longitude'>): string {
  return typeof venue.latitude === 'number' && typeof venue.longitude === 'number'
    ? `${venue.latitude}, ${venue.longitude}`
    : ''
}
