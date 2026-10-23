"""Baut die vboard-Items für das Abnahme-Board aus den Bildpaaren.

Aufruf: python3 -I board.py <build-dir> <shots.txt> <status.txt> <out.json> [filter]
Erzeugt je Task einen Rahmen mit den Bildpaaren (alt links, neu rechts) als
HTML-Kachel. Bilder werden auf 390 px Breite verkleinert (sips, macOS) und als
data-URI eingebettet; eine Kachel bleibt so unter dem 192-KiB-Limit von vboard.
Ausgabe: {"delete": [keys], "items": [...]} – erst löschen, dann anlegen.
"""
import base64, json, os, subprocess, sys

build, shots_file, status_file, out = sys.argv[1:5]
flt = sys.argv[5] if len(sys.argv) > 5 else ''

TITLES = {
    '0': 'Fundament', '1.1': 'Start', '1.2': 'Termine-Liste und Termin-Detail', '1.3': 'Kalender', '1.4': 'Termine-Tabelle',
    '1.5': 'Dienste und Rangliste', '1.6': 'Chat', '2.1': 'Profil', '2.2': 'Mitfahrten', '2.3': 'Mein Team', '2.4': 'Staffeln',
    '2.5': 'Anwesenheit und Trainingstagebuch', '3.1': 'Videos', '3.2': 'Dokumente', '3.3': 'Spielberichte', '3.4': 'Einstieg',
    '4.1': 'Mitglieder und Nutzer', '4.2': 'Kader, Übungsgruppen, Vereinsfunktionen', '4.3': 'Diensttypen, Vorlagen, Orte, Trainings',
    '4.4': 'Beitragslauf, Tresor, Einstellungen, Wartung, Protokoll',
    'E': 'Ergebnis-Meldung', 'E.1': 'Ergebnis-Modal mit Platzierungen', 'E.2': 'Profil: Ergebnis-Schalter', 'E.3': 'Ereignisse auf der Startseite und Push',
}

def rows(path):
    for l in open(path, encoding='utf-8'):
        l = l.strip()
        if l and not l.startswith('#'):
            yield [c.strip() for c in l.split('|')]

status = {r[0]: (r[1], r[2] if len(r) > 2 else '') for r in rows(status_file)}
shots = [r for r in rows(shots_file)]
tasks = []
for r in shots:
    if r[0] not in tasks:
        tasks.append(r[0])

def img(which, name, quality=62):
    src = os.path.join(build, which, name + '.jpg')
    if not os.path.exists(src):
        return None
    small = os.path.join(build, 'klein', which, name + '.jpg')
    os.makedirs(os.path.dirname(small), exist_ok=True)
    subprocess.run(['sips', '-s', 'format', 'jpeg', '-s', 'formatOptions', str(quality), '--resampleWidth', '390', src, '--out', small],
                   check=True, capture_output=True)
    return 'data:image/jpeg;base64,' + base64.b64encode(open(small, 'rb').read()).decode()

def pair_html(task, name, route, click):
    # vboard nimmt höchstens 192 KiB je HTML-Kachel: bei langen Seiten die Qualität senken.
    for q in (62, 48, 36, 26):
        h = _pair_html(task, name, route, click, q)
        if h is None or len(h.encode()) <= 186 * 1024:
            return h
    return h


def _pair_html(task, name, route, click, q):
    a, b = img('alt', name, q), img('neu', name, q)
    if not a and not b:
        return None
    cell = lambda label, src: (f'<figure><figcaption>{label}</figcaption>'
                               + (f'<img src="{src}" alt="{label} {name}">' if src else '<div class="miss">fehlt</div>') + '</figure>')
    return f'''<!doctype html><html lang="de"><head><meta charset="utf-8"><title>{name}</title><style>
body{{margin:0;font:600 13px system-ui,sans-serif;color:#181310;background:#F4F2EF;width:820px}}
.h{{padding:8px 12px;background:#181310;color:#FDE400;font-weight:700}} .h span{{color:#fff;font-weight:400}}
.g{{display:grid;grid-template-columns:1fr 1fr;gap:16px;padding:12px}}
figure{{margin:0}} figcaption{{margin-bottom:4px;text-transform:uppercase;letter-spacing:.08em}}
img{{width:390px;display:block;border:1px solid #ccc}} .miss{{width:390px;height:200px;display:grid;place-items:center;border:2px dashed #999}}
</style></head><body><div class="h">{task} · {name} <span>{route}{" · Klick: " + click if click else ""}</span></div>
<div class="g">{cell("alt (klassisch)", a)}{cell("neu (matchday)", b)}</div></body></html>'''

items, keys = [], []
for idx, t in enumerate(tasks):
    y = 1080 + idx * 1220  # feste Position je Task, auch bei Filter
    if flt and not any(t == f or t.startswith(f + '.') for f in flt.split(',')):
        continue
    group = t if t in TITLES else t.split('.')[0]
    st, note = status.get(t, ('offen', ''))
    pairs = [r for r in shots if r[0] == t]
    x, made = 40, []
    for r in pairs:
        _, persona, route, name = r[:4]
        click = r[4] if len(r) > 4 else ''
        h = pair_html(t, name, route, click)
        if h:
            made.append({"type": "html", "x": x, "y": y + 110, "w": 820, "h": 960, "key": f"pair-{name}", "fit": True,
                         "data": {"html": h, "title": f"{t} · {name}"}})
            keys.append(f"pair-{name}")
            x += 860
    w = max(1900, x)
    color = {'abgenommen': '#C9EFC5', 'umgesetzt': '#E4F5C8', 'in-arbeit': '#FFF1A6'}.get(st, '#F4F5F9')
    items.append({"type": "frame", "x": 0, "y": y, "w": w, "h": 1120, "key": f"task-{t}", "data": {"title": f"Task {t} · {TITLES.get(t, TITLES.get(group, ''))}", "color": color}})
    # kein "fit": vboard erlaubt es nur an Rahmen, Tabellen und HTML-Kacheln
    items.append({"type": "text", "x": 40, "y": y + 30, "w": w - 80, "h": 60, "key": f"task-{t}-t",
                  "data": {"fontSize": 22, "text": f"**Task {t} · {TITLES.get(t, '')}** · Status: **{st}**{' · ' + note if note else ''}"}})
    keys += [f"task-{t}", f"task-{t}-t"]
    items += made
json.dump({"delete": keys, "items": items}, open(out, 'w'))
print(len(items), 'Items,', sum(1 for i in items if i['type'] == 'html'), 'Paare →', out)
