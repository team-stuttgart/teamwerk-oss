import { describe, it, expect } from 'vitest'
import { generateGroupKeypair, generateDEK, encrypt, wrapDEK } from './crypto'
import { EXPORT_VAULT_UNREADABLE, fillVaultColumns, toCsv, type MemberExport } from './memberExport'

async function envelopeFor(data: object, publicKey: CryptoKey) {
  const dek = await generateDEK()
  return { bank_ciphertext: await encrypt(data, dek), bank_dek_enc: await wrapDEK(dek, publicKey) }
}

describe('memberExport', () => {
  it('lässt bei gesperrtem Tresor „gesperrt" stehen', async () => {
    const kp = await generateGroupKeypair()
    const data: MemberExport = {
      header: ['Vorname', 'Kontoinhaber', 'IBAN'],
      rows: [['Max', 'gesperrt', 'gesperrt']],
      bank: [await envelopeFor({ iban: 'DE89370400440532013000', account_holder: 'Max Mustermann' }, kp.publicKey)],
    }
    expect(await fillVaultColumns(data, null)).toEqual([['Max', 'gesperrt', 'gesperrt']])
  })

  it('setzt bei entsperrtem Tresor Kontoinhaber und IBAN ein', async () => {
    const kp = await generateGroupKeypair()
    const other = await generateGroupKeypair()
    const data: MemberExport = {
      header: ['Vorname', 'Kontoinhaber', 'IBAN'],
      rows: [['Max', 'gesperrt', 'gesperrt'], ['Erika', '', ''], ['Eva', 'gesperrt', 'gesperrt']],
      bank: [
        await envelopeFor({ iban: 'DE89370400440532013000', account_holder: 'Max Mustermann' }, kp.publicKey),
        null,
        await envelopeFor({ iban: 'DE02120300000000202051', account_holder: 'Eva' }, other.publicKey),
      ],
    }
    expect(await fillVaultColumns(data, kp.privateKey)).toEqual([
      ['Max', 'Max Mustermann', 'DE89370400440532013000'],
      ['Erika', '', ''],
      ['Eva', EXPORT_VAULT_UNREADABLE, EXPORT_VAULT_UNREADABLE],
    ])
  })

  it('quotet Felder mit Trennzeichen, Anführungszeichen und Umbrüchen', () => {
    expect(toCsv(['A', 'B'], [['x;y', 'sag "hi"'], ['a\nb', 'ok']])).toBe(
      '﻿A;B\r\n"x;y";"sag ""hi"""\r\n"a\nb";ok\r\n',
    )
  })

  it('entschärft Zellen, die Excel als Formel lesen würde', () => {
    expect(toCsv(['A'], [['=HYPERLINK("x")'], ['+1'], ['-2'], ['@a'], ['normal']])).toBe(
      '\uFEFFA\r\n"\'=HYPERLINK(""x"")"\r\n\'+1\r\n\'-2\r\n\'@a\r\nnormal\r\n',
    )
  })
})
