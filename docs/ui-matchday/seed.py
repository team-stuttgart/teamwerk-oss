"""Synthetische Demo-Datenbank für den UI-Vergleich (ui-matchday).

Aufruf: python3 -I docs/ui-matchday/seed.py <migrierte-leere-db> <ids.json> [<assets-dir>]

<assets-dir> bekommt Platzhalterdateien (files/ für Dokumente, videos/ für das Demo-Video);
scripts/ui-vergleich.sh kopiert sie in beide Server-Stores.

Die DB muss vorher mit `teamwerk migrate up` angelegt sein. Alles hier ist erfunden
(Pseudonyme, fiktive Vereine/Orte) und deterministisch: gleiche Eingabe, gleiche DB.
Das Datum "heute" ist fest auf 2026-10-19 gesetzt, damit Bildpaare vergleichbar bleiben.
Was am Schema scheitert, wird übersprungen und gemeldet (Abschnitt "übersprungen").
"""
import json
import os
import sqlite3
import sys
from datetime import date, timedelta

DB, IDS = sys.argv[1], sys.argv[2]
ASSETS = sys.argv[3] if len(sys.argv) > 3 else None
# SEED_TODAY=JJJJ-MM-TT (z. B. für die Schulungsfolien): alle Spiel- und Termindaten rücken um
# ganze Wochen nach vorn, damit Wochentage gleich bleiben und "heute" zum Server passt.
BASE = date(2026, 10, 19)
_shift = timedelta(days=(date.fromisoformat(os.environ["SEED_TODAY"]) - BASE).days // 7 * 7
                   if os.environ.get("SEED_TODAY") else 0)
TODAY = BASE + _shift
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


def S(iso):
    """Festes Datum aus der Vorlage (Basis 2026-10-19), um die SEED_TODAY-Verschiebung versetzt."""
    if not _shift:
        return iso
    return (date.fromisoformat(iso[:10]) + _shift).isoformat() + iso[10:]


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
POS = ["Rückraum links", "Rückraum rechts", "Kreisläufer", "Linksaußen", "Rechtsaußen", "Rückraum Mitte",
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
               jersey_number=number,
               positions=json.dumps([POS[n % len(POS)]], ensure_ascii=False) if group in ("h1", "h2", "d1") else "[]",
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
                          joined=S("2026-09-01")))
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
               can_login=1, password_changed_at=S("2026-10-01 10:00:00"))


