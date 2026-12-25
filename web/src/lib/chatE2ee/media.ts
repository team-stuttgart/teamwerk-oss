// Schlüssel verschlüsselter Chat-Bilder, nach Abruf-URL. Gefüllt beim
// Entschlüsseln einer Nachricht, gelesen von AuthImage. Eigenes kleines Modul,
// damit AuthImage die Krypto-Bibliotheken nicht mitlädt.
export interface MediaKey {
  key: string
  type: string
}
const keys = new Map<string, MediaKey>()

const IMAGE_TYPES = new Set(['image/jpeg', 'image/png', 'image/gif', 'image/webp'])

// false = kein zulässiger Bildtyp; das Bild darf dann nicht angezeigt werden.
export function registerMediaKey(url: string, k: MediaKey): boolean {
  // Der Typ kommt vom Absender: nur Bildtypen, nie HTML oder SVG.
  if (!IMAGE_TYPES.has(k.type)) return false
  keys.set(url, k)
  return true
}
export function clearMediaKeys(): void {
  keys.clear()
}
export async function decryptMediaBlob(url: string, blob: Blob): Promise<Blob> {
  const k = keys.get(url)
  if (!k) return blob
  const { decryptFile } = await import('./crypto')
  const plain = await decryptFile(new Uint8Array(await blob.arrayBuffer()), k.key)
  return new Blob([plain as unknown as BlobPart], { type: k.type })
}
