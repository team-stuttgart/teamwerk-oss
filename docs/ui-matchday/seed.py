"""Synthetische Demo-Datenbank für den UI-Vergleich (ui-matchday).

Aufruf: python3 -I docs/ui-matchday/seed.py <migrierte-leere-db> <ids.json>

Die DB muss vorher mit `teamwerk migrate up` angelegt sein. Alles hier ist erfunden
(Pseudonyme, fiktive Vereine/Orte) und deterministisch: gleiche Eingabe, gleiche DB.
Das Datum "heute" ist fest auf 2026-10-19 gesetzt, damit Bildpaare vergleichbar bleiben.
Was am Schema scheitert, wird übersprungen und gemeldet (Abschnitt "übersprungen").
"""
import json
import sqlite3
import sys
from datetime import date, timedelta

DB, IDS = sys.argv[1], sys.argv[2]
TODAY = date(2026, 10, 19)
# bcrypt-Hash von "Schulung2026!" (nur für die Wegwerf-Demo-DB, wie docs/schulung/tools/anon.py)
PW = "$2a$10$bx7pJwWTjWI4iBHi1.OpgOuijnNRrq04fTIfha7cSsJp3BjvVWvb."

db = sqlite3.connect(DB, isolation_level=None)
db.execute("PRAGMA foreign_keys=ON")
skipped = []
counts = {}


def ins(table, **cols):
    keys = ",".join(cols)
    q = ",".join("?" * len(cols))
    cur = db.execute(f"INSERT INTO {table} ({keys}) VALUES ({q})", list(cols.values()))
    counts[table] = counts.get(table, 0) + 1
    return cur.lastrowid


def section(name):
    """Dekorator: Abschnitt in eigener Transaktion, Fehler -> überspringen + melden."""
    def deco(fn):
        db.execute("BEGIN")
        try:
            fn()
            db.execute("COMMIT")
        except sqlite3.Error as e:
            db.execute("ROLLBACK")
            skipped.append(f"{name}: {e}")
            print(f"seed.py: übersprungen: {name}: {e}")
        return fn
    return deco


def d(offset):
    return (TODAY + timedelta(days=offset)).isoformat()


def ts(day, hm="12:00"):
    return f"{day} {hm}:00"


# --- Grunddaten -------------------------------------------------------------
db.execute("BEGIN")
season = ins("seasons", name="2026/27", start_date="2026-07-01", end_date="2027-06-30",
             is_active=1, is_inaugural=0)
ins("seasons", name="2025/26", start_date="2025-07-01", end_date="2026-06-30", is_active=0)

teams = {}
for key, name, ac, g in (("h1", "Herren männlich", "Herren", "m"),
                         ("h2", "Herren männlich 2", "Herren", "m"),
                         ("d1", "Damen weiblich", "Damen", "f"),
                         ("dj", "D-Jugend männlich", "D-Jugend", "m")):
    teams[key] = ins("teams", name=name, age_class=ac, gender=g, is_active=1)
kader = {}
for key, ac, g, nr, by in (("h1", "Herren", "m", 1, None), ("h2", "Herren", "m", 2, None),
                           ("d1", "Damen", "f", 1, None), ("dj", "D-Jugend", "m", 1, 2014)):
    kader[key] = ins("kader", season_id=season, age_class=ac, gender=g, team_number=nr,
                     team_id=teams[key], dedicated_birth_year=by, games_per_season=22)
kader["pg"] = ins("kader", season_id=season, kind="practice", name="Handball-Zwerge Mittwoch")

# --- Mitglieder -------------------------------------------------------------
MALE = ["Lukas", "Jonas", "Felix", "Paul", "Leon", "Noah", "Elias", "Ben", "Finn", "Moritz",
        "Emil", "Anton", "Jakob", "David", "Samuel", "Linus", "Tim", "Nico", "Tom", "Julian",
        "Simon", "Luis", "Oskar", "Henry", "Mats", "Levi", "Karl", "Theo", "Vincent", "Matteo",
        "Johann", "Leo", "Philipp", "Jan", "Fabian", "Markus", "Stefan", "Thomas", "Andreas"]