def read(conv, uid, upto, at):
    """Lesestand bis Nachricht upto (Wasserstand + Lese-Marke, Migration 089)."""
    from datetime import datetime, timezone
    db.execute("UPDATE conversation_members SET last_read_message_id=? WHERE conversation_id=? AND user_id=?",
               (upto, conv, uid))
    unix = int(datetime.strptime(at, "%Y-%m-%d %H:%M").replace(tzinfo=timezone.utc).timestamp())
    ins("message_read_marks", conversation_id=conv, user_id=uid, up_to_message_id=upto, read_at=unix)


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
game("h1_p1", "h1", S("2026-10-03"), "19:30", "SG Beispielhausen", True, v_home)
game("h1_p2", "h1", S("2026-10-10"), "18:00", "TSV Probstadt", False, v_dorf, meet=60, place="Parkplatz Halle")
game("h1_p3", "h1", S("2026-10-17"), "19:30", "HSG Nordhausen", True, v_home)
game("h1_n1", "h1", S("2026-10-24"), "19:30", "TV Musterbach", True, v_home, end="21:30")
game("h1_n2", "h1", S("2026-10-31"), "18:00", "SV Beispielhausen", False, v_beisp, meet=75, place="Parkplatz Halle")
game("h1_n3", "h1", S("2026-11-07"), "19:30", "TSV Probstadt", True, v_home)
game("h1_n4", "h1", S("2026-11-14"), "20:00", "TV Musterbach", False, v_bach, meet=60, place="Parkplatz Halle")
game("h2_n1", "h2", S("2026-10-25"), "14:00", "TV Musterbach 2", True, v_home)
game("d1_p1", "d1", S("2026-10-11"), "16:00", "HSG Nordhausen", False, v_dorf, meet=60)
game("d1_p2", "d1", S("2026-10-18"), "16:00", "TSV Probstadt", True, v_home)
game("d1_n1", "d1", S("2026-10-25"), "16:00", "SG Beispielhausen", True, v_home)
game("d1_n2", "d1", S("2026-11-01"), "15:00", "TV Musterbach", False, v_bach, meet=60)
game("dj_p1", "dj", S("2026-10-17"), "14:00", "TSV Probstadt", False, v_dorf, meet=45)
game("dj_n1", "dj", S("2026-10-24"), "14:00", "HSG Nordhausen", True, v_home)
game("dj_n2", "dj", S("2026-11-08"), "11:00", "SG Beispielhausen", False, v_beisp, meet=45)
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
    start = (date(2026, 9, 29) + _shift)  # Dienstag
    day = start
    while day <= (date(2026, 11, 10) + _shift):
        if day.weekday() in (1, 3):
            past = day < TODAY
            tid = ins("training_sessions", kader_id=kader["h1"], team_id=teams["h1"], season_id=season,
                      date=day.isoformat(), start_time="19:00", end_time="20:30",
                      location="Sporthalle Musterstadt", venue_id=v_home,
                      attendance_tracked=1 if past else 0, status="active",
                      note="Schwerpunkt Abwehr" if day.isoformat() == S("2026-10-20") else "")
            trainings.append((tid, past, day))
        day += timedelta(days=1)
    # eine Absage in der Zukunft
    db.execute("UPDATE training_sessions SET status='cancelled', cancel_reason='Halle belegt' "
               "WHERE date='2026-10-29'")
    for tid, past, day in trainings:
        for i, mid in enumerate(M["h1"]):
            u = member_user.get(mid, trainer_u)
            if mid == trainer_m and not past and day.isoformat() == S("2026-10-20"):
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
    for day, past in ((S("2026-10-14"), True), (S("2026-10-21"), False)):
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
               created_at=ts(S("2026-08-20"), "09:00"))
    for u in h1_users:
        ins("conversation_members", conversation_id=conv, user_id=u, joined_at=ts(S("2026-08-20"), "09:00"))
    for kind in ("trainer", "spieler"):
        ins("conversation_sources", conversation_id=conv, group_type="team", ref_id=teams["h1"], kind=kind)
    p = [member_user[M["h1"][i]] for i in (2, 3, 4)]
    msgs = [(trainer_u, S("2026-10-16"), "17:05", "Training morgen wie gewohnt um 19 Uhr, Schwerpunkt Abwehr."),
            (p[0], S("2026-10-16"), "17:20", "Bin dabei!"),
            (p[1], S("2026-10-16"), "18:02", "Ich komme etwas später, Arbeit."),
            (vorstand_u, S("2026-10-18"), "10:15", "Danke für das Spiel gestern, starke Leistung!"),
            (trainer_u, S("2026-10-19"), "08:30", "Heimspiel am Samstag, Treffpunkt 45 min vor Anpfiff."),
            (p[2], S("2026-10-19"), "09:12", "Wer kann am Samstag Trikots waschen?"),
            (p[0], S("2026-10-19"), "09:40", "Ich übernehme das."),
            (vorstand_u, S("2026-10-19"), "11:03", "Bitte bis Freitag zu- oder absagen.")]
    ids = []
    for s, day, hm, body in msgs:
        ids.append(ins("messages", conversation_id=conv, sender_id=s, body=body, sent_at=ts(day, hm)))
    # Lesestand als Wasserstand (Migration 089): alle haben alles gelesen, der
    # Trainer die jüngsten drei Nachrichten noch nicht. Eine Lese-Marke je Leser.
    for u in h1_users:
        upto = ids[4] if u == trainer_u else ids[-1]
        read(conv, u, upto, S("2026-10-19 20:00"))
    direct = ins("conversations", type="direct", created_by=vorstand_u, created_at=ts(S("2026-10-18"), "12:00"))
    ins("conversation_members", conversation_id=direct, user_id=vorstand_u)
    ins("conversation_members", conversation_id=direct, user_id=trainer_u)
    ins("messages", conversation_id=direct, sender_id=vorstand_u, sent_at=ts(S("2026-10-18"), "12:00"),
        body="Hast du kurz Zeit wegen der Hallenbelegung im November?")
    mid = ins("messages", conversation_id=direct, sender_id=vorstand_u, sent_at=ts(S("2026-10-19"), "10:30"),
              body=f"Die Halle ist am {date.fromisoformat(S('2026-10-29')):%d.%m.} belegt, wir müssen das Training verlegen.")
    # erste Nachricht gelesen, die zweite nicht
    first = db.execute("SELECT MIN(id) FROM messages WHERE conversation_id=?", (direct,)).fetchone()[0]
    read(direct, trainer_u, first, S("2026-10-18 13:00"))


