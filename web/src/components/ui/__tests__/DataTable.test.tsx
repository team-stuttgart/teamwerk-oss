import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { DataTable, TBODY, Td, Th, Tr } from '../DataTable'
import { TABLE_FRAME, TABLE_ROW, TABLE_TD, TABLE_TH } from '../../../lib/buttonStyles'

function renderTable(onRow?: () => void) {
  return render(
    <DataTable className="hidden sm:block">
      <thead><tr><Th>Name</Th><Th from="md" align="right">Dauer</Th></tr></thead>
      <tbody className={TBODY}>
        <Tr onClick={onRow}><Td strong>Zeile</Td><Td from="md" muted align="right">5</Td></Tr>
      </tbody>
    </DataTable>,
  )
}

describe('DataTable', () => {
  it('rahmt die Tabelle in der Kachel und nimmt Layout-Klassen an', () => {
    const { container } = renderTable()
    const frame = container.firstElementChild as HTMLElement
    for (const c of TABLE_FRAME.split(' ')) expect(frame.className).toContain(c)
    expect(frame.className).toContain('hidden sm:block')
    expect(frame.querySelector('.overflow-x-auto > table.w-full')).not.toBeNull()
  })

  it('Kopf- und Datenzellen kommen aus den Konstanten', () => {
    renderTable()
    const th = screen.getByText('Name')
    for (const c of TABLE_TH.split(' ')) expect(th.className).toContain(c)
    expect(th.className).toContain('text-left')
    const td = screen.getByText('Zeile')
    for (const c of TABLE_TD.split(' ')) expect(td.className).toContain(c)
    expect(td.className).toContain('font-medium')
  })

  it('Spalte erst ab Breakpoint, Ausrichtung und gedämpfte Schrift', () => {
    renderTable()
    expect(screen.getByText('Dauer').className).toMatch(/hidden md:table-cell.*text-right|text-right.*hidden/)
    const td = screen.getByText('5')
    expect(td.className).toContain('md:table-cell')
    expect(td.className).toContain('text-brand-text-muted')
    expect(td.className).not.toMatch(/text-brand-text(\s|$)/)
  })

  it('Zeile: Hover immer, klickbar nur mit onClick', () => {
    const onRow = vi.fn()
    const { unmount } = renderTable(onRow)
    const row = screen.getByText('Zeile').closest('tr') as HTMLElement
    for (const c of TABLE_ROW.split(' ')) expect(row.className).toContain(c)
    expect(row.className).toContain('cursor-pointer')
    fireEvent.click(row)
    expect(onRow).toHaveBeenCalledTimes(1)
    unmount()
    renderTable()
    expect((screen.getByText('Zeile').closest('tr') as HTMLElement).className).not.toContain('cursor-pointer')
  })

  it('card={false} liefert nur Scroll-Container und Tabelle', () => {
    const { container } = render(<DataTable card={false}><tbody><tr><td>x</td></tr></tbody></DataTable>)
    expect((container.firstElementChild as HTMLElement).className).toBe('overflow-x-auto')
  })

  it('card={false}: className gilt für den Scroll-Container, tableClassName für die Tabelle', () => {
    const { container } = render(
      <DataTable card={false} className="hidden sm:block" tableClassName="ui-stand-table"><tbody><tr><td>x</td></tr></tbody></DataTable>,
    )
    const wrap = container.firstElementChild as HTMLElement
    expect(wrap.className).toBe('overflow-x-auto hidden sm:block')
    expect(wrap.querySelector('table')?.className).toContain('ui-stand-table')
  })
})
