"""Ergänzt die synthetische Demo-DB um alles, was nur die Schulungsfolien brauchen.

Aufruf: python3 -I seed_schulung.py <demo.db> <ids.json> <store-dir>

Läuft nach docs/ui-matchday/seed.py (erfundener Verein, Personas vorstand@ und
trainer@beispiel.de). Legt an, alles erfunden:

  - Videos mehrerer Teams in den Zuständen fertig, in Konvertierung, in der Warteschlange
  - Analysen der TeamWERK-VideoAnalyse an zwei Videos (Platzhalter-ZIP)
  - Platzhalter-Downloads für TeamWERK-VideoEncoder und TeamWERK-VideoAnalyse (Menü „Apps“)
  - ein Videobild: gezeichnetes Handballfeld mit Punkten statt Spielern, kein echtes Material

<store-dir> ist der Speicher des Demo-Servers (videos/, video-analyses/,
video-encoder/, videoanalyse/). Ergänzt <ids.json> um die IDs der neuen Folien.
"""
import hashlib
import io
import json
import math
import os
import sqlite3
import struct
import subprocess
import sys
import zipfile
import zlib

DB, IDS, STORE = sys.argv[1], sys.argv[2], sys.argv[3]
if "/var/lib/teamwerk" in os.path.abspath(DB) or "/var/lib/teamwerk" in os.path.abspath(STORE):
    sys.exit("seed_schulung.py: verweigert — Pfad zeigt auf das Prod-Verzeichnis")

db = sqlite3.connect(DB)
ids = json.load(open(IDS))
one = lambda sql, *a: (db.execute(sql, a).fetchone() or [None])[0]

season = one("SELECT id FROM seasons WHERE is_active=1")
trainer_u = one("SELECT id FROM users WHERE email='trainer@beispiel.de'")
vorstand_u = one("SELECT id FROM users WHERE email='vorstand@beispiel.de'")
team = {n: one("SELECT id FROM teams WHERE name=?", n) for n in
        ("Herren männlich", "Herren männlich 2", "Damen weiblich", "D-Jugend männlich")}


def past_game(team_id, nth=0):
    """Das nth-jüngste vergangene Spiel eines Teams (Datum, Gegner, ID)."""
    return db.execute("""SELECT g.date, g.opponent, g.id, g.is_home FROM games g
                         JOIN game_teams gt ON gt.game_id=g.id
                         WHERE gt.team_id=? AND g.date < date('now') AND g.is_training=0
                         ORDER BY g.date DESC LIMIT 1 OFFSET ?""", (team_id, nth)).fetchone()


# --- Videobild: Handballfeld von oben, 1280x720, als PNG ohne Zusatzbibliothek --
W, H = 1280, 720
PX = 30                           # Pixel je Meter (Feld 40 x 20 m)
X0, Y0 = (W - 40 * PX) // 2, (H - 20 * PX) // 2
WOOD, COURT, AREA, LINE = (201, 154, 98), (46, 94, 158), (38, 78, 134), (245, 245, 245)
HOME, AWAY = (220, 60, 50), (250, 204, 21)
# Spielerpunkte in Metern (x 0..40, y 0..20): Heim greift nach rechts an
DOTS = [(HOME, p) for p in ((30.5, 4.5), (28, 9), (29, 13.5), (31.5, 17), (33.5, 7.5), (34.5, 12.5))] + \
       [(AWAY, p) for p in ((34.2, 3.8), (33, 7), (32.6, 10.3), (33, 13.6), (34.2, 16.6), (31.5, 10.5))] + \
       [(HOME, (3.5, 10)), (AWAY, (39.3, 10))]


def court_png():
    def dist_area(mx, my, goal_x):
        """Abstand in m zur Torlinie zwischen den Pfosten (3 m breit, mittig)."""
        dy = 0.0 if 8.5 <= my <= 11.5 else min(abs(my - 8.5), abs(my - 11.5))
        return math.hypot(mx - goal_x, dy)

    rows = []
    t = 0.09  # halbe Linienbreite in m
    for y in range(H):
        row = bytearray([0])
        my = (y - Y0) / PX
        for x in range(W):
            mx = (x - X0) / PX
            if not (0 - t <= mx <= 40 + t and 0 - t <= my <= 20 + t):
                c = WOOD
            else:
                goal_x = 0.0 if mx < 20 else 40.0
                da = dist_area(mx, my, goal_x)
                c = AREA if da <= 6 else COURT
                edge = min(abs(mx), abs(mx - 40), abs(my), abs(my - 20))
                if (edge <= t or abs(mx - 20) <= t or abs(da - 6) <= t
                        or (abs(da - 9) <= t and int((mx + my) * 2.5) % 2 == 0)
                        or (abs(abs(mx - goal_x) - 7) <= t and abs(my - 10) <= 0.5)):
                    c = LINE
            row += bytes(c)
        rows.append(bytes(row))
    img = bytearray().join(rows)
    for color, (mx, my) in DOTS:  # Punkte mit weißem Rand
        cx, cy = X0 + mx * PX, Y0 + my * PX
        for y in range(int(cy) - 14, int(cy) + 15):
            for x in range(int(cx) - 14, int(cx) + 15):
                d = math.hypot(x - cx, y - cy)
                if d <= 13:
                    i = y * (W * 3 + 1) + 1 + x * 3
                    img[i:i + 3] = bytes(color if d <= 10.5 else LINE)

    def chunk(kind, data):
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))
    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", W, H, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(bytes(img), 6)) + chunk(b"IEND", b""))