FEMALE = ["Anna", "Lena", "Mia", "Emma", "Sophie", "Lea", "Clara", "Marie", "Hannah", "Laura",
          "Emilia", "Ida", "Frieda", "Nele", "Paula", "Greta", "Johanna", "Lina", "Ella", "Luisa"]
LAST = ["Schmid", "Keller", "Wagner", "Becker", "Hofmann", "Schäfer", "Koch", "Richter", "Bauer",
        "Klein", "Wolf", "Neumann", "Schwarz", "Zimmermann", "Braun", "Krüger", "Hartmann",
        "Lange", "Werner", "Krause", "Lehmann", "Maier", "Köhler", "Walter", "Kaiser", "Fuchs",
        "Peters", "Lang", "Scholz", "Möller", "Weiß", "Jung", "Hahn", "Vogel", "Friedrich",
        "Seidel", "Engel", "Roth", "Brandt", "Haas", "Schreiber", "Graf", "Dietrich", "Kühn",
        "Pohl", "Sommer", "Kraus", "Ludwig", "Winter", "Berger"]
POS = ["Rückraum links", "Rückraum rechts", "Kreis", "Linksaußen", "Rechtsaußen", "Rückraum Mitte",
       "Torwart"]
counter = {"m": 0, "f": 0, "n": 0}


def member(group, gender, born, status="aktiv", joined=None, exit_d=None, name=None, number=None):
    counter["n"] += 1
    n = counter["n"]
    if name:
        fn, ln = name
    else:
        pool = MALE if gender == "m" else FEMALE
        fn = pool[counter[gender] % len(pool)]
        counter[gender] += 1
        ln = LAST[(n * 7) % len(LAST)]
    dob = f"{born}-{1 + (n * 5) % 12:02d}-{1 + (n * 11) % 28:02d}"
    return ins("members", first_name=fn, last_name=ln, date_of_birth=dob, gender=gender,
               jersey_number=number, position=POS[n % len(POS)] if group in ("h1", "h2", "d1") else None,
               status=status, member_number=f"M-{1000 + n}", street=f"Musterweg {n}", zip="12345",
               city="Musterstadt", join_date=joined or f"{2012 + n % 12}-09-01", exit_date=exit_d,
               dsgvo_verarbeitung=1, dsgvo_verarbeitung_date="2026-07-15",
               phones_visible=1, email_visible=1, chat_visible=1)


M = {k: [] for k in ("h1", "h2", "d1", "dj", "pg", "other")}
vorstand_m = member("h1", "f", 1985, name=("Erika", "Musterfrau"), number=7, joined="2008-09-01")
trainer_m = member("h1", "m", 1982, name=("Max", "Mustermann"), number=10, joined="2005-09-01")
M["h1"] += [vorstand_m, trainer_m]
for i in range(12):
    st = "verletzt" if i == 3 else "aktiv"
    M["h1"].append(member("h1", "m", 1988 + i, st, number=11 + i))
for i in range(6):
    M["h2"].append(member("h2", "m", 1990 + i, number=20 + i))
for i in range(7):
    M["d1"].append(member("d1", "f", 1994 + i, number=3 + i))
for i in range(8):
    st = "foerderkind" if i == 6 else ("anwaerter" if i == 7 else "aktiv")
    M["dj"].append(member("dj", "m", 2014 + i % 2, st, joined=f"2024-0{1 + i % 9}-01"))
for i in range(5):
    M["pg"].append(member("pg", "f" if i % 2 else "m", 2018 + i % 2, "foerderkind" if i == 4 else "aktiv",
                          joined="2026-09-01"))
for i in range(3):
    M["other"].append(member("o", "m", 1970 + i, "passiv", joined="1999-09-01"))
for i in range(3):
    M["other"].append(member("o", "f", 1996 + i, "ausgetreten", joined="2019-09-01",
                             exit_d=f"2026-0{3 + i}-30"))

for key in ("h1", "h2", "d1", "dj"):
    for mid in M[key]:
        ins("kader_members", kader_id=kader[key], member_id=mid)
