import { describe, test, expect } from 'vitest'
import { buildMapsUrl, parseCoordinates } from './mapsUrl'

// Ein Freitext („Lindenstraße 7 54321 Musterbach“) führte die
// Kartendienste zu einer gleichnamigen Straße im Nachbarort mit anderer PLZ.
// Google findet die Halle über ihren Namen; Apple stellt bei jeder Adress- oder
// Textsuche die Hausnummer über die PLZ und springt deshalb wechselnd nach
// Drittbach oder Nachbarbach. Sicher ist bei Apple nur der Punkt selbst.

const HALLE = {
  name: 'Sporthalle Bachtal',
  street: 'Lindenstraße 7',
  postal_code: '54321',
  city: 'Musterbach',
}
const ANDROID = 'Mozilla/5.0 (Linux; Android 14)'
const IPHONE = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)'

function params(url: string) {
  return new URL(url).searchParams
}

describe('buildMapsUrl', () => {
  test('Google: offizielles Schema mit Hallenname und komma-getrennter Adresse', () => {
    const url = buildMapsUrl(HALLE, 'google', IPHONE)
    expect(url.startsWith('https://www.google.com/maps/search/?')).toBe(true)
    expect(params(url).get('api')).toBe('1')
    expect(params(url).get('query')).toBe('Sporthalle Bachtal, Lindenstraße 7, 54321 Musterbach')
  })

  test('Apple: Suche mit Hallenname und komma-getrennter Adresse', () => {
    const url = buildMapsUrl(HALLE, 'apple', ANDROID)
    expect(url.startsWith('https://maps.apple.com/?')).toBe(true)
    expect(params(url).get('q')).toBe('Sporthalle Bachtal, Lindenstraße 7, 54321 Musterbach')
    expect(params(url).has('address')).toBe(false)
  })

  test('auto wählt nach Gerät', () => {
    expect(buildMapsUrl(HALLE, 'auto', IPHONE)).toMatch(/^https:\/\/maps\.apple\.com\//)
    expect(buildMapsUrl(HALLE, 'auto', ANDROID)).toMatch(/^https:\/\/www\.google\.com\/maps\//)
  })

  test('leere Felder erzeugen keine verwaisten Kommas', () => {
    const url = buildMapsUrl({ name: '', street: 'Schillerstraße', postal_code: '', city: 'Musterbach' }, 'google', ANDROID)
    expect(params(url).get('query')).toBe('Schillerstraße, Musterbach')
  })

  test('Apple mit Koordinaten: Ortskarte genau am Punkt, keine Adresssuche', () => {
    const url = buildMapsUrl({ ...HALLE, latitude: 48.0716112, longitude: 8.727532 }, 'apple', ANDROID)
    expect(url.startsWith('https://maps.apple.com/place?')).toBe(true)
    expect(params(url).get('coordinate')).toBe('48.0716112,8.727532')
    expect(params(url).get('name')).toBe('Sporthalle Bachtal')
    expect(params(url).has('q')).toBe(false)
    expect(params(url).has('address')).toBe(false)
  })

  test('Google bleibt bei Koordinaten bei der Suche nach Halle und Adresse', () => {
    const url = buildMapsUrl({ ...HALLE, latitude: 48.0716112, longitude: 8.727532 }, 'google', IPHONE)
    expect(params(url).get('query')).toBe('Sporthalle Bachtal, Lindenstraße 7, 54321 Musterbach')
  })

  test('Apple ohne Koordinaten (null) fällt auf die Suche zurück', () => {
    const url = buildMapsUrl({ ...HALLE, latitude: null, longitude: null }, 'apple', ANDROID)
    expect(params(url).get('q')).toBe('Sporthalle Bachtal, Lindenstraße 7, 54321 Musterbach')
  })
})

describe('parseCoordinates', () => {
  test('liest das Format aus Google Maps', () => {
    expect(parseCoordinates('48.0716112, 8.727532')).toEqual({ latitude: 48.0716112, longitude: 8.727532 })
    expect(parseCoordinates(' 48.07 8.72 ')).toEqual({ latitude: 48.07, longitude: 8.72 })
  })

  test('leer heißt ermitteln lassen', () => {
    expect(parseCoordinates('  ')).toBeNull()
  })

  test('ungültig oder vertauscht außerhalb des Wertebereichs', () => {
    expect(parseCoordinates('Musterbach')).toBeUndefined()
    expect(parseCoordinates('148.07, 8.72')).toBeUndefined()
    expect(parseCoordinates('0, 0')).toBeUndefined()
  })
})
