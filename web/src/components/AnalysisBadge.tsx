import { Activity } from 'lucide-react'
import { fmtAnalysisDate } from '../lib/spielwerkDownloads'

// Hinweis „Analyse vorhanden“ an einem Video (Change spielwerk-analyse). Nur
// brand-*-Tokens, lucide-Icon.
export default function AnalysisBadge({ at }: { at: string }) {
  const date = fmtAnalysisDate(at)
  return (
    <span
      title={`Analyse der TeamWERK-VideoAnalyse vom ${date}`}
      className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium bg-brand-blue/10 text-brand-blue"
    >
      <Activity className="w-3 h-3" aria-hidden="true" />
      Analyse
    </span>
  )
}
