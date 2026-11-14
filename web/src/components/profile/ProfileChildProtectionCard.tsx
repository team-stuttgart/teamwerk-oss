import { useCallback, useEffect, useState } from 'react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { SECTION_TITLE } from '../../lib/typography'
import { Card } from '../ui'
import ChildProtectionStatus from '../ChildProtectionStatus'
import { KINDS, KIND_LABEL, itemFor, type ChildProtectionItem } from '../../lib/childProtection'

interface Own {
  required: boolean
  items: ChildProtectionItem[]
}

/** Eigener Stand der Kinderschutz-Nachweise, nur lesend. Ohne Pflicht und ohne Einträge unsichtbar. */
export default function ProfileChildProtectionCard() {
  const [own, setOwn] = useState<Own | null>(null)

  const load = useCallback(() => {
    api.get<Own>('/me/child-protection')
      .then(res => setOwn(res.data))
      .catch(() => setOwn(null))
  }, [])
  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'child-protection') load() })

  if (!own || (!own.required && own.items.length === 0)) return null
  return (
    <Card className="p-6 mt-6">
      <h2 className={`${SECTION_TITLE} mb-1`}>Kinderschutz</h2>
      <p className="text-sm text-brand-text-muted mb-4">
        Deine Nachweise für die Arbeit mit Kindern und Jugendlichen. Eingetragen werden sie von der Vereinsverwaltung.
      </p>
      <ul className="space-y-2">
        {KINDS.map(k => (
          <li key={k} className="flex items-center justify-between gap-3">
            <span className="text-sm text-brand-text">{KIND_LABEL[k]}</span>
            <ChildProtectionStatus item={itemFor(own.items, k)} />
          </li>
        ))}
      </ul>
    </Card>
  )
}
