import { describe, test, expect } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import TeamFilter from '../TeamFilter'

describe('TeamFilter', () => {
  test('trennt eigene Mannschaften, Kinder und Aushilfe durch Linien', () => {
    const teams = [
      { id: 1, label: 'mB2', group: 0 },
      { id: 2, label: 'wD1', group: 1 },
      { id: 3, label: 'mA2', group: 2 },
    ]
    render(<TeamFilter teams={teams} active={new Set([1, 2, 3])} onToggle={() => {}} compact={false} />)
    fireEvent.click(screen.getByRole('button', { name: 'Mannschafts-Filter' }))
    expect(screen.getAllByRole('separator')).toHaveLength(2)
    expect(screen.getAllByRole('checkbox')).toHaveLength(3)
  })

  test('eine einzige Gruppe ohne Linie', () => {
    const teams = [{ id: 1, label: 'mB2', group: 0 }, { id: 2, label: 'mC1', group: 0 }]
    render(<TeamFilter teams={teams} active={new Set([1, 2])} onToggle={() => {}} compact={false} />)
    fireEvent.click(screen.getByRole('button', { name: 'Mannschafts-Filter' }))
    expect(screen.queryByRole('separator')).toBeNull()
  })
})