for mid in M["pg"]:
    ins("kader_members", kader_id=kader["pg"], member_id=mid)

# --- Nutzer, Funktionen -----------------------------------------------------
def user(email, fn, ln, role="standard"):
    return ins("users", email=email, password=PW, role=role, first_name=fn, last_name=ln,
               can_login=1, password_changed_at="2026-10-01 10:00:00")


def name_of(mid):
    return db.execute("SELECT first_name,last_name FROM members WHERE id=?", (mid,)).fetchone()


vorstand_u = user("vorstand@beispiel.de", "Erika", "Musterfrau", "admin")
trainer_u = user("trainer@beispiel.de", "Max", "Mustermann")
db.execute("UPDATE members SET user_id=? WHERE id=?", (vorstand_u, vorstand_m))
db.execute("UPDATE members SET user_id=? WHERE id=?", (trainer_u, trainer_m))
member_user = {vorstand_m: vorstand_u, trainer_m: trainer_u}
for mid in M["h1"][2:10] + M["d1"][:2]:
    fn, ln = name_of(mid)
    s = lambda t: t.lower().replace("ä", "ae").replace("ö", "oe").replace("ü", "ue").replace("ß", "ss")
    uid = user(f"{s(fn)}.{s(ln)}{mid}@beispiel.de", fn, ln)
    db.execute("UPDATE members SET user_id=? WHERE id=?", (uid, mid))
    member_user[mid] = uid
parent_u = user("eltern.musterfrau@beispiel.de", "Sabine", "Musterfrau")
child_m = M["dj"][0]
ins("family_links", parent_user_id=parent_u, member_id=child_m)

for mid in vorstand_m, trainer_m:
    ins("member_club_functions", member_id=mid, function="spieler")
ins("member_club_functions", member_id=vorstand_m, function="vorstand")
ins("member_club_functions", member_id=trainer_m, function="trainer")
ins("kader_staff", kader_id=kader["h1"], member_id=trainer_m, function_key="trainer")
# weitere Trainer: Herren 2 und D-Jugend (Mitglied mit Funktion), Übungsgruppe
for key, mid in (("h2", M["h1"][4]), ("dj", M["other"][0]), ("pg", M["other"][1])):
    ins("member_club_functions", member_id=mid, function="trainer")
    ins("kader_staff", kader_id=kader[key], member_id=mid, function_key="trainer")
ins("member_club_functions", member_id=M["other"][2], function="kassierer")
db.execute("COMMIT")

# --- Hallen -----------------------------------------------------------------
db.execute("BEGIN")
v_home = ins("venues", name="Sporthalle Musterstadt", street="Musterweg 1", city="Musterstadt",
             postal_code="12345", is_home_venue=1, latitude=48.5001, longitude=9.0002,
             coordinates_source="manual")
v_bach = ins("venues", name="Halle Musterbach", street="Lindenstraße 7", city="Musterbach",
             postal_code="54321", latitude=48.6203, longitude=9.1404, coordinates_source="manual")
v_beisp = ins("venues", name="Sportzentrum Beispielhausen", street="Hauptstraße 12", city="Beispielhausen",
              postal_code="54322")
v_dorf = ins("venues", name="Dorfhalle Probstadt", street="Schulweg 3", city="Probstadt",
             postal_code="54323", latitude=48.7105, longitude=9.2206, coordinates_source="manual")
venue_of = {"home": v_home}
db.execute("COMMIT")

# --- Spiele -----------------------------------------------------------------
games = {}
game_team = {}


def game(key, team, day, time, opp, home, venue, **kw):
    gid = ins("games", season_id=season, opponent=opp, date=day, time=time, is_home=1 if home else 0,
              event_type="heim" if home else "auswärts", venue_id=venue,
              attendance_tracked=1 if day < TODAY.isoformat() else 0,
              rsvp_default_players="none", meet_offset_minutes=kw.get("meet"),
              meet_place=kw.get("place", ""), end_time=kw.get("end"))
    ins("game_teams", game_id=gid, team_id=teams[team])
    games[key] = gid
    game_team[gid] = team
    return gid


