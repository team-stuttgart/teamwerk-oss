#!/usr/bin/env python3
"""gen-icons.py — erzeugt den neutralen Standard-Logo- und Icon-Satz von TeamWERK.

Quelle der Wahrheit ist die Geometrie unten (ein Ball auf dunklem Grund); daraus
entstehen das SVG-Logo und alle PNG-Icons. Eine Instanz ersetzt sie zur Laufzeit
über INSTANCE_ASSETS_DIR (siehe docs/agent/05-frontend.md), ohne Neubau.

Voraussetzung: Pillow (`python3 -m pip install pillow`).

Mit --out DIR [--ink RRGGBB] [--accent RRGGBB] entsteht stattdessen ein
Instanz-Satz für INSTANCE_ASSETS_DIR (DIR/logo.svg, DIR/icons/*.png), z. B. für
die Beispielinstanzen unter examples/instanzen/.

Erzeugt:
  web/public/logo.svg                     Logo (Login, Seitenleiste, Favicon)
  web/public/icons/icon-192.png           PWA-Icon, Push-Icon
  web/public/icons/icon-512.png           PWA-Icon
  web/public/icons/icon-maskable-512.png  Android maskable (weißer Grund, Ball in der Safe-Zone)
  web/public/icons/apple-touch-icon.png   iOS-Homescreen (180 px, vollflächig)
  web/public/icons/badge-96.png           Android-Notification-Badge (nur Alpha)
  internal/mailer/assets/icon-192.png     Logo im Kopf der HTML-Mails
"""
import argparse
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
DARK = (0x0F, 0x17, 0x2A, 255)  # brand-ink
BALL = (0x2D, 0xD4, 0xBF, 255)  # brand-accent
SCALE = 4  # Supersampling für weiche Kanten

# Geometrie auf einer 512er-Fläche.
RADIUS_CORNER = 96
BALL_R = 168
SEAM_RX = 84  # Halbachse der Längsnaht
SEAM_W = 16


def hexcolor(h: str) -> str:
    return "#%02X%02X%02X" % h[:3]


def svg() -> str:
    c = 256
    return f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" role="img" aria-label="TeamWERK">
  <rect width="512" height="512" rx="{RADIUS_CORNER}" fill="{hexcolor(DARK)}"/>
  <circle cx="{c}" cy="{c}" r="{BALL_R}" fill="{hexcolor(BALL)}"/>
  <g fill="none" stroke="{hexcolor(DARK)}" stroke-width="{SEAM_W}" stroke-linecap="round">
    <ellipse cx="{c}" cy="{c}" rx="{SEAM_RX}" ry="{BALL_R}"/>
    <line x1="{c - BALL_R}" y1="{c}" x2="{c + BALL_R}" y2="{c}"/>
  </g>
</svg>
"""


def ball(draw: ImageDraw.ImageDraw, cx: float, cy: float, r: float, fill, seam) -> None:
    """Ball mit Nähten; Maße relativ zum Radius wie im SVG."""
    k = r / BALL_R
    w = max(1, round(SEAM_W * k))
    draw.ellipse((cx - r, cy - r, cx + r, cy + r), fill=fill)
    draw.ellipse((cx - SEAM_RX * k, cy - r, cx + SEAM_RX * k, cy + r), outline=seam, width=w)
    draw.line((cx - r, cy, cx + r, cy), fill=seam, width=w)


def render(size: int, kind: str) -> Image.Image:
    s = size * SCALE
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    c = s / 2
    if kind == "logo":  # abgerundetes Quadrat wie das SVG
        d.rounded_rectangle((0, 0, s - 1, s - 1), radius=RADIUS_CORNER * s / 512, fill=DARK)
        ball(d, c, c, BALL_R * s / 512, BALL, DARK)
    elif kind == "maskable":  # Spec android-pwa-icons: weißer Grund, Ball in der 80-%-Safe-Zone
        d.rectangle((0, 0, s, s), fill=(255, 255, 255, 255))
        ball(d, c, c, 0.3 * s, BALL, DARK)
    elif kind == "fullbleed":  # vollflächig dunkel (iOS rundet selbst ab)
        d.rectangle((0, 0, s, s), fill=DARK)
        ball(d, c, c, 0.3 * s, BALL, DARK)
    elif kind == "badge":  # weiße Silhouette, Nähte ausgespart
        ball(d, c, c, 0.46 * s, (255, 255, 255, 255), (0, 0, 0, 0))
    return img.resize((size, size), Image.LANCZOS)


def rgba(h: str):
    h = h.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), 255)


def main() -> None:
    global DARK, BALL
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--out", help="Zielverzeichnis eines Instanz-Satzes (statt web/public)")
    ap.add_argument("--ink", help="Grundton als RRGGBB")
    ap.add_argument("--accent", help="Akzent (Ball) als RRGGBB")
    a = ap.parse_args()
    if a.ink:
        DARK = rgba(a.ink)
    if a.accent:
        BALL = rgba(a.accent)
    public = Path(a.out).resolve() if a.out else ROOT / "web" / "public"
    public.mkdir(parents=True, exist_ok=True)
    (public / "logo.svg").write_text(svg(), encoding="utf-8")
    icons = public / "icons"
    icons.mkdir(parents=True, exist_ok=True)
    outputs = {
        icons / "icon-192.png": (192, "logo"),
        icons / "icon-512.png": (512, "logo"),
        icons / "icon-maskable-512.png": (512, "maskable"),
        icons / "apple-touch-icon.png": (180, "fullbleed"),
        icons / "badge-96.png": (96, "badge"),
    }
    if not a.out:
        outputs[ROOT / "internal" / "mailer" / "assets" / "icon-192.png"] = (192, "logo")
    for path, (size, kind) in outputs.items():
        render(size, kind).save(path, optimize=True)
        print(f"  {path}")


if __name__ == "__main__":
    main()
