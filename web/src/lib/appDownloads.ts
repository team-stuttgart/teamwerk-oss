// Menü „Apps“ auf /videos: je App ein Hauptknopf für das System dieses Rechners, mit der
// Version genau einmal darin; die übrigen Systeme als Links darunter (Variante C, Change
// videoencoder-videoanalyse). Die Dateien liefern /videos/encoder-downloads
// (TeamWERK-VideoEncoder) und /spielwerk/downloads (TeamWERK-VideoAnalyse).

import { appDownloadFor, type EncoderDownloadList } from './videoEncoderDownloads'
import { spielwerkDownloads, type SpielwerkDownloadList } from './spielwerkDownloads'

export const ENCODER_NAME = 'TeamWERK-VideoEncoder'
export const VIDEOANALYSE_NAME = 'TeamWERK-VideoAnalyse'

export type ClientOS = 'macos' | 'windows' | 'other'
/** Prozessor eines Macs: nur Chromium-Browser verraten ihn, Safari meldet immer „Intel“. */
export type MacArch = 'arm64' | 'x64' | 'unknown'

interface NavLike {
  userAgent?: string
  platform?: string
  userAgentData?: {
    platform?: string
    getHighEntropyValues?: (hints: string[]) => Promise<{ architecture?: string }>
  }
}

/** Das System des Rechners; iPad/iPhone (geben sich teils als Mac aus) zählen als „other“. */
export function detectOS(nav: NavLike | undefined = globalThis.navigator): ClientOS {
  if (!nav) return 'other'
  const p = (nav.userAgentData?.platform || nav.platform || '').toLowerCase()
  const ua = (nav.userAgent || '').toLowerCase()
  if (/iphone|ipad|ipod|android/.test(ua)) return 'other'
  if (p.startsWith('win') || ua.includes('windows')) return 'windows'
  if (p.startsWith('mac') || ua.includes('mac os x')) {
    // iPadOS meldet „Macintosh“, hat aber einen Touchscreen
    const touch = (nav as { maxTouchPoints?: number }).maxTouchPoints ?? 0
    return touch > 1 ? 'other' : 'macos'
  }
  return 'other'
}

/** Prozessor eines Macs, soweit der Browser ihn nennt (Chromium: User-Agent Client Hints). */
export async function detectMacArch(nav: NavLike | undefined = globalThis.navigator): Promise<MacArch> {
  try {
    const v = await nav?.userAgentData?.getHighEntropyValues?.(['architecture'])
    if (v?.architecture === 'arm') return 'arm64'
    if (v?.architecture === 'x86') return 'x64'
  } catch {
    // keine Angabe
  }
  return 'unknown'
}

export interface AppChoice {
  key: string
  label: string
  url: string
  size: number
}

export interface AppOffer {
  name: string
  description: string
  /** Version ohne führendes „v“, leer wenn unbekannt */
  version: string
  /** Hauptknopf für dieses System, falls es eine Datei dafür gibt */
  primary?: AppChoice
  /** Text des Hauptknopfs, z. B. „1.91.0 für macOS laden“ */
  primaryText: string
  /** die übrigen Systeme */
  others: AppChoice[]
  /** Einleitung vor den übrigen Systemen */
  othersText: string
}

export function displayVersion(v: string | undefined): string {
  return (v ?? '').trim().replace(/^v/, '')
}

function primaryText(version: string, label: string): string {
  return version ? `${version} für ${label} laden` : `Für ${label} laden`
}

/** TeamWERK-VideoEncoder: macOS (Universal) und Windows. */
export function encoderOffer(list: EncoderDownloadList | null, os: ClientOS): AppOffer {
  const choices: AppChoice[] = []
  for (const [platform, label] of [['macos', 'macOS'], ['windows', 'Windows']] as const) {
    const f = appDownloadFor(list, platform)
    if (f) choices.push({ key: platform, label, url: f.url, size: f.size })
  }
  const version = displayVersion(list?.version)
  const primary = choices.find(c => c.key === os)
  return {
    name: ENCODER_NAME,
    description: 'Wandelt Videos auf deinem Rechner um und lädt sie hoch.',
    version,
    primary,
    primaryText: primary ? primaryText(version, primary.label) : '',
    others: choices.filter(c => c !== primary),
    othersText: primary ? 'Andere Systeme:' : version ? `Version ${version} für:` : 'Laden für:',
  }
}

const VA_LABELS: Record<string, string> = {
  'macos-arm64': 'Mac mit Apple Silicon',
  'macos-x64': 'Mac mit Intel',
  'windows-x64': 'Windows',
}

/** TeamWERK-VideoAnalyse: Mac mit Apple Silicon, Mac mit Intel, Windows. Ein Mac mit
 * unbekanntem Prozessor bekommt Apple Silicon (alle Macs seit 2020), Intel steht darunter. */
export function videoAnalyseOffer(list: SpielwerkDownloadList | null, os: ClientOS, arch: MacArch): AppOffer {
  const choices: AppChoice[] = spielwerkDownloads(list).map(({ file }) => ({
    key: file.platform,
    label: VA_LABELS[file.platform] ?? file.platform,
    url: file.url,
    size: file.size,
  }))
  const version = displayVersion(list?.version)
  const want = os === 'windows' ? ['windows-x64'] : os === 'macos' ? (arch === 'x64' ? ['macos-x64', 'macos-arm64'] : ['macos-arm64', 'macos-x64']) : []
  let primary: AppChoice | undefined
  for (const k of want) {
    primary = choices.find(c => c.key === k)
    if (primary) break
  }
  const others = choices.filter(c => c !== primary)
  const othersText = primary ? 'Andere Systeme:' : version ? `Version ${version} für:` : 'Laden für:'
  return {
    name: VIDEOANALYSE_NAME,
    description: 'Rechnet und zeigt Spielanalysen (Szenen, Statistik, Laufwege).',
    version,
    primary,
    primaryText: primary ? primaryText(version, primary.label) : '',
    others,
    othersText,
  }
}