# --- BWHV-Staffel (alles erfunden, kein Abruf beim Verband) -----------------
STAFFEL = "M-OL-DEMO"


@section("BWHV-Staffel")
def _():
    import random
    rnd = random.Random(2026)
    me = os.environ.get("SEED_CLUB", "Team Stuttgart")
    # Gegner in Runde 1..7 (Runde 5-7 = die verknüpften eigenen Spiele)
    opps = ["TSV Waldheim", "FC Fiktivdorf", "SV Beispielhausen", "TV Musterbach",
            "SG Beispielhausen", "TSV Probstadt", "HSG Nordhausen"]
    n = len(opps)
    rounds = [(date(2026, 9, 5) + _shift) + timedelta(days=7 * i) for i in range(n)]
    st = ins("bwhv_staffeln", season_id=season, code=STAFFEL, name="Oberliga Herren Demo",
             org_id=216, period_id="demo")
    db.execute("UPDATE kader SET staffel=? WHERE id=?", (STAFFEL, kader["h1"]))
    own_games = {"2026-10-03": games["h1_p1"], S("2026-10-10"): games["h1_p2"], S("2026-10-17"): games["h1_p3"],
                 S("2026-10-24"): games["h1_n1"], S("2026-10-31"): games["h1_n2"],
                 S("2026-11-07"): games["h1_n3"], S("2026-11-14"): games["h1_n4"]}
    for dd, gid in own_games.items():
        db.execute("UPDATE games SET external_id=? WHERE id=?", ("D" + dd.replace("-", ""), gid))
    fixtures = []  # (date, time, home, guest, played)
    for r, dd in enumerate(rounds):
        rest = [opps[(r + k) % n] for k in range(1, n)]
        pairs = [(me, opps[r])] + [(rest[i], rest[-1 - i]) for i in range(3)]
        for i, (a_, b_) in enumerate(pairs):
            h, g = (a_, b_) if (r + i) % 2 == 0 else (b_, a_)
            fixtures.append((dd.isoformat(), "19:30" if me in (h, g) else "18:00", h, g, True))
    future = [(S("2026-10-24"), "19:30", me, "TV Musterbach"), (S("2026-10-31"), "18:00", "SV Beispielhausen", me),
              (S("2026-11-07"), "19:30", me, "TSV Probstadt"), (S("2026-11-14"), "20:00", "TV Musterbach", me)]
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
            if dd == S("2026-10-17") and me in (h, g):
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
               (json.dumps(rows), S("2026-10-19T06:00:00Z"), st))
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
                  spectators=str(80 + bid * 7 % 120), parsed_at=S("2026-10-19 06:10:00"))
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
        published_at=ts(S("2026-10-18"), "09:00"))


@section("Spielberichte (weitere Zustände)")
def _():
    ins("match_reports", game_id=games["h1_p2"], author_user_id=member_user[M["h1"][2]],
        state="pending_review", home_goals=24, away_goals=26, home_goals_ht=12, away_goals_ht=14,
        title="Knappe Niederlage in Probstadt", abstract="Am Ende fehlten zwei Tore.",
        body_md="Die Mannschaft kämpfte bis zur letzten Minute, verlor aber knapp.",
        submitted_at=ts(S("2026-10-11"), "10:30"))
    ins("match_reports", game_id=games["h1_p1"], author_user_id=vorstand_u, state="draft",
        home_goals=28, away_goals=25, title="Auftaktsieg gegen Beispielhausen",
        abstract="", body_md="Entwurf: Starker Start in die Saison ...")


