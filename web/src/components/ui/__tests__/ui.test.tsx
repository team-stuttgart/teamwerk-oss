import { afterEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { BottomNav, Button, Chip, HeaderButton, ListRow, PageHeader, RsvpMark, Sheet, Stamp, Tabs } from '..'
import { BTN_PRIMARY, BTN_SECONDARY, HEADER_CTRL, HEADER_PRIMARY, PAGE_HEADER, PAGE_HEADER_TABS, STAMP, STAMP_DANGER } from '../../../lib/buttonStyles'
import { PAGE_TITLE } from '../../../lib/typography'

const has = (el: Element, classes: string) => classes.split(/\s+/).filter(Boolean).every(c => el.classList.contains(c))

describe('zentrale UI-Komponenten', () => {
  it('Button nutzt genau die Konstante und hängt Layout-Klassen an', () => {
    render(<><Button className="w-full">OK</Button><Button variant="secondary">Abbrechen</Button></>)
    expect(has(screen.getByText('OK'), `${BTN_PRIMARY} w-full`)).toBe(true)
    expect(has(screen.getByText('Abbrechen'), BTN_SECONDARY)).toBe(true)
    expect(screen.getByText('OK')).toHaveAttribute('type', 'button')
  })

  it('HeaderButton ohne Beschriftung zeigt nur das Icon', () => {
    render(<HeaderButton tone="primary" iconOnly icon={<span data-testid="ic" />} aria-label="Neu">Neu</HeaderButton>)
    const b = screen.getByRole('button', { name: 'Neu' })
    expect(b.textContent).toBe('')
    expect(has(b, HEADER_PRIMARY)).toBe(true)
  })

  it('Chip spiegelt den Zustand in aria-pressed', () => {
    const onToggle = vi.fn()
    render(<Chip selected={false} onToggle={onToggle}>Spiele</Chip>)
    const c = screen.getByRole('button', { name: 'Spiele' })
    expect(c).toHaveAttribute('aria-pressed', 'false')
    expect(has(c, HEADER_CTRL)).toBe(true)
    fireEvent.click(c)
    expect(onToggle).toHaveBeenCalled()
  })

  it('Tabs markiert den aktiven Tab', () => {
    const onChange = vi.fn()
    render(<Tabs label="Ansicht" value="b" onChange={onChange} items={[{ key: 'a', label: 'A' }, { key: 'b', label: 'B' }]} />)
    expect(screen.getByRole('tab', { name: 'B' })).toHaveAttribute('aria-selected', 'true')
    fireEvent.click(screen.getByRole('tab', { name: 'A' }))
    expect(onChange).toHaveBeenCalledWith('a')
  })

  it('Stamp kombiniert Grundform und Farbsatz', () => {
    render(<Stamp tone="danger">abgesagt</Stamp>)
    expect(has(screen.getByText('abgesagt'), `${STAMP} ${STAMP_DANGER}`)).toBe(true)
  })

  it('ListRow wird mit onClick zum Button', () => {
    const onClick = vi.fn()
    render(<ListRow title="Mitglieder" subtitle="312" onClick={onClick} />)
    fireEvent.click(screen.getByRole('button', { name: /Mitglieder/ }))
    expect(onClick).toHaveBeenCalled()
  })

  it('PageHeader nutzt PAGE_HEADER bzw. PAGE_HEADER_TABS und PAGE_TITLE', () => {
    const { container, rerender } = render(<PageHeader title="Termine" />)
    expect(has(container.firstElementChild!, PAGE_HEADER)).toBe(true)
    expect(has(screen.getByRole('heading', { name: 'Termine' }), PAGE_TITLE)).toBe(true)
    rerender(<PageHeader title="Termine" tabs={<div />} />)
    expect(has(container.firstElementChild!, PAGE_HEADER_TABS)).toBe(true)
  })

  it('Sheet ist ein Dialog mit Titel und schließt per Escape', () => {
    const onClose = vi.fn()
    render(<Sheet open title="Absage" onClose={onClose}>Inhalt</Sheet>)
    expect(screen.getByRole('dialog', { name: 'Absage' })).toBeInTheDocument()
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(onClose).toHaveBeenCalled()
  })

  it('BottomNav: aktiver Eintrag folgt der Route, Unterseiten inklusive', () => {
    render(
      <MemoryRouter initialEntries={['/termine/spiel/42']}>
        <BottomNav fallbackActive="mehr" items={[
          { key: 'start', label: 'Start', to: '/', icon: null, match: ['/'] },
          { key: 'kalender', label: 'Kalender', to: '/termine', icon: null, match: ['/termine', '/kalender'] },
          { key: 'chat', label: 'Chat', to: '/chat', icon: null, badge: 3 },
          { key: 'mehr', label: 'Mehr', icon: null, onClick: () => {} },
        ]} />
      </MemoryRouter>,
    )
    expect(screen.getByRole('link', { name: 'Kalender' })).toHaveAttribute('aria-current', 'page')
    expect(screen.getByRole('link', { name: 'Start' })).not.toHaveAttribute('aria-current')
    expect(screen.getByRole('link', { name: 'Chat, 3 ungelesen' })).toBeInTheDocument()
  })
})

describe('RsvpMark', () => {
  const states = [['yes', 'zugesagt'], ['no', 'abgesagt'], ['maybe', 'vielleicht'], ['none', 'keine Rückmeldung']] as const
  afterEach(() => { delete document.documentElement.dataset.ui })

  it.each(states)('klassisch rendert das bisherige Symbol (%s)', (state, label) => {
    render(<RsvpMark state={state} label={label} classic={<span data-testid="alt">alt</span>} />)
    expect(screen.getByTestId('alt')).toBeInTheDocument()
    expect(document.querySelector('.ui-rsvp-mark')).toBeNull()
  })

  it.each(states)('matchday rendert die Box mit Zustand und Label (%s)', (state, label) => {
    document.documentElement.dataset.ui = 'matchday'
    render(<RsvpMark state={state} label={label} classic={<span data-testid="alt">alt</span>} />)
    const mark = screen.getByRole('img', { name: label })
    expect(mark).toHaveClass('ui-rsvp-mark', `ui-rsvp-mark-${state}`)
    expect(screen.queryByTestId('alt')).toBeNull()
    expect(mark.querySelector('svg') !== null).toBe(state !== 'none')
  })

  it('ohne Label ist die Marke dekorativ', () => {
    document.documentElement.dataset.ui = 'matchday'
    render(<RsvpMark state="yes" classic={null} />)
    expect(document.querySelector('.ui-rsvp-mark')).toHaveAttribute('aria-hidden', 'true')
  })
})