db.execute("BEGIN")
game("h1_p1", "h1", "2026-10-03", "19:30", "SG Beispielhausen", True, v_home)
game("h1_p2", "h1", "2026-10-10", "18:00", "TSV Probstadt", False, v_dorf, meet=60, place="Parkplatz Halle")
game("h1_p3", "h1", "2026-10-17", "19:30", "HSG Nordhausen", True, v_home)
game("h1_n1", "h1", "2026-10-24", "19:30", "TV Musterbach", True, v_home, end="21:30")
game("h1_n2", "h1", "2026-10-31", "18:00", "SV Beispielhausen", False, v_beisp, meet=75, place="Parkplatz Halle")
game("h1_n3", "h1", "2026-11-07", "19:30", "TSV Probstadt", True, v_home)
game("h1_n4", "h1", "2026-11-14", "20:00", "TV Musterbach", False, v_bach, meet=60, place="Parkplatz Halle")
game("h2_n1", "h2", "2026-10-25", "14:00", "TV Musterbach 2", True, v_home)
game("d1_p1", "d1", "2026-10-11", "16:00", "HSG Nordhausen", False, v_dorf, meet=60)
game("d1_p2", "d1", "2026-10-18", "16:00", "TSV Probstadt", True, v_home)
game("d1_n1", "d1", "2026-10-25", "16:00", "SG Beispielhausen", True, v_home)
game("d1_n2", "d1", "2026-11-01", "15:00", "TV Musterbach", False, v_bach, meet=60)
game("dj_p1", "dj", "2026-10-17", "14:00", "TSV Probstadt", False, v_dorf, meet=45)
game("dj_n1", "dj", "2026-10-24", "14:00", "HSG Nordhausen", True, v_home)
game("dj_n2", "dj", "2026-11-08", "11:00", "SG Beispielhausen", False, v_beisp, meet=45)
db.execute("COMMIT")

STAT = ["confirmed", "confirmed", "confirmed", "maybe", "declined", "confirmed"]
REASON = {"declined": "Beruflich verhindert", "maybe": "Mal sehen, melde mich"}


@section("Spiel-Zusagen und Anwesenheit")
def _():
    for key, gid in games.items():
        tk = game_team[gid]
        if tk not in ("h1", "d1", "dj"):
            continue
        past = key.split("_")[1].startswith("p")
        for i, mid in enumerate(M[tk]):
            u = member_user.get(mid, vorstand_u)
            if mid == trainer_m and key in ("h1_n1",):
                continue  # Persona hat für das Heimspiel noch nicht geantwortet
            if not past and i % 4 == 3 and tk != "h1":
                continue
            st = STAT[(i + gid) % len(STAT)]
            ins("game_responses", game_id=gid, member_id=mid, responded_by=u, status=st,
                reason=REASON.get(st, ""))
            if past:
                ins("game_attendances", game_id=gid, member_id=mid,
                    present=0 if st == "declined" else 1)


# --- Trainings --------------------------------------------------------------
trainings = []


@section("Trainings")
def _():
    start = date(2026, 9, 29)  # Dienstag
    day = start
    while day <= date(2026, 11, 10):
        if day.weekday() in (1, 3):
            past = day < TODAY
            tid = ins("training_sessions", kader_id=kader["h1"], team_id=teams["h1"], season_id=season,
                      date=day.isoformat(), start_time="19:00", end_time="20:30",
                      location="Sporthalle Musterstadt", venue_id=v_home,
                      attendance_tracked=1 if past else 0, status="active",
                      note="Schwerpunkt Abwehr" if day.isoformat() == "2026-10-20" else "")
            trainings.append((tid, past, day))
        day += timedelta(days=1)
    # eine Absage in der Zukunft
    db.execute("UPDATE training_sessions SET status='cancelled', cancel_reason='Halle belegt' "
               "WHERE date='2026-10-29'")
    for tid, past, day in trainings:
        for i, mid in enumerate(M["h1"]):
            u = member_user.get(mid, trainer_u)
            if mid == trainer_m and not past and day.isoformat() == "2026-10-20":
                continue
            st = STAT[(i + tid) % len(STAT)]
            if past or i % 2 == 0:
                ins("training_responses", training_id=tid, member_id=mid, responded_by=u, status=st,
                    reason=REASON.get(st, ""))
            if past:
                ins("training_attendances", training_id=tid, member_id=mid,
                    present=0 if st == "declined" or (i + tid) % 7 == 0 else 1)