@section("Trainingsspiele mit Anzeigetafel")
def _():
    from datetime import datetime, timezone
    today = date.today().isoformat()  # die Tafel ist nur am Spieltag beschreibbar
    now = datetime.now(timezone.utc).strftime("%Y-%m-%d %H:%M:%S")
    dt_zeit = ins("duty_types", name="Zeitnehmer", hours_value=1.0, grants_scoreboard=1)
    # (Schlüssel, Mannschaft, Gegner, Heimname, Gastname)
    for key, team, opp, home_name, away_name in (
            ("h1_ts", "h1", "Auswahl A-Jugend", "Herren 1", "Auswahl A-Jugend"),
            ("dj_ts", "dj", "Auswahl C-Jugend", "D-Jugend", "Auswahl C-Jugend")):
        gid = game(key, team, today, "18:00", opp, True, v_home, end="19:30")
        db.execute("UPDATE games SET is_training = 1 WHERE id = ?", (gid,))
        db.execute("UPDATE games SET attendance_tracked = 0 WHERE id = ?", (gid,))
        ins("game_scoreboards", game_id=gid, home_name=home_name, away_name=away_name,
            clock_sec=754, operator_user_id=trainer_u, operator_seen_at=now, created_by=trainer_u)
        periods = [ins("scoreboard_periods", game_id=gid, position=i, name=f"Drittel {i + 1}", minutes=20)
                   for i in range(3)]
        db.execute("UPDATE game_scoreboards SET current_period_id = ? WHERE game_id = ?", (periods[1], gid))
        seq = 0
        # Drittel 1: 5:4, Drittel 2 (laufend): 4:3 -> Stand 9:7, dazu Karten und 7m
        for period, home_goals, away_goals in ((periods[0], 5, 4), (periods[1], 4, 3)):
            clock = 60
            for side, n in (("home", home_goals), ("away", away_goals)):
                for _i in range(n):
                    seq += 1
                    ins("scoreboard_events", game_id=gid, seq=seq, period_id=period, clock_sec=clock,
                        side=side, kind="goal", created_by=trainer_u)
                    clock += 70
        for side, kind in (("home", "seven_m_miss"), ("away", "yellow"), ("away", "two_min"),
                           ("home", "two_min"), ("away", "timeout")):
            seq += 1
            ins("scoreboard_events", game_id=gid, seq=seq, period_id=periods[1], clock_sec=300 + seq,
                side=side, kind=kind, created_by=trainer_u)
        # Zeitnehmer-Dienst am Spiel: der Trainer-Persona zugewiesen
        slot = ins("duty_slots", event_name=opp, event_date=today, event_time="17:30", duty_type_id=dt_zeit,
                   slots_total=1, slots_filled=1, team_id=teams[team], season_id=season, game_id=gid,
                   hours_value=1.0)
        ins("duty_assignments", duty_slot_id=slot, user_id=trainer_u, status="assigned")
    ids["ts_game"] = games["h1_ts"]
    ids["ts_game_dj"] = games["dj_ts"]


