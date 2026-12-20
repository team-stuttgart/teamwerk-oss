package members

import (
	"context"
	"database/sql"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"net/http"
	"strconv"
	"strings"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Platzhalter der Tresor-Spalten. Der Server besitzt keinen Schlüssel (Modell B) und
// liefert deshalb immer "gesperrt"; der Browser ersetzt den Wert durch den Klartext,
// wenn der Tresor entsperrt ist.
const exportVaultLocked = "gesperrt"

// Tresor-Spalten; das Frontend findet sie über diese Überschriften.
const (
	exportColAccountHolder = "Kontoinhaber"
	exportColIBAN          = "IBAN"
)

var exportHeader = []string{
	"Mitgliedsnummer", "Vorname", "Nachname", "Geburtsdatum", "Geschlecht", "Status",
	"Vereinsfunktionen", "Passnummer", "Handball360-ID", "Trikotnummer", "Position", "Stammverein",
	"Straße", "PLZ", "Ort", "Eintrittsdatum", "Austrittsdatum",
	"DSGVO_Verarbeitung", "DSGVO_Verarbeitung_Datum", "DSGVO_Weitergabe", "DSGVO_Weitergabe_Datum",
	"Foto_Veröffentlichung", "Foto_Veröffentlichung_Datum",
	"SEPA_Mandat", "SEPA_Mandat_Datum", "SEPA_Mandat_Dokument",
	"Beitragsfrei", "Beitragsfrei_Grund", "Zweitspielrecht",
	"Telefon_sichtbar", "Adresse_sichtbar", "Email_sichtbar", "Teamübergreifend_sichtbar",
	"Chat_sichtbar", "Abwesenheiten_öffentlich",
	"Willkommensmail_gesendet", "Angelegt", "Geändert",
	"Benutzer_Email", "Telefon", "Erziehungsberechtigter1_Email", "Erziehungsberechtigter2_Email",
	exportColAccountHolder, exportColIBAN,
}

// exportBankEnvelope ist der clientseitig verschlüsselte Bankdaten-Umschlag einer Zeile.
type exportBankEnvelope struct {
	BankCiphertext string `json:"bank_ciphertext"`
	BankDekEnc     string `json:"bank_dek_enc"`
}

// memberExport ist die Antwort von GET /api/members/export. Die CSV baut der Browser:
// nur er kann die Tresor-Spalten entschlüsseln. Bank[i] gehört zu Rows[i] (nil = keine
// Bankdaten hinterlegt).
type memberExport struct {
	Header []string              `json:"header"`
	Rows   [][]string            `json:"rows"`
	Bank   []*exportBankEnvelope `json:"bank"`
}

// GET /api/members/export — alle Mitgliedsdaten für den CSV-Export (vorstand/kassierer/admin).
func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	functions, err := h.exportStringLists(ctx,
		`SELECT member_id, function FROM member_club_functions ORDER BY member_id, function`)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	// Telefonnummern wie in GET /api/members/{id}: admin/vorstand immer, sonst nur bei
	// freigegebener Sichtbarkeit (user_visibility.phones_visible).
	claims := auth.ClaimsFromCtx(ctx)
	seesAllPhones := claims != nil && claims.Can(rights.Mitglieder, rights.Write)
	seesBank := claims != nil && claims.Can(rights.Finanzen, rights.Read)
	phones, err := h.exportStringLists(ctx,
		`SELECT m.id, p.label || ': ' || p.number
		 FROM members m JOIN user_phones p ON p.user_id = m.user_id
		 LEFT JOIN user_visibility uv ON uv.user_id = m.user_id
		 WHERE ? OR COALESCE(uv.phones_visible,0) = 1
		 ORDER BY m.id, p.sort_order, p.id`, seesAllPhones)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	parents, err := h.exportStringLists(ctx,
		`SELECT fl.member_id, u.email
		 FROM family_links fl JOIN users u ON u.id = fl.parent_user_id
		 ORDER BY fl.member_id, fl.parent_user_id`)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}

	rows, err := h.db.QueryContext(ctx,
		`SELECT m.id, COALESCE(m.member_number,''), m.first_name, m.last_name,
		        COALESCE(substr(m.date_of_birth,1,10),''), m.gender, m.status,
		        COALESCE(m.pass_number,''), COALESCE(m.handball_360_id,''), m.jersey_number,
		        m.positions, COALESCE(sv.name, m.home_club, ''),
		        COALESCE(m.street,''), COALESCE(m.zip,''), COALESCE(m.city,''),
		        COALESCE(substr(m.join_date,1,10),''), COALESCE(substr(m.exit_date,1,10),''),
		        m.dsgvo_verarbeitung, COALESCE(substr(m.dsgvo_verarbeitung_date,1,10),''),
		        m.dsgvo_weitergabe, COALESCE(substr(m.dsgvo_weitergabe_date,1,10),''),
		        m.foto_veroeffentlichung, COALESCE(substr(m.foto_veroeffentlichung_date,1,10),''),
		        m.sepa_mandat, COALESCE(substr(m.sepa_mandat_date,1,10),''),
		        COALESCE(m.sepa_mandat_path,'') <> '',
		        m.beitragsfrei, COALESCE(m.beitragsfrei_grund,''), m.zweitspielrecht,
		        m.phones_visible, m.address_visible, m.email_visible, m.cross_team_visible,
		        m.chat_visible, m.absences_public,
		        COALESCE(m.welcome_email_sent_at,''), COALESCE(m.created_at,''), COALESCE(m.updated_at,''),
		        COALESCE(u.email,''),
		        COALESCE(ms.ciphertext,''), COALESCE(ms.dek_enc_vorstand,'')
		 FROM members m
		 LEFT JOIN stammvereine sv ON sv.id = m.home_club_id
		 LEFT JOIN users u ON u.id = m.user_id
		 LEFT JOIN member_sensitive ms ON ms.member_id = m.id
		 ORDER BY m.last_name, m.first_name, m.id`)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer rows.Close()

	out := memberExport{Header: exportHeader, Rows: [][]string{}, Bank: []*exportBankEnvelope{}}
	for rows.Next() {
		var id int
		var memberNum, first, last, dob, gender, status, pass, h360, homeClub string
		var positions PositionList
		var street, zip, city, joinDate, exitDate string
		var dsgvoV, dsgvoW, foto, sepa, sepaDoc, beitragsfrei, zweitspiel bool
		var dsgvoVDate, dsgvoWDate, fotoDate, sepaDate, beitragsfreiGrund string
		var phonesVis, addrVis, emailVis, crossVis, chatVis, absPublic bool
		var welcome, created, updated, userEmail, ciphertext, dekEnc string
		var jersey sql.NullInt64
		if err := rows.Scan(&id, &memberNum, &first, &last, &dob, &gender, &status,
			&pass, &h360, &jersey, &positions, &homeClub,
			&street, &zip, &city, &joinDate, &exitDate,
			&dsgvoV, &dsgvoVDate, &dsgvoW, &dsgvoWDate, &foto, &fotoDate,
			&sepa, &sepaDate, &sepaDoc, &beitragsfrei, &beitragsfreiGrund, &zweitspiel,
			&phonesVis, &addrVis, &emailVis, &crossVis, &chatVis, &absPublic,
			&welcome, &created, &updated, &userEmail, &ciphertext, &dekEnc); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		jerseyStr := ""
		if jersey.Valid {
			jerseyStr = strconv.FormatInt(jersey.Int64, 10)
		}
		parent1, parent2 := "", ""
		if p := parents[id]; len(p) > 0 {
			parent1 = p[0]
			if len(p) > 1 {
				parent2 = p[1]
			}
		}
		var bank *exportBankEnvelope
		vault := ""
		// Envelopes nur an das Finanzrecht, wie GET /api/members/{id}: eine
		// Funktion mit bloßem mitglieder: read bekäme sonst alle Bankdaten.
		if seesBank && ciphertext != "" && dekEnc != "" {
			bank = &exportBankEnvelope{BankCiphertext: ciphertext, BankDekEnc: dekEnc}
			vault = exportVaultLocked
		}
		out.Rows = append(out.Rows, []string{
			memberNum, first, last, dob, gender, status,
			strings.Join(functions[id], ", "), pass, h360, jerseyStr, strings.Join(positions, ", "), homeClub,
			street, zip, city, joinDate, exitDate,
			jaNein(dsgvoV), dsgvoVDate, jaNein(dsgvoW), dsgvoWDate,
			jaNein(foto), fotoDate,
			jaNein(sepa), sepaDate, jaNein(sepaDoc),
			jaNein(beitragsfrei), beitragsfreiGrund, jaNein(zweitspiel),
			jaNein(phonesVis), jaNein(addrVis), jaNein(emailVis), jaNein(crossVis),
			jaNein(chatVis), jaNein(absPublic),
			welcome, created, updated,
			userEmail, strings.Join(phones[id], ", "), parent1, parent2,
			vault, vault,
		})
		out.Bank = append(out.Bank, bank)
	}
	if err := rows.Err(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// exportStringLists sammelt (member_id, wert)-Zeilen zu einer Liste pro Mitglied.
func (h *Handler) exportStringLists(ctx context.Context, query string, args ...any) (map[int][]string, error) {
	rows, err := h.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]string{}
	for rows.Next() {
		var id int
		var v string
		if err := rows.Scan(&id, &v); err != nil {
			return nil, err
		}
		out[id] = append(out[id], v)
	}
	return out, rows.Err()
}

func jaNein(b bool) string {
	if b {
		return "ja"
	}
	return "nein"
}
