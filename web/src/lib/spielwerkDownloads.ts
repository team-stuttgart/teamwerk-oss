// SpielWERK: Analyse-App für Spielvideos (eigenes Open-Source-Projekt). Die
// App liefert der TeamWERK-Server selbst aus (Change spielwerk-analyse), wie
// den Video-Encoder: GET /api/spielwerk/downloads liefert je vorhandener Datei
// einen kurzlebigen Link mit ?dt=-Token. Analysen, die SpielWERK am Video
// ablegt, zeigt TeamWERK nur als Hinweis; angesehen werden sie in der App.

import { parseServerTime } from './relativeTime'

export interface SpielwerkDownloadFile {
  name: string
  platform: 'macos-arm64'
  size: number
  url: string
}

export interface SpielwerkDownloadList {
  version: string
  files: SpielwerkDownloadFile[]
}

export const SPIELWERK_LABEL = 'SpielWERK für macOS (Apple Silicon)'

/** Die App-Datei für Apple Silicon, falls vorhanden (ZIP vor DMG). */
export function spielwerkDownload(list: SpielwerkDownloadList | null): SpielwerkDownloadFile | undefined {
  if (!list || !Array.isArray(list.files)) return undefined
  const mac = list.files.filter(f => f.platform === 'macos-arm64')
  return mac.find(f => f.name.endsWith('.zip')) ?? mac[0]
}

/** Datum einer Analyse (roh gescannter Server-Zeitstempel, UTC) als TT.MM.JJJJ. */
export function fmtAnalysisDate(raw: string): string {
  const d = parseServerTime(raw)
  if (isNaN(d.getTime())) return raw.slice(0, 10)
  return d.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })
}