png = os.path.join(STORE, "court.png")
with open(png, "wb") as fh:
    fh.write(court_png())

DURATION = 62 * 60  # angezeigte Länge: ein Spiel mit Pausen


def hls(vid):
    """Standbild als HLS-Video (stumm, 2 Bilder/s) in videos/processed/<vid>/."""
    base = os.path.join(STORE, "videos", "processed", str(vid))
    out = os.path.join(base, "720p")
    os.makedirs(out, exist_ok=True)
    subprocess.run(["ffmpeg", "-y", "-v", "error", "-loop", "1", "-framerate", "2", "-i", png,
                    "-f", "lavfi", "-i", "anullsrc=r=44100:cl=mono", "-t", str(DURATION),
                    "-c:v", "libx264", "-tune", "stillimage", "-profile:v", "high", "-pix_fmt", "yuv420p",
                    "-g", "12", "-c:a", "aac", "-b:a", "32k", "-f", "hls", "-hls_time", "6",
                    "-hls_playlist_type", "vod", "-hls_segment_filename", os.path.join(out, "seg_%04d.ts"),
                    os.path.join(out, "index.m3u8")], check=True)
    codecs = "avc1.640020,mp4a.40.2"
    with open(os.path.join(base, "master.m3u8"), "w") as fh:
        fh.write("#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-INDEPENDENT-SEGMENTS\n"
                 f'#EXT-X-STREAM-INF:BANDWIDTH=2500000,RESOLUTION=1280x720,CODECS="{codecs}"\n720p/index.m3u8\n')
    return codecs


# --- Videos -------------------------------------------------------------------
# Das Video aus seed.py (Herren, Heimsieg) bekommt das Feld als Bild und die volle Länge.
v1 = ids["video"]
c = hls(v1)
db.execute("UPDATE videos SET codecs=?, duration_sec=?, size_bytes=?, disk_bytes=? WHERE id=?",
           (c, DURATION, 3_480_000_000, 1_610_000_000, v1))


def video(title, desc, team_id, game, status, size, disk, hours_ago, ready=True):
    vid = db.execute("""INSERT INTO videos (title, description, team_id, season_id, game_id, status, size_bytes,
                        duration_sec, disk_bytes, created_by, created_at, ready_at)
                        VALUES (?,?,?,?,?,?,?,?,?,?, datetime('now', ?), ?)""",
                     (title, desc, team_id, season, game[2] if game else None, status, size,
                      DURATION if status == "ready" else None, disk if status == "ready" else None, trainer_u,
                      f"-{hours_ago} hours", None)).lastrowid
    if status == "ready":
        db.execute("UPDATE videos SET ready_at=datetime(created_at, '+40 minutes'), codecs=? WHERE id=?",
                   (hls(vid) if ready else "avc1.640020,mp4a.40.2", vid))
    return vid


g_d1 = past_game(team["Damen weiblich"])
g_dj = past_game(team["D-Jugend männlich"])
g_h1b = past_game(team["Herren männlich"], 1)
v_d1 = video(f"Damen gegen {g_d1[1]}", "Ganzes Spiel, Kamera Tribüne", team["Damen weiblich"], g_d1,
             "ready", 2_950_000_000, 1_420_000_000, 30)
v_dj = video(f"D-Jugend gegen {g_dj[1]}", "", team["D-Jugend männlich"], g_dj,
             "ready", 1_700_000_000, 890_000_000, 50, ready=False)
# Der Video-Worker des Demo-Servers setzt beim Start „processing“ auf „queued“ zurück und würde
# die Videos ohne Rohdatei als fehlgeschlagen markieren. Darum: das älteste wartende Video meldet
# eine riesige Größe, der Worker findet zu wenig Platz und schläft eine Stunde. Den sichtbaren
# Zustand setzt build.sh erst nach dem Start (after-start.sql).
v_h1b = video(f"Herren gegen {g_h1b[1]}", "Zweite Halbzeit", team["Herren männlich"], g_h1b,
              "queued", 9 * 10**18, None, 1)
v_q = video("Training Abwehr 6:0", "Trainingsaufnahme", team["Herren männlich"], None,
            "queued", 800_000_000, None, 0)
with open(os.path.join(os.path.dirname(IDS), "after-start.sql"), "w") as fh:
    fh.write(f"UPDATE videos SET status='processing', size_bytes=1900000000 WHERE id={v_h1b};\n")