@section("Dokumente")
def _():
    import os
    fdir = os.path.join(ASSETS, "files") if ASSETS else None
    if fdir:
        os.makedirs(fdir, exist_ok=True)
    root = ins("file_folders", name="Herren 1 Unterlagen", created_by=vorstand_u)
    sub = ins("file_folders", name="Taktik und Videoanalyse", parent_id=root, created_by=vorstand_u)
    for fid in (root, sub):
        ins("folder_permissions", folder_id=fid, principal_type="club_function", principal_ref="trainer",
            can_read=1, can_write=1)
        ins("folder_permissions", folder_id=fid, principal_type="club_function", principal_ref="vorstand",
            can_read=1, can_write=1)
        ins("folder_permissions", folder_id=fid, principal_type="team", principal_ref=str(teams["h1"]),
            can_read=1, can_write=0)
    # JPEG 1x1 (gültig), PDF/XLSX nur als kleine Platzhalter
    jpg = bytes.fromhex("ffd8ffe000104a46494600010100000100010000ffdb004300080606070605080707070909080a0c140d0c0b0b0c1912130f141d1a1f1e1d1a1c1c20242e2720222c231c1c2837292c30313434341f27393d38323c2e333432ffc0000b080001000101011100ffc4001f0000010501010101010100000000000000000102030405060708090a0bffc400b5100002010303020403050504040000017d01020300041105122131410613516107227114328191a1082342b1c11552d1f02433627282090a161718191a25262728292a3435363738393a434445464748494a535455565758595a636465666768696a737475767778797a838485868788898a92939495969798999aa2a3a4a5a6a7a8a9aab2b3b4b5b6b7b8b9bac2c3c4c5c6c7c8c9cad2d3d4d5d6d7d8d9dae1e2e3e4e5e6e7e8e9eaf1f2f3f4f5f6f7f8f9faffda0008010100003f00fbfcffd9")
    pdf = b"%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n"
    xl = b"PK\x05\x06" + b"\x00" * 18
    for folder, name, disk, mime, data, off in (
            (root, "Saisonplanung 2026-27.pdf", "demo-saisonplanung.pdf", "application/pdf", pdf, -40),
            (root, "Kaderliste Herren 1.xlsx", "demo-kaderliste.xlsx",
             "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", xl, -25),
            (sub, "Abwehrsystem 6-0.pdf", "demo-abwehr.pdf", "application/pdf", pdf, -12),
            (sub, "Taktiktafel Angriff.jpg", "demo-taktiktafel.jpg", "image/jpeg", jpg, -3)):
        ins("files", folder_id=folder, original_name=name, disk_name=disk, size=len(data), mime_type=mime,
            uploaded_by=vorstand_u, created_at=f"{d(off)}T10:00:00Z")
        if fdir:
            with open(os.path.join(fdir, disk), "wb") as fh:
                fh.write(data)


@section("Video")
def _():
    import os, subprocess
    if not ASSETS:
        raise sqlite3.Error("kein assets-dir übergeben")
    vid = ins("videos", title="Heimsieg gegen HSG Nordhausen", description="Zusammenschnitt 2. Halbzeit",
              team_id=teams["h1"], season_id=season, game_id=games["h1_p3"], status="ready",
              size_bytes=60000, duration_sec=2, created_by=trainer_u, ready_at=ts(S("2026-10-18"), "12:00"),
              created_at=ts(S("2026-10-18"), "11:00"))
    out = os.path.join(ASSETS, "videos", "processed", str(vid), "720p")
    os.makedirs(out, exist_ok=True)
    try:
        subprocess.run(["ffmpeg", "-y", "-v", "error", "-f", "lavfi", "-i", "color=c=0x0F172A:s=320x180:d=2:r=25",
                        "-f", "lavfi", "-i", "anullsrc=r=44100:cl=mono", "-t", "2", "-c:v", "libx264",
                        "-profile:v", "high", "-pix_fmt", "yuv420p", "-c:a", "aac", "-f", "hls",
                        "-hls_time", "6", "-hls_playlist_type", "vod",
                        "-hls_segment_filename", os.path.join(out, "seg_%03d.ts"),
                        os.path.join(out, "index.m3u8")], check=True)
    except (OSError, subprocess.CalledProcessError) as e:
        raise sqlite3.Error(f"ffmpeg nicht verfügbar/fehlgeschlagen: {e}")
    codecs = "avc1.640015,mp4a.40.2"
    with open(os.path.join(ASSETS, "videos", "processed", str(vid), "master.m3u8"), "w") as fh:
        fh.write("#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-INDEPENDENT-SEGMENTS\n"
                 f'#EXT-X-STREAM-INF:BANDWIDTH=200000,RESOLUTION=320x180,CODECS="{codecs}"\n720p/index.m3u8\n')
    total = sum(os.path.getsize(os.path.join(r, f)) for r, _, fs in os.walk(os.path.join(ASSETS, "videos", "processed", str(vid))) for f in fs)
    db.execute("UPDATE videos SET codecs=?, disk_bytes=? WHERE id=?", (codecs, total, vid))
    ids["video"] = vid