@section("Übungsgruppen-Training")
def _():
    for day, past in (("2026-10-14", True), ("2026-10-21", False)):
        tid = ins("training_sessions", kader_id=kader["pg"], team_id=None, season_id=season, date=day,
                  start_time="17:00", end_time="18:00", location="Sporthalle Musterstadt", venue_id=v_home,
                  attendance_tracked=1 if past else 0, title="Handball-Zwerge")
        if past:
            for mid in M["pg"]:
                ins("training_attendances", training_id=tid, member_id=mid, present=1)


# --- Dienste ----------------------------------------------------------------
@section("Dienste")
def _():
    types = {}
    for name, role, hrs in (("Bewirtung", "elternteil", 2.0), ("Kasse", "spieler", 1.5),
                            ("Kampfgericht", "spieler", 2.0), ("Hallenaufbau", "spieler", 1.0)):
        types[name] = ins("duty_types", name=name, target_role=role, hours_value=hrs,
                          default_offset_minutes=-60 if name == "Hallenaufbau" else 0)
    for gk in ("h1_n1", "h1_n3", "d1_n1", "dj_n1"):
        gid = games[gk]
        row = db.execute("SELECT date,time,opponent FROM games WHERE id=?", (gid,)).fetchone()
        tk = game_team[gid]
        for name in types:
            total = 2 if name in ("Bewirtung", "Kampfgericht") else 1
            sid = ins("duty_slots", event_name=f"Heimspiel gegen {row[2]}", event_date=row[0],
                      event_time=row[1], duty_type_id=types[name], slots_total=total, team_id=teams[tk],
                      season_id=season, game_id=gid, hours_value=1.0)
            filled = 0
            if gk == "h1_n1" and name in ("Kasse", "Hallenaufbau"):
                ins("duty_assignments", duty_slot_id=sid, user_id=trainer_u)
                filled += 1
            elif gk == "h1_n1" and name == "Kampfgericht":
                ins("duty_assignments", duty_slot_id=sid, user_id=member_user[M["h1"][2]])
                filled += 1
            elif gk == "h1_n3" and name == "Bewirtung":
                ins("duty_assignments", duty_slot_id=sid, user_id=parent_u)
                filled += 1
            if filled:
                db.execute("UPDATE duty_slots SET slots_filled=? WHERE id=?", (filled, sid))


