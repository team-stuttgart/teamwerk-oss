import { describe, expect, test } from 'vitest'
import { detectMacArch, detectOS, displayVersion, encoderOffer, videoAnalyseOffer } from '../appDownloads'
import type { SpielwerkDownloadList } from '../spielwerkDownloads'

const file = (platform: string) => ({ name: `teamwerk-videoanalyse-0.3.0-${platform}.zip`, platform, size: 1, url: `/${platform}` })
const va = (...p: string[]) => ({ version: 'v0.3.0', files: p.map(file) }) as SpielwerkDownloadList

describe('appDownloads (Variante C)', () => {
  test('detectOS: Mac, Windows, iPad und Telefon', () => {
    expect(detectOS({ platform: 'MacIntel', userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)' })).toBe('macos')
    expect(detectOS({ userAgentData: { platform: 'macOS' }, userAgent: '' })).toBe('macos')
    expect(detectOS({ platform: 'Win32', userAgent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)' })).toBe('windows')
    // iPadOS gibt sich als Mac aus, hat aber Touch
    expect(detectOS({ platform: 'MacIntel', userAgent: 'Mozilla/5.0 (Macintosh)', maxTouchPoints: 5 } as never)).toBe('other')
    expect(detectOS({ platform: 'iPhone', userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)' })).toBe('other')
    expect(detectOS({ platform: 'Linux armv8l', userAgent: 'Mozilla/5.0 (Linux; Android 15)' })).toBe('other')
    expect(detectOS(undefined)).toBe('other')
  })

  test('detectMacArch: nur mit Client Hints, sonst unbekannt', async () => {
    const hints = (architecture: string) => ({ userAgentData: { getHighEntropyValues: async () => ({ architecture }) } })
    expect(await detectMacArch(hints('arm'))).toBe('arm64')
    expect(await detectMacArch(hints('x86'))).toBe('x64')
    expect(await detectMacArch({ userAgent: 'Safari' })).toBe('unknown')
    expect(await detectMacArch({ userAgentData: { getHighEntropyValues: () => Promise.reject(new Error('nein')) } })).toBe('unknown')
  })

  test('VideoAnalyse: Intel-Mac laut Client Hints bekommt Intel vorn, fehlt Intel, dann Apple Silicon', () => {
    const intel = videoAnalyseOffer(va('macos-arm64', 'macos-x64', 'windows-x64'), 'macos', 'x64')
    expect(intel.primary?.key).toBe('macos-x64')
    expect(intel.primaryText).toBe('0.3.0 für Mac mit Intel laden')
    expect(intel.others.map(c => c.key)).toEqual(['macos-arm64', 'windows-x64'])
    expect(videoAnalyseOffer(va('macos-arm64'), 'macos', 'x64').primary?.key).toBe('macos-arm64')
    expect(videoAnalyseOffer(va('macos-arm64'), 'windows', 'unknown').primary).toBeUndefined()
  })

  test('ohne Version: Knopf ohne Zahl', () => {
    expect(displayVersion(' v1.91.0 ')).toBe('1.91.0')
    const o = encoderOffer({ version: '', files: [{ name: 'x-macos.dmg', platform: 'macos', kind: 'app', size: 1, url: '/m' }] }, 'macos')
    expect(o.primaryText).toBe('Für macOS laden')
    expect(o.others).toEqual([])
  })
})
