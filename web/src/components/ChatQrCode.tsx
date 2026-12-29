import { useMemo } from 'react'
import encodeQR from 'qr'

/** QR-Code zum Abscannen durch das Gegenüber. Lazy laden: bringt die QR-Bibliothek mit. */
export default function ChatQrCode({ text, label = 'QR-Code der Sicherheitsnummer' }: { text: string; label?: string }) {
  const { size, path } = useMemo(() => {
    // border: 4 Module Ruhezone, sonst finden manche Kameras den Code nicht.
    const rows = encodeQR(text, 'raw', { ecc: 'medium', border: 4 })
    return {
      size: rows.length,
      path: rows.flatMap((row, y) => row.map((on, x) => (on ? `M${x} ${y}h1v1h-1z` : ''))).join(''),
    }
  }, [text])
  return (
    <svg
      viewBox={`0 0 ${size} ${size}`}
      role="img"
      aria-label={label}
      shapeRendering="crispEdges"
      className="block mx-auto w-full max-w-56 bg-white"
    >
      <path d={path} className="fill-brand-ink" />
    </svg>
  )
}