# --- Chat -------------------------------------------------------------------
@section("Chat")
def _():
    h1_users = [member_user[m] for m in M["h1"] if m in member_user]
    conv = ins("conversations", type="group", name="Herren 1", created_by=trainer_u,
               created_at=ts("2026-08-20", "09:00"))
    for u in h1_users:
        ins("conversation_members", conversation_id=conv, user_id=u, joined_at=ts("2026-08-20", "09:00"))
    for kind in ("trainer", "spieler"):
        ins("conversation_sources", conversation_id=conv, group_type="team", ref_id=teams["h1"], kind=kind)
    p = [member_user[M["h1"][i]] for i in (2, 3, 4)]
    msgs = [(trainer_u, "2026-10-16", "17:05", "Training morgen wie gewohnt um 19 Uhr, Schwerpunkt Abwehr."),
            (p[0], "2026-10-16", "17:20", "Bin dabei!"),
            (p[1], "2026-10-16", "18:02", "Ich komme etwas später, Arbeit."),
            (vorstand_u, "2026-10-18", "10:15", "Danke für das Spiel gestern, starke Leistung!"),
            (trainer_u, "2026-10-19", "08:30", "Heimspiel am Samstag, Treffpunkt 45 min vor Anpfiff."),
            (p[2], "2026-10-19", "09:12", "Wer kann am Samstag Trikots waschen?"),
            (p[0], "2026-10-19", "09:40", "Ich übernehme das."),
            (vorstand_u, "2026-10-19", "11:03", "Bitte bis Freitag zu- oder absagen.")]
    ids = []
    for s, day, hm, body in msgs:
        mid = ins("messages", conversation_id=conv, sender_id=s, body=body, sent_at=ts(day, hm))
        ids.append(mid)
        for u in h1_users:
            # Trainer hat die jüngsten drei Nachrichten noch nicht gelesen
            if u != s and not (u == trainer_u and len(ids) > 5):
                ins("message_reads", message_id=mid, user_id=u, read_at=ts(day, "20:00"))
    direct = ins("conversations", type="direct", created_by=vorstand_u, created_at=ts("2026-10-18", "12:00"))
    ins("conversation_members", conversation_id=direct, user_id=vorstand_u)
    ins("conversation_members", conversation_id=direct, user_id=trainer_u)
    ins("messages", conversation_id=direct, sender_id=vorstand_u, sent_at=ts("2026-10-18", "12:00"),
        body="Hast du kurz Zeit wegen der Hallenbelegung im November?")
    mid = ins("messages", conversation_id=direct, sender_id=vorstand_u, sent_at=ts("2026-10-19", "10:30"),
              body="Die Halle ist am 29.10. belegt, wir müssen das Training verlegen.")
    # erste Nachricht gelesen, die zweite nicht
    first = db.execute("SELECT MIN(id) FROM messages WHERE conversation_id=?", (direct,)).fetchone()[0]
    ins("message_reads", message_id=first, user_id=trainer_u, read_at=ts("2026-10-18", "13:00"))


# --- BWHV-Staffel (alles erfunden, kein Abruf beim Verband) -----------------
STAFFEL = "M-OL-DEMO"


