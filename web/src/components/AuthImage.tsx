import { useEffect, useRef, useState } from "react";
import { api } from "../lib/api";
import { decryptMediaBlob } from "../lib/chatE2ee/media";

// AuthImage lädt ein JWT-geschütztes Bild per axios (Bearer kommt automatisch mit)
// als Blob und zeigt es über eine Object-URL an. Nötig, weil <img src> keine
// Authorization-Header sendet. Muster wie ReportImage in MatchReportFormPage.
//
// Um Layout-Shifts zu vermeiden (relevant im Chat-Verlauf, wo Bild-Loads sonst
// die Scroll-Position verschieben) gilt eine Zwei-Wege-Strategie:
//
// 1. **Bevorzugt**: naturalWidth/naturalHeight kommen vom Server (aus der
//    media-Tabelle, per Upload-Probe befüllt) → aspect-ratio ab dem ersten
//    Frame gesetzt, kein Client-Preload nötig, KEIN Shift.
// 2. **Fallback**: fehlen die Server-Dims (Bestand vor Backfill, unlesbarer
//    Header, andere AuthImage-Aufrufer), wird das geladene Blob per `Image()`
//    lokal gemessen und aspect-ratio nachträglich gesetzt. Ein einmaliger
//    Placeholder→Bild-Shift bleibt möglich, wird aber danach eingefroren.
//
// Speicher (chat-lesestand): Hängt die Box nicht am Bild (Server-Dims oder
// `fill`), lädt das Bild erst in der Nähe des Sichtbereichs und gibt die
// Object-URL samt dekodiertem Bild weit außerhalb wieder frei — Platzhalter und
// Bild haben dieselbe Box, es springt nichts. Beim Zurückscrollen lädt es neu
// (ETag → 304, kein erneuter Download). Ohne bekannte Box laden Bilder wie
// bisher sofort und bleiben geladen.

// Ladezone und (größere) Freigabezone um den Scroll-Container, in Höhen des
// Containers. Die Lücke dazwischen verhindert Laden/Freigeben im Wechsel.
const LOAD_MARGIN = "150% 0px";
const RELEASE_MARGIN = "400% 0px";

// Nächster scrollender Vorfahre. IntersectionObserver beschneidet am
// Scroll-Container, bevor der rootMargin des Viewports greift — ein Rand
// wirkt nur, wenn der Container selbst die Wurzel ist.
function scrollRoot(el: Element): Element | null {
  for (let p = el.parentElement; p; p = p.parentElement) {
    const oy = getComputedStyle(p).overflowY;
    if (oy === "auto" || oy === "scroll") return p;
  }
  return null;
}

// Ein geteiltes Beobachter-Paar je Scroll-Container statt zweier Observer je
// Bild: lange Verläufe hätten sonst Hunderte, und jeder Wechsel Platzhalter ↔
// Bild baute sie neu.
type Zone = {
  load: IntersectionObserver;
  release: IntersectionObserver;
  subs: Map<Element, (near: boolean) => void>;
};
const zones = new Map<Element | null, Zone>();

function watchNear(
  el: Element,
  root: Element | null,
  onNear: (near: boolean) => void,
): () => void {
  let zone = zones.get(root);
  if (!zone) {
    const subs = new Map<Element, (near: boolean) => void>();
    const notify =
      (want: boolean) => (entries: IntersectionObserverEntry[]) => {
        for (const e of entries)
          if (e.isIntersecting === want) subs.get(e.target)?.(want);
      };
    zone = {
      subs,
      load: new IntersectionObserver(notify(true), {
        root,
        rootMargin: LOAD_MARGIN,
      }),
      release: new IntersectionObserver(notify(false), {
        root,
        rootMargin: RELEASE_MARGIN,
      }),
    };
    zones.set(root, zone);
  }
  const z = zone;
  z.subs.set(el, onNear);
  z.load.observe(el);
  z.release.observe(el);
  return () => {
    z.subs.delete(el);
    z.load.unobserve(el);
    z.release.unobserve(el);
    if (z.subs.size === 0) {
      z.load.disconnect();
      z.release.disconnect();
      zones.delete(root);
    }
  };
}