@section("Ergebnis-Meldungen")
def _():
    # Change ergebnis-meldung: ein eigenes Ergebnis (Herren), ein fremdes (Damen),
    # Meisterschaft der Damen und Platz 3 der D-Jugend. Nur die Persona
    # fan.ergebnis@beispiel.de (Elternteil eines Herren-Spielers) sieht sie offen;
    # alle anderen Konten haben sie bestätigt, sonst läge das Modal über jedem Bild.
    fan = user("fan.ergebnis@beispiel.de", "Lena", "Musterfrau")
    ins("family_links", parent_user_id=fan, member_id=M["h1"][12])
    me = os.environ.get("SEED_CLUB", "Team Stuttgart")
    st_d = ins("bwhv_staffeln", season_id=season, code="F-LL-DEMO", name="Landesliga Damen Demo",
               org_id=216, period_id="demo")
    db.execute("UPDATE kader SET staffel=? WHERE id=?", ("F-LL-DEMO", kader["d1"]))
    for dd, gid, h, g, hg, gg in ((S("2026-10-11"), games["d1_p1"], "HSG Nordhausen", me, 23, 23),
                                  (S("2026-10-18"), games["d1_p2"], me, "TSV Probstadt", 29, 23)):
        db.execute("UPDATE games SET external_id=? WHERE id=?", ("F" + dd.replace("-", ""), gid))
        ins("bwhv_games", staffel_id=st_d, game_no="F" + dd.replace("-", ""), sgid="", game_id=gid,
            date=dd, time="16:00", home_team=h, guest_team=g, home_goals=hg, guest_goals=gg,
            home_goals_ht=hg // 2, guest_goals_ht=gg // 2)
    table_d = [{"Position": 1, "TeamName": me, "Games": 18, "Won": 16, "Drawn": 1, "Lost": 1, "GoalsFor": 512,
                "GoalsAgainst": 401, "PointsPlus": 33, "PointsMinus": 3},
               {"Position": 2, "TeamName": "TSV Probstadt", "Games": 18, "Won": 13, "Drawn": 1, "Lost": 4,
                "GoalsFor": 470, "GoalsAgainst": 420, "PointsPlus": 27, "PointsMinus": 9}]
    db.execute("UPDATE bwhv_staffeln SET table_json=? WHERE id=?", (json.dumps(table_d), st_d))
    st_j = ins("bwhv_staffeln", season_id=season, code="mD-BL-DEMO", name="Bezirksliga D-Jugend Demo",
               org_id=216, period_id="demo")
    table_j = [{"Position": i + 1, "TeamName": t, "PointsPlus": p, "PointsMinus": 20 - p}
               for i, (t, p) in enumerate((("SG Beispielhausen", 18), ("TSV Probstadt", 15), (me, 13)))]
    db.execute("UPDATE bwhv_staffeln SET table_json=? WHERE id=?", (json.dumps(table_j), st_j))

    st_h2 = ins("bwhv_staffeln", season_id=season, code="M-BL-DEMO", name="Bezirksliga Herren Demo",
                org_id=216, period_id="demo")
    table_h2 = [{"Position": i + 1, "TeamName": t, "PointsPlus": p, "PointsMinus": 36 - p}
                for i, (t, p) in enumerate((("TV Musterbach 2", 31), (me + " 2", 28), ("HSG Nordhausen 2", 22)))]
    db.execute("UPDATE bwhv_staffeln SET table_json=? WHERE id=?", (json.dumps(table_h2), st_h2))
    # Holzmedaille: Herren 1 auf Platz 6
    st_h1 = ins("bwhv_staffeln", season_id=season, code="M-KL-DEMO", name="Kreisliga Herren Demo",
                org_id=216, period_id="demo")
    table_h1 = [{"Position": i + 1, "TeamName": t, "PointsPlus": p, "PointsMinus": 36 - p}
                for i, (t, p) in enumerate((("SG Beispielhausen", 30), ("TSV Probstadt", 27), ("HSG Nordhausen", 24),
                                            ("TV Musterbach", 21), ("SV Nebenort", 19), (me, 17)))]
    db.execute("UPDATE bwhv_staffeln SET table_json=? WHERE id=?", (json.dumps(table_h1), st_h1))

    db.execute("UPDATE games SET external_id=? WHERE id=?", ("J20261017", games["dj_p1"]))
    dj_bid = ins("bwhv_games", staffel_id=st_j, game_no="J20261017", sgid="", game_id=games["dj_p1"],
                 date=S("2026-10-17"), time="14:00", home_team="TSV Probstadt", guest_team=me,
                 home_goals=24, guest_goals=19, home_goals_ht=11, guest_goals_ht=10)

    h1_bid = db.execute("SELECT id FROM bwhv_games WHERE game_id=?", (games["h1_p3"],)).fetchone()[0]
    d1_bid = db.execute("SELECT id FROM bwhv_games WHERE game_id=?", (games["d1_p2"],)).fetchone()[0]
    sent = S("2026-10-18 18:30:00")
    ins("result_announcements", kind="placement", staffel_id=st_d, team_id=teams["d1"], team_name=me, place=1, notified_at=sent)
    ins("result_announcements", kind="placement", staffel_id=st_h2, team_id=teams["h2"], team_name=me + " 2", place=2, notified_at=sent)
    ins("result_announcements", kind="placement", staffel_id=st_j, team_id=teams["dj"], team_name=me, place=3, notified_at=sent)
    ins("result_announcements", kind="placement", staffel_id=st_h1, team_id=teams["h1"], team_name=me, place=6, notified_at=sent)
    ins("result_announcements", kind="result", bwhv_game_id=h1_bid, game_id=games["h1_p3"], notified_at=sent)
    ins("result_announcements", kind="result", bwhv_game_id=d1_bid, game_id=games["d1_p2"], notified_at=sent)
    d1_draw = db.execute("SELECT id FROM bwhv_games WHERE game_id=?", (games["d1_p1"],)).fetchone()[0]
    ins("result_announcements", kind="result", bwhv_game_id=d1_draw, game_id=games["d1_p1"], notified_at=sent)
    last = ins("result_announcements", kind="result", bwhv_game_id=dj_bid, game_id=games["dj_p1"], notified_at=sent)
    for (uid,) in db.execute("SELECT id FROM users WHERE id <> ?", (fan,)).fetchall():
        ins("game_result_acks", user_id=uid, last_id=last)
    # Event-Log der Elternteil-Persona (Kind in der D-Jugend), wie es der Versand
    # schreibt (Texte aus Announcement.Title/Body, Sammelmeldung aus sendBundled):
    # eigene Platzierung einzeln, Vereins-Platzierung einzeln, Vereinsergebnisse gebündelt.
    for cat, title, body, url, ago in (
            ("ergebnisse_verein", "2 neue Ergebnisse",
             "Herren männlich 1 – HSG Nordhausen 31:27 · Damen weiblich – TSV Probstadt 29:23", "/", "-3 hours"),
            ("ergebnisse_verein", "Meister! Damen weiblich",
             "Abschlusstabelle Landesliga Damen Demo · 33:3 Punkte", f"/staffeln?staffel={st_d}", "-2 hours"),
            ("ergebnisse_eigene", "Platz 3! D-Jugend männlich",
             "Abschlusstabelle Bezirksliga D-Jugend Demo · 13:7 Punkte", f"/staffeln?staffel={st_j}", "-1 hours")):
        db.execute("INSERT INTO user_events (user_id, category, title, body, url, created_at) "
                   "VALUES (?, ?, ?, ?, ?, datetime('now', ?))", (parent_u, cat, title, body, url, ago))


@section("Dienst-Motivation")
def _():
    # Change dienst-motivation: drei Eltern der D-Jugend, je eine offene Einladung
    # (Einladung, Countdown, Teamziel). Der Feed rechnet live gegen die echte Uhr
    # des Servers, deshalb liegen diese Heimspiele relativ zu date.today(), nicht
    # zu TODAY. Sechs weitere Familien haben schon Dienste übernommen (Danke-Karte,
    # Teamziel-Fortschritt).
    real = date.today()

    def rd(offset):
        return (real + timedelta(days=offset)).isoformat()

    howto = "1. Kasse holen\n2. Kuchen auslegen\n3. Nach dem Spiel abrechnen"
    kuchen = ins("duty_types", name="Kuchenverkauf", target_role="elternteil", hours_value=2.0, instruction_md=howto)
    zeit = ins("duty_types", name="Zeitnehmer", target_role="elternteil", hours_value=2.0, instruction_md=howto)
    grill = ins("duty_types", name="Grill", target_role="elternteil", hours_value=2.0)
    abbau = ins("duty_types", name="Abbau", target_role="elternteil", hours_value=1.0)

    def slot(gid, team, day, time, dtype, total, filled=0, by=()):
        sid = ins("duty_slots", event_name="Heimspieltag", event_date=day, event_time=time, duty_type_id=dtype,
                  slots_total=total, slots_filled=filled, team_id=teams[team], season_id=season, game_id=gid,
                  hours_value=db.execute("SELECT hours_value FROM duty_types WHERE id=?", (dtype,)).fetchone()[0])
        for uid in by:
            ins("duty_assignments", duty_slot_id=sid, user_id=uid)
        return sid

    # Familien, die schon geholfen haben (Kinder 4–9 der D-Jugend)
    helpers = []
    for i, mid in enumerate(M["dj"][4:10]):
        uid = user(f"familie{i + 1}.dienste@beispiel.de", "Eltern", f"Familie {i + 1}")
        ins("family_links", parent_user_id=uid, member_id=mid)
        helpers.append(uid)
    past = game("dj_x0", "dj", rd(-12), "11:00", "TV Musterbach", True, v_home)
    slot(past, "dj", rd(-12), "10:00", kuchen, 6, 6, helpers)
    slot(past, "dj", rd(-12), "11:00", zeit, 2, 2, helpers[:2])
    slot(past, "dj", rd(-12), "13:00", abbau, 4, 4, helpers[2:6])
    slot(past, "dj", rd(-12), "09:00", grill, 18, 18)

    inv = game("dj_x1", "dj", rd(4), "15:00", "TV Musterstadt", True, v_home)
    s_inv = slot(inv, "dj", rd(4), "14:00", kuchen, 2)
    slot(inv, "dj", rd(4), "15:00", zeit, 1)
    cd = game("dj_x2", "dj", rd(2), "11:00", "HSG Nordhausen", True, v_home)
    slot(cd, "dj", rd(2), "12:00", grill, 4, 3, helpers[:3])
    slot(cd, "dj", rd(2), "18:30", abbau, 3, 2, helpers[3:5])
    slot(cd, "dj", rd(2), "11:00", zeit, 2, 1, helpers[5:6])
    slot(cd, "dj", rd(2), "10:00", kuchen, 6, 6)

    last = db.execute("SELECT COALESCE(MAX(id), 0) FROM result_announcements").fetchone()[0]
    week = real.isocalendar()
    for email, fn, child, kind, extra in (
            ("dienst.einladung@beispiel.de", "Jana", M["dj"][1], "einladung",
             dict(game_id=inv, slot_id=s_inv, day=rd(4), dedup_key=f"einladung:game:{inv}")),
            ("dienst.countdown@beispiel.de", "Tom", M["dj"][2], "countdown",
             dict(day=rd(2), dedup_key=f"countdown:{rd(2)}")),
            ("dienst.teamziel@beispiel.de", "Mia", M["dj"][3], "teamziel",
             dict(dedup_key=f"teamziel:{teams['dj']}:{week[0]}-W{week[1]:02d}"))):
        uid = user(email, fn, "Musterfrau")
        ins("family_links", parent_user_id=uid, member_id=child)
        ins("game_result_acks", user_id=uid, last_id=last)
        ins("duty_nudges", user_id=uid, kind=kind, team_id=teams["dj"], **extra)
        ids[f"nudge_{kind}"] = uid


ids["training"] = next((t for t, past, day in trainings if day.isoformat() == S("2026-10-20")), None)
# Rückmelde-Übersicht im Termin-Detail: Voreinstellung als Symbol neben dem Balken
db.execute("UPDATE training_sessions SET rsvp_default_players='confirmed' WHERE id=?", (ids["training"],))
with open(IDS, "w") as f:
    json.dump(ids, f, indent=2)
print("seed.py: angelegt " + ", ".join(f"{k}={v}" for k, v in sorted(counts.items())))
print(f"seed.py: übersprungen: {skipped or 'nichts'}")
print(f"seed.py: IDs {ids}")