@section("BWHV-Staffel")
def _():
    import random
    rnd = random.Random(2026)
    me = "Team Stuttgart"
    # Gegner in Runde 1..7 (Runde 5-7 = die verknüpften eigenen Spiele)
    opps = ["TSV Waldheim", "FC Fiktivdorf", "SV Beispielhausen", "TV Musterbach",
            "SG Beispielhausen", "TSV Probstadt", "HSG Nordhausen"]
    n = len(opps)
    rounds = [date(2026, 9, 5) + timedelta(days=7 * i) for i in range(n)]
    st = ins("bwhv_staffeln", season_id=season, code=STAFFEL, name="Oberliga Herren Demo",
             org_id=216, period_id="demo")
    db.execute("UPDATE kader SET staffel=? WHERE id=?", (STAFFEL, kader["h1"]))
    own_games = {"2026-10-03": games["h1_p1"], "2026-10-10": games["h1_p2"], "2026-10-17": games["h1_p3"],
                 "2026-10-24": games["h1_n1"], "2026-10-31": games["h1_n2"],
                 "2026-11-07": games["h1_n3"], "2026-11-14": games["h1_n4"]}
    for dd, gid in own_games.items():
        db.execute("UPDATE games SET external_id=? WHERE id=?", ("D" + dd.replace("-", ""), gid))
    fixtures = []  # (date, time, home, guest, played)
    for r, dd in enumerate(rounds):
        rest = [opps[(r + k) % n] for k in range(1, n)]
        pairs = [(me, opps[r])] + [(rest[i], rest[-1 - i]) for i in range(3)]
        for i, (a_, b_) in enumerate(pairs):
            h, g = (a_, b_) if (r + i) % 2 == 0 else (b_, a_)
            fixtures.append((dd.isoformat(), "19:30" if me in (h, g) else "18:00", h, g, True))
    future = [("2026-10-24", "19:30", me, "TV Musterbach"), ("2026-10-31", "18:00", "SV Beispielhausen", me),
              ("2026-11-07", "19:30", me, "TSV Probstadt"), ("2026-11-14", "20:00", "TV Musterbach", me)]
    for dd, tm, h, g in future:
        others = [t for t in opps if t not in (h, g)]
        fixtures.append((dd, tm, h, g, False))
        for i in range(3):
            fixtures.append((dd, "18:00", others[i], others[-1 - i], False))
    bw = {}
    for no, (dd, tm, h, g, played) in enumerate(fixtures):
        gid = own_games.get(dd) if me in (h, g) else None
        hg = ag = hht = aht = None
        if played:
            hg, ag = rnd.randint(24, 33), rnd.randint(22, 31)
            if me == h:
                hg = max(hg, ag + rnd.randint(-2, 6))
            elif me == g:
                ag = max(ag, hg + rnd.randint(-2, 6))
            if dd == "2026-10-17" and me in (h, g):
                hg, ag = 31, 27
            hht, aht = hg // 2 - rnd.randint(0, 2), ag // 2 + rnd.randint(-1, 1)
        no_s = "D" + dd.replace("-", "") if gid else f"D9{no:03d}"
        bid = ins("bwhv_games", staffel_id=st, game_no=no_s, sgid=str(7000 + no) if played else "",
                  game_id=gid, date=dd, time=tm, home_team=h, guest_team=g, home_goals=hg, guest_goals=ag,
                  home_goals_ht=hht, guest_goals_ht=aht)
        bw[bid] = (dd, h, g, hg, ag, played)
    tab = {t: dict(g=0, w=0, d=0, l=0, gf=0, ga=0) for t in opps + [me]}
    for dd, h, g, hg, ag, played in bw.values():
        if not played:
            continue
        for t, f, a_ in ((h, hg, ag), (g, ag, hg)):
            x = tab[t]
            x["g"] += 1; x["gf"] += f; x["ga"] += a_
            x["w" if f > a_ else "d" if f == a_ else "l"] += 1
    order = sorted(tab, key=lambda t: (-(2 * tab[t]["w"] + tab[t]["d"]), -(tab[t]["gf"] - tab[t]["ga"]), t))
    rows = [{"Position": i + 1, "TeamName": t, "Games": tab[t]["g"], "Won": tab[t]["w"],
             "Drawn": tab[t]["d"], "Lost": tab[t]["l"], "GoalsFor": tab[t]["gf"],
             "GoalsAgainst": tab[t]["ga"], "PointsPlus": 2 * tab[t]["w"] + tab[t]["d"],
             "PointsMinus": 2 * (tab[t]["g"] - tab[t]["w"]) - tab[t]["d"]} for i, t in enumerate(order)]
    db.execute("UPDATE bwhv_staffeln SET table_json=?, polled_at=? WHERE id=?",
               (json.dumps(rows), "2026-10-19T06:00:00Z", st))
    FN = ["Jan", "Tobias", "Marcel", "Dennis", "Sven", "Kai", "Lars", "Nils", "Timo", "Ole"]
    LN = ["Albrecht", "Brandl", "Conrad", "Dreher", "Ebert", "Fiedler", "Gruber", "Heller", "Ihle", "Jahn"]
    roster = {me: []}
    for mid in M["h1"][1:9]:
        fn, ln = name_of(mid)
        roster[me].append(ins("bwhv_players", staffel_id=st, team_name=me, name=f"{fn} {ln}", member_id=mid))
    for ti, t in enumerate(opps):
        roster[t] = [ins("bwhv_players", staffel_id=st, team_name=t,
                         name=f"{FN[(ti + i) % 10]} {LN[(ti * 3 + i) % 10]}") for i in range(7)]
    shares = (0.30, 0.20, 0.16, 0.12, 0.08, 0.05, 0.03, 0.02)
    for bid, (dd, h, g, hg, ag, played) in bw.items():
        if not played:
            continue
        rid = ins("bwhv_reports", bwhv_game_id=bid, sgid=str(bid), state="parsed",
                  spectators=str(80 + bid * 7 % 120), parsed_at="2026-10-19 06:10:00")
        for side, team, goals in (("home", h, hg), ("guest", g, ag)):
            ps = roster[team]
            left = goals
            for i, pid in enumerate(ps):
                share = left if i == len(ps) - 1 else min(left, max(0, round(goals * shares[i]) + rnd.randint(-1, 1)))
                left -= share
                att = min(share, rnd.randint(0, 3)) if i < 4 else 0
                ins("bwhv_player_games", report_id=rid, player_id=pid, side=side, jersey_number=2 + i,
                    goals=share, seven_m_attempts=att + (1 if att and rnd.random() < .4 else 0),
                    seven_m_goals=att, two_min=1 if rnd.random() < .22 else 0,
                    yellow=1 if rnd.random() < .12 else 0, red=0)


