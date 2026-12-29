import { useSyncExternalStore } from 'react'
import { getState, subscribe } from '../lib/chatE2ee/session'

// Zustand der Chat-Verschlüsselung für die Oberfläche.
export function useChatE2ee() {
  return useSyncExternalStore(subscribe, getState)
}
