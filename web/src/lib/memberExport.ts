import { decryptBankData, type BankEnvelope } from './bankCrypto'

// Antwort von GET /api/members/export. Der Server liefert alle Mitgliedsfelder; die
// Tresor-Spalten (Kontoinhaber, IBAN) stehen dort als „gesperrt", weil er keinen
// Schlüssel hat (Modell B). bank[i] ist der Envelope zu rows[i] (null = keine Bankdaten).
export interface MemberExport {
  header: string[]
  rows: string[][]
  bank: (BankEnvelope | null)[]
}

export const EXPORT_VAULT_UNREADABLE = 'nicht entschlüsselbar'

// Ersetzt bei entsperrtem Tresor die Platzhalter durch den Klartext. Ohne Schlüssel bleibt
// „gesperrt" stehen. Ein einzelner kaputter Envelope bricht den Export nicht ab.
export async function fillVaultColumns(data: MemberExport, privateKey: CryptoKey | null): Promise<string[][]> {
  if (!privateKey) return data.rows
  const holderCol = data.header.indexOf('Kontoinhaber')
  const ibanCol = data.header.indexOf('IBAN')
  return Promise.all(data.rows.map(async (row, i) => {
    const env = data.bank[i]
    if (!env) return row
    const out = [...row]
    try {
      const bank = await decryptBankData(env, privateKey)
      out[holderCol] = bank.account_holder ?? ''
      out[ibanCol] = bank.iban ?? ''
    } catch {
      out[holderCol] = EXPORT_VAULT_UNREADABLE
      out[ibanCol] = EXPORT_VAULT_UNREADABLE
    }
    return out
  }))
}

// Zellen, die mit = + - @ (oder Tab/CR) beginnen, wertet Excel als Formel aus. Mitglieder
// pflegen Teile der Daten selbst (Name, Adresse, Telefon) — deshalb mit ' entschärfen.
function csvField(raw: string): string {
  const value = /^[=+\-@\t\r]/.test(raw) ? `'${raw}` : raw
  return /[";\r\n]/.test(value) ? `"${value.replace(/"/g, '""')}"` : value
}

// Semikolon-CSV mit BOM, damit Excel Umlaute als UTF-8 liest.
export function toCsv(header: string[], rows: string[][]): string {
  return '﻿' + [header, ...rows].map(r => r.map(csvField).join(';')).join('\r\n') + '\r\n'
}