# --- Fahrgemeinschaften, Tagebuch, Abwesenheit ------------------------------
@section("Fahrgemeinschaften")
def _():
    g = games["h1_n2"]
    ins("mitfahrgelegenheiten", game_id=g, user_id=member_user[M["h1"][2]], typ="biete", plaetze=3,
        treffpunkt="Parkplatz Halle, 16:45", notiz="Kofferraum voll, Rückbank frei")
    ins("mitfahrgelegenheiten", game_id=g, user_id=member_user[M["h1"][3]], typ="biete", plaetze=2,
        treffpunkt="Parkplatz Halle, 16:45")
    ins("mitfahrgelegenheiten", game_id=g, user_id=member_user[M["h1"][5]], typ="suche",
        treffpunkt="Bahnhof Musterstadt", notiz="Auto in der Werkstatt")


@section("Trainingstagebuch")
def _():
    kinds = ("kraft", "ausdauer", "technik", "athletik", "beweglichkeit", "reha", "sonstiges")
    notes = ("Beine und Rumpf", "Intervalle 4x4", "Wurfserien", None, "Mobility und Dehnen",
             "Lockerer Lauf", "Sprungkraft", "Schulter stabilisieren")
    # Trainer-Persona: sieben Einheiten in den letzten drei Wochen
    for i, off in enumerate((-20, -17, -14, -12, -9, -5, -2)):
        ins("training_diary_entries", member_id=trainer_m, season_id=season, trained_on=d(off),
            kind=kinds[i % 4], duration_min=40 + (i * 7) % 35, rpe=5 + (i * 3) % 5, note=notes[i % len(notes)])
    # weitere Herren-1-Spieler für die Mannschaftsübersicht
    for j, mid in enumerate(M["h1"][2:6]):
        for k in range(3 + j):
            ins("training_diary_entries", member_id=mid, season_id=season, trained_on=d(-1 - 4 * k - j),
                kind=kinds[(j + k) % len(kinds)], duration_min=35 + (j * 10 + k * 5) % 40,
                rpe=4 + (j + k * 2) % 6, note=notes[(j + k) % len(notes)])


@section("Abwesenheit")
def _():
    ins("member_absences", member_id=M["h1"][4], type="vacation", start_date=d(10), end_date=d(24),
        note="Urlaub", created_by=member_user.get(M["h1"][4], vorstand_u))
    ins("member_absences", member_id=M["h1"][5], type="injury", start_date=d(-5), end_date=d(14),
        note="Bänderdehnung", created_by=vorstand_u)


ids = {"vorstand_member": vorstand_m, "trainer_team": teams["h1"], "trainer_game": games["h1_n1"],
       "child_member": child_m, "video": None, "match_report": None, "training": None}


@section("Spielbericht")
def _():
    ids["match_report"] = ins(
        "match_reports", game_id=games["h1_p3"], author_user_id=trainer_u, state="published",
        home_goals=31, away_goals=27, home_goals_ht=15, away_goals_ht=13, title="Heimsieg gegen Nordhausen",
        abstract="Starke zweite Halbzeit sichert zwei Punkte.",
        body_md="Nach ausgeglichener erster Halbzeit setzte sich die Mannschaft ab.",
        published_at=ts("2026-10-18", "09:00"))


# Video: bewusst nicht angelegt (ohne Mediendateien meldet der Transcode-Worker Fehler beim Start)

ids["training"] = next((t for t, past, day in trainings if day.isoformat() == "2026-10-20"), None)
with open(IDS, "w") as f:
    json.dump(ids, f, indent=2)
print("seed.py: angelegt " + ", ".join(f"{k}={v}" for k, v in sorted(counts.items())))
print(f"seed.py: übersprungen: {skipped or 'nichts'}")
print(f"seed.py: IDs {ids}")