export default function AuthImage({
  url,
  alt,
  className,
  onClick,
  naturalWidth,
  naturalHeight,
  fill = false,
}: {
  url: string;
  alt?: string;
  className?: string;
  onClick?: () => void;
  naturalWidth?: number;
  naturalHeight?: number;
  // fill: die Geometrie bestimmt der umgebende Container (Album-Kachel mit
  // fester Größe, object-cover). Dann ist weder ein Probe noch eine eigene
  // Breite nötig — die Box hängt nie am Ladezustand.
  fill?: boolean;
}) {
  const [src, setSrc] = useState<string | null>(null);
  const [probedDims, setProbedDims] = useState<{ w: number; h: number } | null>(
    null,
  );
  const [error, setError] = useState(false);

  const serverDims =
    naturalWidth && naturalHeight
      ? { w: naturalWidth, h: naturalHeight }
      : null;

  // Nur mit fester Box darf das Laden am Sichtbereich hängen.
  const lazy =
    (fill || serverDims !== null) &&
    typeof IntersectionObserver !== "undefined";
  const [near, setNear] = useState(!lazy);
  const [el, setEl] = useState<Element | null>(null);

  // Der Scroll-Container einer Instanz ändert sich nicht: einmal ermitteln.
  const rootRef = useRef<Element | null | undefined>(undefined);
  useEffect(() => {
    if (!lazy || !el) return;
    if (rootRef.current === undefined) rootRef.current = scrollRoot(el);
    return watchNear(el, rootRef.current, setNear);
  }, [lazy, el]);

  const active = near || !lazy;

  // Neue Quelle: Zustand der alten beim Rendern verwerfen, nicht erst im Effekt
  // (sonst ein Frame mit dem alten Bild bzw. Fehler).
  const loadKey = `${url}|${naturalWidth}|${naturalHeight}|${fill}|${active}`;
  const [shownKey, setShownKey] = useState(loadKey);
  if (shownKey !== loadKey) {
    setShownKey(loadKey);
    setError(false);
    setSrc(null);
    setProbedDims(null);
  }

  useEffect(() => {
    let cancelled = false;
    let objectUrl: string | null = null;
    if (!active) return;
    api
      .get(url, { responseType: "blob" })
      .then((res) => decryptMediaBlob(url, res.data as Blob))
      .then((blob) => {
        if (cancelled) return;
        const created = URL.createObjectURL(blob);
        objectUrl = created;
        // Server-Dims vorhanden oder Container-Geometrie → Blob direkt
        // anzeigen, kein Preload nötig.
        if (fill || (naturalWidth && naturalHeight)) {
          setSrc(created);
          return;
        }
        // Sonst: lokal messen, dann anzeigen.
        const probe = new Image();
        probe.onload = () => {
          if (cancelled) return;
          setProbedDims({ w: probe.naturalWidth, h: probe.naturalHeight });
          setSrc(created);
        };
        probe.onerror = () => {
          if (cancelled) return;
          setError(true);
        };
        probe.src = created;
      })
      .catch(() => {
        if (!cancelled) setError(true);
      });
    return () => {
      cancelled = true;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [url, naturalWidth, naturalHeight, fill, active]);

  if (error) {
    return (
      <div ref={setEl} className="text-xs text-brand-text-muted py-2">
        Bild nicht verfügbar
      </div>
    );
  }

  const dims = serverDims ?? probedDims;
  // Bei bekannten Dimensionen bekommen Platzhalter UND <img> dieselbe explizite
  // Breite plus aspect-ratio — die Layout-Box hängt dann ausschließlich an CSS,
  // nicht am Ladezustand der Bilddaten. Zwei Gründe, beide gemessen:
  //
  // 1. Platzhalter: Die Chat-Sprechblase ist ein Flex-Kind mit items-start/-end
  //    (shrink-to-fit), ihre Breite ist die max-content-Breite ihrer Kinder. Ein
  //    leerer div trägt dazu 0 bei — die Blase kollabiert aufs Padding, und
  //    aspect-ratio auf 0 px Breite ist 0 px Höhe (24×16 px statt 344×262 px, in
  //    Chromium UND WebKit).
  // 2. <img>: Ohne explizite Breite bemisst sich der <img> an seiner intrinsischen
  //    Größe — und die ist bei einer frisch gesetzten Blob-URL noch NICHT bekannt:
  //    die Daten kommen erst in einem späteren Task (`complete=false`,
  //    naturalWidth=0, gemessen synchron im Einfüge-Moment in Chromium und
  //    WebKit). Der <img> ist deshalb im ersten Layout 0×0, die Blase schrumpft um
  //    die volle Bildhöhe und wächst beim Eintreffen der Daten ohne DOM-Mutation
  //    wieder. Unter iOS Safari (kein CSS scroll-anchoring, `load` feuert erst nach
  //    dem nächsten Paint) ist genau dieses Wachsen oberhalb des Sichtbereichs ein
  //    sichtbarer Sprung pro Bild — der Öffnungs-Anker korrigiert erst einen Frame
  //    später. Mit width + aspect-ratio ist die Box vor, während und nach dem
  //    Laden identisch.
  //
  // Das `max-w-full` (bzw. `max-w-xs`) aus der className deckelt Platzhalter und
  // Bild identisch auf die Blasenbreite; `min-width` taugt dafür nicht (gewinnt in
  // CSS über `max-width`, die Blase liefe über).
  const style = fill
    ? {}
    : dims
    ? { aspectRatio: `${dims.w} / ${dims.h}`, width: `${dims.w}px` }
    : { minHeight: "6rem" };

  if (!src) {
    return (
      <div
        ref={setEl}
        className={`${className ?? ""} bg-brand-surface-card animate-pulse`}
        style={style}
        aria-busy="true"
      />
    );
  }
  return (
    <img
      ref={setEl}
      src={src}
      alt={alt ?? ""}
      className={className}
      style={style}
      onClick={onClick}
    />
  );
}
