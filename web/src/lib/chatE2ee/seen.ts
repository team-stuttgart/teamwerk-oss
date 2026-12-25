// Merkt sich je Nutzer, dass diese Instanz schon verschlüsselt hat: ein Server,
// der die Verschlüsselung plötzlich als „aus" meldet, bekommt nicht still
// Klartext. „accepted" = die Person hat das Abschalten bestätigt. Ohne
// Krypto-Import, weil die AppShell es bei jedem Start liest.
const key = (userId: number) => `chat-e2ee:${userId}`

export function seenMode(userId: number): 'on' | 'accepted' | null {
  try {
    return localStorage.getItem(key(userId)) as 'on' | 'accepted' | null
  } catch {
    return null
  }
}
export function rememberMode(userId: number, value: 'on' | 'accepted'): void {
  try {
    localStorage.setItem(key(userId), value)
  } catch {
    // Speicher gesperrt: dann ohne Gedächtnis.
  }
}
export function anySeenOn(): boolean {
  try {
    return Object.keys(localStorage).some((k) => k.startsWith('chat-e2ee:') && localStorage.getItem(k) === 'on')
  } catch {
    return false
  }
}
