import type { Poll } from '../pages/ChatPage'

/**
 * applyOptimisticSelection berechnet aus der aktuellen Umfrage und der neuen
 * vollständigen Auswahl (design.md §2 — PUT setzt immer die vollständige
 * Auswahl, kein Toggle) das erwartete Ergebnis, ohne auf die Server-Antwort
 * zu warten. Die `voters`-Namenslisten je Option bleiben unangetastet: die
 * Karte zeigt sie nicht (nur Zahl/Balken/eigene Auswahl), ChatPollVotesModal
 * lädt sie bei Bedarf frisch über GET .../poll — ein hier erfundener Name
 * wäre ohnehin nur geraten, da der Client den eigenen Anzeigenamen nicht
 * kennt.
 */
export function applyOptimisticSelection(poll: Poll, newSelectedIds: number[]): Poll {
  const hadAnySelection = poll.options.some((o) => o.voted)
  const willHaveAnySelection = newSelectedIds.length > 0
  const options = poll.options.map((o) => {
    const willBeVoted = newSelectedIds.includes(o.id)
    if (willBeVoted === o.voted) return o
    return { ...o, voted: willBeVoted, count: o.count + (willBeVoted ? 1 : -1) }
  })
  const voterCount =
    hadAnySelection === willHaveAnySelection
      ? poll.voterCount
      : poll.voterCount + (willHaveAnySelection ? 1 : -1)
  return { ...poll, options, voterCount }
}