# --- Analysen (TeamWERK-VideoAnalyse) ------------------------------------------
adir = os.path.join(STORE, "video-analyses")
os.makedirs(adir, exist_ok=True)
for vid, ago in ((v1, "-20 hours"), (v_d1, "-6 hours")):
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w") as z:
        z.writestr("analysis.json", json.dumps({"format_version": 1, "hinweis": "Platzhalter der Schulungs-Demo"}))
    data = buf.getvalue()
    with open(os.path.join(adir, f"{vid}.zip"), "wb") as fh:
        fh.write(data)
    db.execute("""INSERT INTO video_analyses (video_id, size_bytes, unpacked_bytes, format_version, spielwerk_version,
                  sha256, uploaded_by, uploaded_at) VALUES (?,?,?,?,?,?,?, datetime('now', ?))""",
               (vid, len(data), 2048, 1, "0.3.1", hashlib.sha256(data).hexdigest(), trainer_u, ago))

# --- Downloads im Menü „Apps“ (leere Platzhalter in Releasegröße) ---------------
for sub, version, files in (
        ("video-encoder", "1.91.0", (("teamwerk-videoencoder-1.91.0-macos.dmg", 61_000_000),
                                     ("teamwerk-videoencoder-1.91.0-windows-x64.exe", 74_000_000),
                                     ("teamwerk-videoencoder-1.91.0-ffmpeg-licenses-macos.zip", 90_000),
                                     ("teamwerk-videoencoder-1.91.0-ffmpeg-licenses-windows.zip", 90_000))),
        ("videoanalyse", "0.3.1", (("teamwerk-videoanalyse-0.3.1-macos-arm64.zip", 182_000_000),
                                   ("teamwerk-videoanalyse-0.3.1-macos-x64.zip", 190_000_000),
                                   ("teamwerk-videoanalyse-0.3.1-windows-x64.zip", 201_000_000)))):
    d = os.path.join(STORE, sub)
    os.makedirs(d, exist_ok=True)
    with open(os.path.join(d, "VERSION"), "w") as fh:
        fh.write(version + "\n")
    for name, size in files:
        with open(os.path.join(d, name), "wb") as fh:
            fh.truncate(size)  # dünn belegt: Größe stimmt, Platte bleibt leer

# --- Beitragslauf: Sätze, Mandate, Bankdaten (Bankdaten nur als undurchsichtiger Platzhalter) --
for kat, cent in (("aktiv_ohne", 18000), ("aktiv_mit", 12000), ("passiv", 4800)):  # Spalte betrag_eur hält Cent
    db.execute("INSERT INTO beitrags_saetze (kategorie, betrag_eur, valid_from) VALUES (?,?,'2025-07-01')", (kat, cent))
# Drei Mitglieder bleiben unvollständig, damit die Hinweise des Beitragslaufs zu sehen sind.
members = [r[0] for r in db.execute("SELECT id FROM members WHERE status IN ('aktiv','verletzt','passiv') ORDER BY id")]
for i, mid in enumerate(members):
    if i % 13 == 5:
        continue
    db.execute("UPDATE members SET sepa_mandat=1, sepa_mandat_date='2024-09-01', sepa_mandat_path='demo-mandat.pdf' "
               "WHERE id=?", (mid,))
    if i % 11 != 7:
        db.execute("INSERT INTO member_sensitive (member_id, ciphertext, dek_enc_vorstand) VALUES (?,?,?)",
                   (mid, "demo-platzhalter", "demo-platzhalter"))

# --- Dienstplan-Vorlage für Heimspiele -------------------------------------------
duty = {n: one("SELECT id FROM duty_types WHERE name=? ORDER BY id LIMIT 1", n)
        for n in ("Hallenaufbau", "Kampfgericht", "Kasse", "Bewirtung")}
tpl = db.execute("INSERT INTO game_templates (name, duration_minutes, is_active, template_type) "
                 "VALUES ('Heimspiel Standard', 90, 1, 'heim')").lastrowid
for i, (name, anchor, off, slots, aud) in enumerate((
        ("Hallenaufbau", "start", -60, 2, None), ("Kampfgericht", "start", -15, 2, None),
        ("Kasse", "start", -45, 1, None), ("Bewirtung", "start", -45, 2, None))):
    db.execute("""INSERT INTO game_template_items (template_id, duty_type_id, anchor, offset_minutes, slots_count,
                  sort_order, audiences) VALUES (?,?,?,?,?,?,?)""", (tpl, duty[name], anchor, off, slots, i, aud))

db.commit()
ids.update({"video": v1, "video_d1": v_d1, "video_processing": v_h1b,
            "chat_conv": one("SELECT id FROM conversations WHERE name='Herren 1'")})
with open(IDS, "w") as fh:
    json.dump(ids, fh, indent=2)
print(f"seed_schulung.py: Videos {v1}, {v_d1}, {v_dj}, {v_h1b}, {v_q}; Analysen an {v1} und {v_d1}")
