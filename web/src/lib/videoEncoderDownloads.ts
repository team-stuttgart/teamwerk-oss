// Download-Links für das Offline-Encoding-Tool (tools/video-encoder). Videos
// lassen sich nur noch über dieses Tool hochladen: es encodiert auf dem Rechner
// der Filmenden und nutzt dann den bestehenden tus-Upload.
//
// Die Binaries liefert der TeamWERK-Server selbst aus (Change
// video-encoder-download-server), nicht GitHub: das Repository ist privat.
// GET /api/videos/encoder-downloads liefert je vorhandener Datei einen
// kurzlebigen Link mit ?dt=-Token — ein normaler Link-Klick schickt den im
// Speicher gehaltenen Access-Token nicht mit.

export type EncoderPlatform = 'windows' | 'macos'

export interface EncoderDownloadFile {
  name: string
  platform: EncoderPlatform
  kind: 'app' | 'licenses'
  size: number
  url: string
}

export interface EncoderDownloadList {
  version: string
  files: EncoderDownloadFile[]
}

export const VIDEO_ENCODER_PLATFORMS: { platform: EncoderPlatform; label: string }[] = [
  { platform: 'windows', label: 'Tool für Windows herunterladen' },
  { platform: 'macos', label: 'Tool für macOS herunterladen' },
]

/** Die App-Datei (nicht die Lizenztexte) einer Plattform, falls vorhanden. */
export function appDownloadFor(
  list: EncoderDownloadList | null,
  platform: EncoderPlatform,
): EncoderDownloadFile | undefined {
  if (!list || !Array.isArray(list.files)) return undefined
  return list.files.find(f => f.platform === platform && f.kind === 'app')
}
