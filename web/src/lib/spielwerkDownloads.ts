// SpielWERK: Analyse-App für Spielvideos (eigenes Open-Source-Projekt). Die
// App liefert der TeamWERK-Server selbst aus (Change spielwerk-analyse), wie
// den Video-Encoder: GET /api/spielwerk/downloads liefert je vorhandener Datei
// einen kurzlebigen Link mit ?dt=-Token. Analysen, die SpielWERK am Video
// ablegt, zeigt TeamWERK nur als Hinweis; angesehen werden sie in der App.

import { parseServerTime } from './relativeTime'

export type SpielwerkPlatform = 'macos-arm64' | 'macos-x64' | 'windows-x64'

export interface SpielwerkDownloadFile {
  name: string
  platform: SpielwerkPlatform
  size: number
  url: string
}

export interface SpielwerkDownloadList {
  version: string
  files: SpielwerkDownloadFile[]
}

/** Beschriftung, solange es keine Datei gibt (Platzhalter im Menü). */
export const SPIELWERK_LABEL = 'SpielWERK'

/** Plattformen in Anzeigereihenfolge, je mit Beschriftung. */
export const SPIELWERK_PLATFORMS: { platform: SpielwerkPlatform; label: string }[] = [
  { platform: 'macos-arm64', label: 'SpielWERK für macOS (Apple Silicon)' },
  { platform: 'macos-x64', label: 'SpielWERK für macOS (Intel)' },
  { platform: 'windows-x64', label: 'SpielWERK für Windows' },
]

export interface SpielwerkOffer {
  file: SpielwerkDownloadFile
  label: string
}

/** Je vorhandener Plattform eine App-Datei (ZIP vor DMG), in fester Reihenfolge. */
export function spielwerkDownloads(list: SpielwerkDownloadList | null): SpielwerkOffer[] {
  if (!list || !Array.isArray(list.files)) return []
  const out: SpielwerkOffer[] = []
  for (const { platform, label } of SPIELWERK_PLATFORMS) {
    const files = list.files.filter(f => f.platform === platform)
    const file = files.find(f => f.name.endsWith('.zip')) ?? files[0]
    if (file) out.push({ file, label })
  }
  return out
}

/** Datum einer Analyse (roh gescannter Server-Zeitstempel, UTC) als TT.MM.JJJJ. */
export function fmtAnalysisDate(raw: string): string {
  const d = parseServerTime(raw)
  if (isNaN(d.getTime())) return raw.slice(0, 10)
  return d.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })
}
