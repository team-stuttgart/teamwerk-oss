import { useEffect, useEffectEvent, useRef, useState } from 'react'
import { decodeQR } from 'qr/decode.js'

const INTERVAL_MS = 120
const MAX_SIDE = 640 // genügt für den Code und hält ältere Handys flüssig

function cameraError(e: unknown): string {
  const name = e instanceof Error ? e.name : ''
  if (name === 'NotAllowedError') return 'Die Kamera ist nicht freigegeben. Erlaube sie in den Einstellungen des Browsers oder vergleiche die Ziffern.'
  if (name === 'NotFoundError') return 'Dieses Gerät hat keine Kamera. Vergleiche stattdessen die Ziffern.'
  return 'Die Kamera lässt sich nicht öffnen. Vergleiche stattdessen die Ziffern.'
}

/**
 * Kamerabild, das den ersten gefundenen QR-Code meldet. Die Bilder bleiben auf
 * dem Gerät. Eigene Bibliothek statt BarcodeDetector: Safari kennt ihn nicht.
 */
export default function ChatQrScanner({ onResult }: { onResult: (text: string) => void }) {
  const video = useRef<HTMLVideoElement>(null)
  const [error, setError] = useState('')
  const report = useEffectEvent(onResult)

  useEffect(() => {
    let alive = true
    let stream: MediaStream | null = null
    let timer = 0
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d', { willReadFrequently: true })

    const scan = () => {
      const v = video.current
      if (!alive || !v || !ctx) return
      if (v.readyState >= v.HAVE_CURRENT_DATA && v.videoWidth > 0) {
        const f = Math.min(1, MAX_SIDE / Math.max(v.videoWidth, v.videoHeight))
        canvas.width = Math.round(v.videoWidth * f)
        canvas.height = Math.round(v.videoHeight * f)
        ctx.drawImage(v, 0, 0, canvas.width, canvas.height)
        let text = ''
        try {
          text = decodeQR(ctx.getImageData(0, 0, canvas.width, canvas.height), { timeLimit: 60 })
        } catch {
          // In diesem Bild ist kein lesbarer Code.
        }
        if (text) {
          alive = false
          report(text)
          return
        }
      }
      timer = window.setTimeout(scan, INTERVAL_MS)
    }

    const open = async () => {
      try {
        // Ohne HTTPS fehlt mediaDevices ganz; der TypeError landet unten.
        const s = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' }, audio: false })
        const v = video.current
        if (!alive || !v) {
          s.getTracks().forEach((t) => t.stop())
          return
        }
        stream = s
        v.srcObject = s
        await v.play()
        scan()
      } catch (e) {
        if (alive) setError(cameraError(e))
      }
    }
    void open()

    return () => {
      alive = false
      window.clearTimeout(timer)
      stream?.getTracks().forEach((t) => t.stop())
    }
  }, [])

  if (error) {
    return (
      <p role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
        {error}
      </p>
    )
  }
  return (
    <video
      ref={video}
      muted
      playsInline
      aria-label="Kamerabild"
      className="block w-full aspect-square object-cover bg-brand-ink"
    />
  )
}
