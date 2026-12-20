package policy

import (
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// Principal is a lightweight, cycle-free representation of the authenticated caller.
// Construct it from *auth.Claims via claims.Principal() (in the handler layer).
//
// Grant trägt die effektiven Rechte (vereinsfunktionen-rechte): Club, Team,
// TeamKader, Keys. Prüfungen laufen über Can/CanAny/CanInKader, nie über
// Funktionsschlüssel.
type Principal struct {
	UserID    int
	Role      string
	IsParent  bool
	HasMember bool
	rights.Grant
}

// Can meldet eine vereinsweite Stufe von mindestens l (admin immer).
func Can(p *Principal, b rights.Block, l rights.Level) bool {
	return p.Role == "admin" || p.Can(b, l)
}

// CanAny meldet die Stufe vereinsweit oder für irgendeine Mannschaft — für
// Tier-Gates und Sichtbarkeit; das Objekt prüft der Handler.
func CanAny(p *Principal, b rights.Block, l rights.Level) bool {
	return p.Role == "admin" || p.CanAny(b, l)
}

// CanInKader meldet die Stufe vereinsweit oder mannschaftsgebunden für kaderID.
func CanInKader(p *Principal, b rights.Block, l rights.Level, kaderID int) bool {
	return p.Role == "admin" || p.CanInKader(b, l, kaderID)
}

// NavItem represents a navigation entry returned by /api/me.
type NavItem struct {
	Label string `json:"label"`
	Route string `json:"route"`
}

// IsTrainerLike: Trainings pflegen, vereinsweit oder für eine Mannschaft
// (Seed: trainer, sportliche_leitung; plus admin).
func IsTrainerLike(p *Principal) bool {
	return CanAny(p, rights.Training, rights.Write)
}

// IsVorstandLike: Mitglieder bearbeiten (Seed: vorstand; plus admin). Nur noch
// für Stellen, die fachlich die Mitgliederverwaltung meinen.
func IsVorstandLike(p *Principal) bool {
	return Can(p, rights.Mitglieder, rights.Write)
}

// IsMatchReportReviewer: Spielberichte prüfen und veröffentlichen
// (spielberichte: write; Seed: medien, vorstand; plus admin).
func IsMatchReportReviewer(p *Principal) bool {
	return Can(p, rights.Spielberichte, rights.Write)
}

// IsKassiererLike: Finanzen pflegen (Bankdaten, SEPA-Stammdaten, Beitragslauf;
// Seed: kassierer, vorstand; plus admin).
func IsKassiererLike(p *Principal) bool {
	return Can(p, rights.Finanzen, rights.Write)
}

// CanReadMemberAdminFields returns true if the caller may see administrative member
// fields in the members list (exact date of birth, member number, account linkage).
// Pure trainers are kader-scoped and only get a reduced set: name, year of birth (not
// the exact date), pass number, club functions, plus sport fields.
//
// Vereinsweites kader: read genügt (seed-mapping.md Δ1): die sportliche Leitung
// sucht Personen für die Kaderpflege, ohne Mitglieder lesen zu dürfen.
func CanReadMemberAdminFields(p *Principal) bool {
	return Can(p, rights.Mitglieder, rights.Read) || Can(p, rights.Kader, rights.Read)
}

// CanEditMember returns true if the caller may edit the given member (identified by their user_id).
func CanEditMember(p *Principal, memberUserID int) bool {
	if Can(p, rights.Mitglieder, rights.Write) {
		return true
	}
	return memberUserID != 0 && p.UserID == memberUserID
}

// CanDeleteMember returns true if the caller may delete a member.
func CanDeleteMember(p *Principal) bool {
	return Can(p, rights.Mitglieder, rights.Write)
}

// CanEditGame returns true if the caller may create/edit/delete games.
func CanEditGame(p *Principal) bool {
	return CanAny(p, rights.Spielbetrieb, rights.Write)
}

// CanDeleteGame returns true if the caller may delete a game.
func CanDeleteGame(p *Principal) bool {
	return CanEditGame(p)
}

// CanViewAllGames returns true if the caller sees all games without team scoping.
func CanViewAllGames(p *Principal) bool {
	return Can(p, rights.Spielbetrieb, rights.Read)
}

// ScopeGamesQuery returns a SQL WHERE fragment and bound args for games queries.
// Games are assumed to be aliased "g" with a game_teams junction table.
// Trainers see only their teams' games; spieler/parents see games their teams play.
func ScopeGamesQuery(p *Principal) (where string, args []any) {
	if CanViewAllGames(p) {
		return "1=1", nil
	}
	if CanAny(p, rights.Spielbetrieb, rights.Read) {
		return `EXISTS (
			SELECT 1 FROM game_teams gt
			JOIN kader k ON k.team_id = gt.team_id AND k.season_id = g.season_id
			JOIN ` + appdb.StaffOf(rights.Spielbetrieb, rights.Read) + ` kt ON kt.kader_id = k.id
			JOIN members m ON m.id = kt.member_id
			WHERE gt.game_id = g.id AND m.user_id = ?
		)`, []any{p.UserID}
	}
	return `EXISTS (
		SELECT 1 FROM game_teams gt2
		JOIN team_memberships tm ON tm.team_id = gt2.team_id AND tm.season_id = g.season_id
		WHERE gt2.game_id = g.id AND (
			EXISTS(SELECT 1 FROM members m WHERE m.id = tm.member_id AND m.user_id = ?)
			OR EXISTS(SELECT 1 FROM family_links fl WHERE fl.member_id = tm.member_id AND fl.parent_user_id = ?)
		)
	)`, []any{p.UserID, p.UserID}
}

// CanEditKader returns true if the caller may create/edit/delete kader.
func CanEditKader(p *Principal) bool {
	return CanAny(p, rights.Kader, rights.Write)
}

// CanEditDutySlot returns true if the caller may create/edit/delete duty slots.
func CanEditDutySlot(p *Principal) bool {
	return CanAny(p, rights.Dienste, rights.Write)
}

// CanRemoveDutyAssignment returns true if the caller may remove another
// person's duty assignment (dienst-nachtragen): Vorstand/Admin räumen falsche
// oder verwaiste Einträge ab, damit sich andere eintragen können.
func CanRemoveDutyAssignment(p *Principal) bool {
	return Can(p, rights.DiensteVerwaltung, rights.Write)
}

// CanFulfillAssignment returns true if the caller may mark an assignment as fulfilled.
// Seit vereinsfunktionen-rechte über dienste: write — der Vorstand darf damit
// auch abhaken (seed-mapping.md Δ3, beschlossen).
func CanFulfillAssignment(p *Principal) bool {
	return CanAny(p, rights.Dienste, rights.Write)
}

// CanManageTrainings returns true if the caller may create/edit trainings.
// Mirrors the POST /api/training-series gate (trainer + sportliche_leitung, plus admin).
func CanManageTrainings(p *Principal) bool {
	return IsTrainerLike(p)
}

// CanManageDocuments returns true if the caller may manage the document tree.
func CanManageDocuments(p *Principal) bool {
	return p.Role == "admin"
}

// CanBroadcast returns true if the caller may send announcements at all.
//
// Trainer sind wieder dabei: eine Mitteilung bleibt im eigenen Tab stehen,
// während eine Gruppennachricht aus dem Verlauf scrollt — der Kanal ist deshalb
// nicht deckungsgleich mit der Team-Standardgruppe des Chats, auch wenn er
// dieselben Leute erreicht (mitteilung-team-gruppen).
//
// Die Capability ist bewusst grob: *woran* jemand senden darf, entscheidet sie
// nicht. Vereinsweite Ziele bleiben admin/vorstand/sportliche_leitung
// vorbehalten, Team-Gruppen stehen dem Kader-Trainer der aktiven Saison offen —
// beides prüft chat.allowedTargets gegen die DB, weil die Kader-Zugehörigkeit
// nicht im JWT steht. Ein Trainer ohne Kader hat hier true, bekommt vom Server
// aber jedes Ziel abgelehnt; der Composer zeigt ihm deshalb die Ziel-Liste aus
// GET /api/chat/broadcast-targets und nicht bloß diese Capability.
func CanBroadcast(p *Principal) bool {
	return CanAny(p, rights.Mitteilungen, rights.Write)
}

// CanModerateChat returns true if the caller may delete other users' chat messages.
func CanModerateChat(p *Principal) bool {
	return p.Role == "admin"
}

// CanSuppressEventNotification returns true if the caller may delete a game,
// training or duty slot *without* notifying the affected people.
//
// Deliberately narrower than the delete right itself: CanDeleteGame (and
// trainings.hasTeamAccess) also cover trainer and sportliche_leitung. A trainer
// may cancel a game, but the team always hears about it. Suppression exists for
// corrections — import duplicates, typo events — where an "abgesagt" push to
// players and parents would be pure noise.
//
// Callers must treat a silent request from someone without this right as
// "notify anyway", not as an error: the deletion itself is allowed, and failing
// it over an extra flag would block a legitimate action.
func CanSuppressEventNotification(p *Principal) bool {
	return Can(p, rights.TermineStill, rights.Write)
}

// CanBulkRegenDuties gates the mass duty-slot regeneration endpoints
// (/api/duty-slots/bulk-regen/*). Bewusst enger als CanManageDuties (das auch
// Trainer/sportliche Leitung erlaubt) — siehe CapBulkRegenDuties.
func CanBulkRegenDuties(p *Principal) bool {
	return Can(p, rights.DiensteMassenlauf, rights.Write)
}

// ScopeMembersQuery returns a SQL WHERE fragment that restricts a members query to the
// set visible to the caller. needsUserIDArg=true means the caller must supply Principal.UserID
// as the next query argument.
func ScopeMembersQuery(p *Principal) (where string, needsUserIDArg bool) {
	if CanReadMemberAdminFields(p) {
		return "1=1", false
	}
	return `EXISTS (
		SELECT 1 FROM kader k
		JOIN ` + appdb.StaffOf(rights.Kader, rights.Read) + ` kt ON kt.kader_id = k.id
		JOIN members tm ON tm.id = kt.member_id
		JOIN player_memberships pm ON pm.member_id = m.id AND pm.team_id = k.team_id
		WHERE tm.user_id = ?
	)`, true
}

// CanCreateRootFolder returns true if the caller may create a folder on the top level
// of /dokumente. Top-level folders have no parent whose ACL could authorize the write,
// so this is a standalone right: admin plus vorstand.
//
// Deliberately narrower than CapManageDocuments (blanket read+write on *every* folder,
// admin only): vorstand creates top-level folders and holds them afterwards through the
// created_by owner precedence in FolderAccess — not through a global override.
func CanCreateRootFolder(p *Principal) bool {
	return Can(p, rights.Dokumente, rights.Write)
}

// Capability constants used in /api/me responses.
const (
	CapManageMembers = "manage_members"
	CapManageGames   = "manage_games"
	CapImportGames   = "import_games"
	CapManageDuties  = "manage_duties"
	CapManageKader   = "manage_kader"
	CapManageUsers   = "manage_users"
	CapCloseUsers    = "close_users"
	// Kinderschutz-Nachweise: lesen (Übersicht) bzw. erfassen und Fristen setzen.
	CapChildProtectionRead  = "child_protection_read"
	CapChildProtectionWrite = "child_protection_write"
	// Spielerentwicklung: Runden und Bewertungen lesen bzw. bewerten, Runden
	// pflegen (in irgendeinem Kader); das Kompetenzprofil pflegt nur, wer den
	// Block vereinsweit schreibend trägt.
	CapPlayerDevelopmentRead  = "player_development_read"
	CapPlayerDevelopmentWrite = "player_development_write"
	CapCompetenciesManage     = "competencies_manage"
	// Vereinsweites Lesen: Abschnitt „Weitere Mannschaften“ in Mein Team
	// (spielerentwicklung-integriert; eine eigene Seite gibt es nicht mehr).
	CapPlayerDevelopmentOverview = "player_development_overview"
	CapManageSeasons             = "manage_seasons"
	CapManageClub                = "manage_club"
	CapManageFees                = "manage_fees"
	CapManageDutyTypes           = "manage_duty_types"
	CapImpersonate               = "impersonate"
	CapManageTrainings           = "manage_trainings"
	CapFulfillDuties             = "fulfill_duties"
	CapManageDocuments           = "manage_documents"
	CapCreateRootFolder          = "create_root_folder"
	CapBroadcast                 = "broadcast_messages"
	CapModerateChat              = "moderate_chat"

	CapSuppressEventNotification = "suppress_event_notification"

	// CapBulkRegenDuties ist bewusst enger als CapManageDuties (das auch Trainer
	// haben): ein Lauf über die Restsaison kann hunderte Slots löschen/neu
	// anlegen. Gleiche Begründung und gleiches Tier wie CapImportGames.
	CapBulkRegenDuties = "bulk_regen_duties"

	// CapPollBwhv erlaubt den manuellen Anstoß des BWHV-Abrufs einer Staffel.
	// Wie CapBulkRegenDuties bewusst eng (Vorstand/Admin): der Lauf greift nach
	// außen, das Lesen der Staffeldaten steht dagegen allen Eingeloggten offen.
	CapPollBwhv = "poll_bwhv"

	// CapReviewMatchReports: Spielberichte prüfen und veröffentlichen
	// (IsMatchReportReviewer). Seit vereinsfunktionen-rechte eine Capability,
	// damit das Frontend nicht mehr die Funktionen medien/vorstand prüft.
	CapReviewMatchReports = "review_match_reports"

	// CapManageClubFunctions: Verwaltung → Vereinsfunktionen (CanManageClubFunctions).
	CapManageClubFunctions = "manage_club_functions"
)

// CanManageClubFunctions: Vereinsfunktionen und ihre Rechte pflegen — System-
// Rolle admin oder die Pflegefunktion (rights.MaintainerKey, E6). Was genau
// der Vorstand ändern darf, prüft internal/clubfunctions gegen die DB.
func CanManageClubFunctions(p *Principal) bool {
	return p.Role == "admin" || p.HasKey(rights.MaintainerKey)
}

// Capabilities returns the list of capability strings for a given principal.
func Capabilities(p *Principal) []string {
	caps := []string{}
	add := func(ok bool, c ...string) {
		if ok {
			caps = append(caps, c...)
		}
	}
	add(Can(p, rights.Mitglieder, rights.Write), CapManageMembers)
	add(CanEditGame(p), CapManageGames)
	// CapImportGames ist bewusst enger als CapManageGames: der H4A-Import nimmt
	// fremde Zugangsdaten entgegen und schreibt den halben Spielplan.
	add(Can(p, rights.SpielplanImport, rights.Write), CapImportGames)
	add(CanEditDutySlot(p), CapManageDuties)
	add(CanEditKader(p), CapManageKader)
	add(Can(p, rights.Nutzer, rights.Write), CapManageUsers)
	add(Can(p, rights.KontenSchliessen, rights.Write), CapCloseUsers)
	add(Can(p, rights.Kinderschutz, rights.Read), CapChildProtectionRead)
	add(Can(p, rights.Kinderschutz, rights.Write), CapChildProtectionWrite)
	add(CanAny(p, rights.Spielerentwicklung, rights.Read), CapPlayerDevelopmentRead)
	add(CanAny(p, rights.Spielerentwicklung, rights.Write), CapPlayerDevelopmentWrite)
	add(Can(p, rights.Spielerentwicklung, rights.Write), CapCompetenciesManage)
	add(Can(p, rights.Spielerentwicklung, rights.Read), CapPlayerDevelopmentOverview)
	add(Can(p, rights.Vereinsdaten, rights.Write), CapManageSeasons)
	add(Can(p, rights.DiensteVerwaltung, rights.Write), CapManageDutyTypes)
	// Vereins-Stammdaten (SEPA) und Beitragswesen — steuert die
	// Einstellungen-Tabs „Verein" und „Beiträge".
	add(IsKassiererLike(p), CapManageClub, CapManageFees)
	add(CanManageTrainings(p), CapManageTrainings)
	add(CanFulfillAssignment(p), CapFulfillDuties)
	add(CanBroadcast(p), CapBroadcast)
	add(CanCreateRootFolder(p), CapCreateRootFolder)
	// Stummes Löschen — enger als das Löschrecht selbst, siehe
	// CanSuppressEventNotification.
	add(CanSuppressEventNotification(p), CapSuppressEventNotification)
	add(CanBulkRegenDuties(p), CapBulkRegenDuties)
	add(Can(p, rights.SpielplanImport, rights.Write), CapPollBwhv)
	add(IsMatchReportReviewer(p), CapReviewMatchReports)
	add(CanManageClubFunctions(p), CapManageClubFunctions)
	add(p.Role == "admin", CapImpersonate, CapManageDocuments, CapModerateChat)
	return caps
}

// NavFor returns the ordered list of navigation items for a given principal,
// using the actual frontend route paths.
func NavFor(p *Principal) []NavItem {
	nav := []NavItem{}

	// Nutzer
	nav = append(nav, NavItem{"Dashboard", "/"})
	// „Mein Profil" für alle mit eigenem Mitglieds-Datensatz oder Elternteilen.
	// Reine Admin-Accounts ohne Mitglied/Kind (Beispiel: initialer Setup-Admin)
	// sehen den Eintrag nicht — für sie ist /profil leer.
	if p.Role != "admin" || p.HasMember || p.IsParent {
		nav = append(nav, NavItem{"Mein Profil", "/profil"})
	}

	// Spielbetrieb — visible to all
	nav = append(nav, NavItem{"Kalender", "/kalender"})
	nav = append(nav, NavItem{"Termine", "/termine"})
	nav = append(nav, NavItem{"Videos", "/videos"})
	nav = append(nav, NavItem{"Staffeln", "/staffeln"})
	// Anwesenheits-Statistik und Mannschaftsübersicht des Trainingstagebuchs:
	// Trainer, sportliche Leitung, Admin und Vorstand. Vorstand liest über alle
	// Mannschaften und Übungsgruppen mit (attendance.seesAllStats,
	// canSeeTeamDiary), weil die Vereinsverwaltung denselben Überblick wie die
	// sportliche Leitung braucht.
	if CanAny(p, rights.Training, rights.Read) {
		nav = append(nav, NavItem{"Anwesenheit", "/anwesenheit"})
		nav = append(nav, NavItem{"Trainingstagebuch", "/trainingstagebuch"})
	}
	// Eigenes Trainingstagebuch: ausschließlich für Spieler. Ein Mitglieds-
	// Datensatz allein genügt nicht — Trainer, Vorstand, Kassierer und
	// Elternteile mit eigenem Mitglied trainieren nicht als Spieler und führen
	// deshalb kein eigenes Tagebuch. Das Tagebuch der Kinder erreichen Eltern
	// über den Tab auf der Kind-Profilseite, nicht über diesen Eintrag.
	// Spiegelt die Tab-Sichtbarkeit im Frontend (hasPlayerFunction) und das
	// Schreibrecht in trainingdiary.CreateEntry. Eigenschaft „zählt als Spieler".
	if p.Player {
		nav = append(nav, NavItem{"Mein Trainingstagebuch", "/profil/trainingstagebuch"})
	}

	// Verein — visible to all
	nav = append(nav, NavItem{"Mein Team", "/mein-team"})
	nav = append(nav, NavItem{"Dokumente", "/dokumente"})
	nav = append(nav, NavItem{"Dienste", "/dienste"})
	// Rangliste für alle: der Scope (eigene Teams bzw. alle für Vorstand) wird
	// serverseitig in GET /api/duty-fairness/rangliste aufgelöst.
	nav = append(nav, NavItem{"Dienst-Rangliste", "/dienste/rangliste"})
	nav = append(nav, NavItem{"Mitfahrten", "/mitfahrgelegenheiten"})
	nav = append(nav, NavItem{"Nachrichten", "/chat"})
	nav = append(nav, NavItem{"Spielberichte", "/spielberichte"})
	// Berichte zur Prüfung — Freigeber (Vereinsfunktion medien/vorstand + Admin).
	if IsMatchReportReviewer(p) {
		nav = append(nav, NavItem{"Berichte prüfen", "/spielberichte/pruefen"})
	}

	// Verwaltung — role-restricted
	if CanAny(p, rights.Kader, rights.Read) {
		nav = append(nav, NavItem{"Kader", "/kader"})
	}
	// Übungsgruppen: äquivalent zum Kader auch für Trainer/sportliche Leitung
	// sichtbar — sie legen ihre eigenen Gruppen an, statt dafür den Vorstand zu
	// brauchen (die Routen liegen jetzt im selben Tier wie /api/kader).
	if CanAny(p, rights.Kader, rights.Read) {
		nav = append(nav, NavItem{"Übungsgruppen", "/uebungsgruppen"})
	}
	if Can(p, rights.Nutzer, rights.Write) {
		nav = append(nav, NavItem{"Nutzerverwaltung", "/nutzer"})
	}
	if Can(p, rights.Mitglieder, rights.Read) {
		nav = append(nav, NavItem{"Mitglieder", "/mitglieder"})
	}
	if Can(p, rights.Kinderschutz, rights.Read) {
		nav = append(nav, NavItem{"Kinderschutz", "/kinderschutz"})
	}
	if Can(p, rights.Finanzen, rights.Read) {
		nav = append(nav, NavItem{"Beitragslauf", "/beitragslauf"})
	}

	// Einstellungen — je Bereich eine Seite direkt im Menü; /einstellungen selbst
	// leitet nur weiter (erster Bereich, alte ?tab=-Links). Jeder Bereich
	// hängt am Recht seiner Schreib-Routen (Change menue-einstellungen-system),
	// damit kein Abschnitt erscheint, dessen Speichern 403 gäbe.
	areas := SettingsAreas(p)
	if len(areas) > 0 {
		nav = append(nav, NavItem{"Einstellungen", "/einstellungen"})
		nav = append(nav, areas...)
	}

	// System — nur System-Rolle admin. Wartungsmodus: Bypass-Nutzer, kann sich
	// selbst nicht aussperren. Aktivitätsprotokoll: zeigt Verhalten einzelner
	// Nutzer, deshalb nicht vorstand (Change audit-log).
	if p.Role == "admin" {
		nav = append(nav, NavItem{"Wartungsmodus", "/system/wartung"})
		nav = append(nav, NavItem{"Aktivitätsprotokoll", "/system/protokoll"})
	}

	return nav
}

// SettingsAreas liefert die Bereiche der Einstellungen, die p sieht, je am
// Recht der Schreib-Routen des Bereichs (router.go):
//
//	Verein              vereinsdaten: write (Saisons, Altersklassen, Stammvereine, Orte, Datenschutz)
//	Mitglieder          mitglieder: write (Begrüßungsmail)
//	Funktionen/Rechte   Pflegefunktion (CanManageClubFunctions)
//	Dienste             dienste_verwaltung: write (Typen, Vorlagen, Bewirtung, Ausrichter, Motivation)
//	Finanzen            finanzen: read (Vereins-/SEPA-Stammdaten, Beitragssätze, Tresor)
//	Spielerentwicklung  spielerentwicklung: write vereinsweit (Kompetenzen)
//
// Veranstaltungsorte pflegen Trainer und sportliche Leitung zusätzlich über den
// Spielbetrieb (seed-mapping.md Δ2); der Bereich Verein bleibt bei den Vereinsdaten.
func SettingsAreas(p *Principal) []NavItem {
	areas := []NavItem{}
	add := func(ok bool, label, route string) {
		if ok {
			areas = append(areas, NavItem{label, route})
		}
	}
	add(Can(p, rights.Vereinsdaten, rights.Write), "Verein", "/einstellungen/verein")
	add(Can(p, rights.Mitglieder, rights.Write), "Mitglieder", "/einstellungen/mitglieder")
	add(CanManageClubFunctions(p), "Funktionen und Rechte", "/einstellungen/funktionen")
	add(Can(p, rights.DiensteVerwaltung, rights.Write), "Dienste", "/einstellungen/dienste")
	add(Can(p, rights.Finanzen, rights.Read), "Finanzen", "/einstellungen/finanzen")
	add(Can(p, rights.Spielerentwicklung, rights.Write), "Spielerentwicklung", "/einstellungen/spielerentwicklung")
	return areas
}
