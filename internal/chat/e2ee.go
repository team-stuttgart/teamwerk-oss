package chat

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Ende-zu-Ende-Verschlüsselung (Change chat-ende-zu-ende). Der Server verwaltet
// öffentliche Schlüssel und Umschläge, kann aber nichts entschlüsseln. Er prüft
// nur Form, Zugehörigkeit und Aktualität; Signaturen prüfen die Clients.

// encPlaceholder steht in messages.body verschlüsselter Nachrichten und ist
// zugleich Push-Text.
const encPlaceholder = "Verschlüsselte Nachricht"

const (
	maxEnvelopeLen = 24 * 1024 // 2000 Zeichen Text + Schlüssel für 10 Bilder
	maxKeyFieldLen = 4 * 1024  // X-Wing-Pubkey: 1216 Byte, Umschlag: ~1200 Byte
	maxEpochBody   = 4 << 20
)

const (
	codeEpochStale         = "epoch_stale"
	codeEncryptionRequired = "encryption_required"
	codeEncryptionOff      = "encryption_off"
	codeIdentityExists     = "identity_exists"
	codeImpersonated       = "impersonated"
)

var errEpochStale = errors.New("chat key generation is stale")

func (h *Handler) e2eeMode() string {
	if h.cfg == nil {
		return ""
	}
	return h.cfg.ChatE2EE
}

func (h *Handler) e2eeOn() bool { return h.e2eeMode() == "on" }

type identityKey struct {
	ID      int    `json:"keyId"`
	UserID  int    `json:"userId"`
	KemPub  string `json:"kemPub"`
	SignPub string `json:"signPub"`
	SelfSig string `json:"selfSig"`
}

// envelope ist der äußere, für den Server lesbare Teil einer Nachricht.
type envelope struct {
	V     int    `json:"v"`
	Epoch int    `json:"e"`
	KeyID int    `json:"k"`
	IV    string `json:"iv"`
	CT    string `json:"ct"`
	Sig   string `json:"s"`
}

func validB64(s string, limit int) bool {
	if s == "" || len(s) > limit {
		return false
	}
	_, err := base64.StdEncoding.DecodeString(s)
	return err == nil
}

func validB64Bytes(s string, n int) bool {
	b, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(b) == n
}

// checkEnvelope prüft Form, Absenderschlüssel und Schlüssel-Generation.
// errEpochStale heißt: der Client muss zuerst einen neuen Chat-Schlüssel
// verteilen (Mitgliedschaft oder ein Konto-Schlüssel hat sich geändert).
func checkEnvelope(ctx context.Context, q queryer, convID, userID int, raw string) error {
	if len(raw) > maxEnvelopeLen {
		return errors.New("envelope too large")
	}
	var e envelope
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return err
	}
	if e.V != 1 || !validB64Bytes(e.IV, 12) || !validB64(e.CT, maxEnvelopeLen) || !validB64Bytes(e.Sig, 64) {
		return errors.New("malformed envelope")
	}
	epoch, stale, err := epochState(ctx, q, convID)
	if err != nil {
		return err
	}
	if stale || e.Epoch != epoch {
		return errEpochStale
	}
	var n int
	if err := q.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM chat_identity_keys k
		JOIN chat_epoch_members em ON em.user_id = k.user_id AND em.key_id = k.id
		WHERE k.id = ? AND k.user_id = ? AND k.revoked_at IS NULL
		  AND em.conversation_id = ? AND em.epoch = ?`,
		e.KeyID, userID, convID, epoch).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return errEpochStale
	}
	return nil
}

func writeEnvelopeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errEpochStale) {
		httpx.WriteError(w, r, http.StatusConflict, codeEpochStale, err)
		return
	}
	httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, err)
}

// keyHolders liefert die Personen, für die ein Chat-Schlüssel gelten muss, mit
// ihrem aktuellen Konto-Schlüssel (nil = noch keiner). Im Direktchat zählt auch,
// wer ihn ausgeblendet hat: die nächste Nachricht holt die Person zurück.
func keyHolders(ctx context.Context, q queryer, convID int) (map[int]*identityKey, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT cm.user_id, k.id, k.kem_pub, k.sign_pub, k.self_sig
		FROM conversation_members cm
		JOIN conversations c ON c.id = cm.conversation_id
		JOIN users u ON u.id = cm.user_id
		LEFT JOIN chat_identity_keys k ON k.user_id = cm.user_id AND k.revoked_at IS NULL
		WHERE cm.conversation_id = ? AND u.closed_at IS NULL
		  AND (cm.left_at IS NULL OR c.type = 'direct')`, convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]*identityKey{}
	for rows.Next() {
		var uid int
		var id sql.NullInt64
		var kem, sign, sig sql.NullString
		if err := rows.Scan(&uid, &id, &kem, &sign, &sig); err != nil {
			return nil, err
		}
		if id.Valid {
			out[uid] = &identityKey{ID: int(id.Int64), UserID: uid, KemPub: kem.String, SignPub: sign.String, SelfSig: sig.String}
		} else {
			out[uid] = nil
		}
	}
	return out, rows.Err()
}

// epochState ermittelt die aktuelle Generation und ob sie veraltet ist. Das wird
// bei jeder Prüfung aus dem Mitgliederstand berechnet statt an jeder Stelle
// gesetzt, die Mitglieder ändert: keine solche Stelle kann vergessen werden.
func epochState(ctx context.Context, q queryer, convID int) (int, bool, error) {
	var epoch int
	if err := q.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(epoch), 0) FROM chat_epoch_members WHERE conversation_id = ?`, convID).Scan(&epoch); err != nil {
		return 0, false, err
	}
	if epoch == 0 {
		return 0, true, nil
	}
	want, err := keyHolders(ctx, q, convID)
	if err != nil {
		return 0, false, err
	}
	rows, err := q.QueryContext(ctx,
		`SELECT user_id, key_id FROM chat_epoch_members WHERE conversation_id = ? AND epoch = ?`, convID, epoch)
	if err != nil {
		return 0, false, err
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var uid int
		var keyID sql.NullInt64
		if err := rows.Scan(&uid, &keyID); err != nil {
			return 0, false, err
		}
		cur, member := want[uid]
		if !member || (keyID.Valid && (cur == nil || cur.ID != int(keyID.Int64))) {
			return epoch, true, nil
		}
		seen++
	}
	return epoch, seen != len(want), rows.Err()
}

// checkEncMode lehnt Klartext ab, sobald die Verschlüsselung eingeschaltet ist,
// und Umschläge, solange sie es nicht ist. false = Antwort ist geschrieben.
func (h *Handler) checkEncMode(w http.ResponseWriter, r *http.Request, enc string) bool {
	switch {
	case enc == "" && h.e2eeOn():
		httpx.WriteError(w, r, http.StatusBadRequest, codeEncryptionRequired, nil)
		return false
	case enc != "" && !h.e2eeOn():
		httpx.WriteError(w, r, http.StatusConflict, codeEncryptionOff, nil)
		return false
	case enc != "" && auth.ClaimsFromCtx(r.Context()).ImpersonatedBy != nil:
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return false
	}
	return true
}

// requireEncryptedMedia verhindert, dass ein (fehlerhafter) Client Klartext-
// Bilder an eine verschlüsselte Nachricht hängt.
func requireEncryptedMedia(ctx context.Context, q queryer, ids []int) error {
	for _, id := range ids {
		var mime string
		if err := q.QueryRowContext(ctx, `SELECT mime_type FROM media WHERE id = ?`, id).Scan(&mime); err != nil {
			return err
		}
		if mime != "application/octet-stream" {
			return errInvalidMedia
		}
	}
	return nil
}

// GET /api/chat/e2ee/me
func (h *Handler) E2EEMe(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	resp := map[string]any{
		"mode":         h.e2eeMode(),
		"impersonated": claims.ImpersonatedBy != nil,
		"identity":     nil,
	}
	var k identityKey
	var backup string
	err := h.db.QueryRowContext(r.Context(),
		`SELECT id, user_id, kem_pub, sign_pub, self_sig, backup FROM chat_identity_keys
		 WHERE user_id = ? AND revoked_at IS NULL`, claims.UserID).
		Scan(&k.ID, &k.UserID, &k.KemPub, &k.SignPub, &k.SelfSig, &backup)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err == nil {
		resp["identity"] = k
		// Der verschlüsselte Schlüssel geht nur an die Person selbst.
		if claims.ImpersonatedBy == nil {
			resp["backup"] = backup
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// POST /api/chat/e2ee/identity {kemPub, signPub, selfSig, backup, replace}
//
// replace verwirft den bisherigen Schlüssel (Totalverlust von Gerät und Code).
// Alte Nachrichten bleiben dann für die Person unlesbar; ihre Kontakte sehen
// einen Hinweis.
func (h *Handler) CreateIdentity(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if h.e2eeMode() == "" {
		httpx.WriteError(w, r, http.StatusConflict, codeEncryptionOff, nil)
		return
	}
	if claims.ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return
	}
	var body struct {
		KemPub  string `json:"kemPub"`
		SignPub string `json:"signPub"`
		SelfSig string `json:"selfSig"`
		Backup  string `json:"backup"`
		Replace bool   `json:"replace"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	if !validB64Bytes(body.KemPub, 1216) || !validB64Bytes(body.SignPub, 32) ||
		!validB64Bytes(body.SelfSig, 64) || body.Backup == "" || len(body.Backup) > maxKeyFieldLen {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback()
	var existing int
	if err := tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM chat_identity_keys WHERE user_id = ? AND revoked_at IS NULL`, claims.UserID).Scan(&existing); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if existing > 0 && !body.Replace {
		httpx.WriteError(w, r, http.StatusConflict, codeIdentityExists, nil)
		return
	}
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE chat_identity_keys SET revoked_at = CURRENT_TIMESTAMP, backup = '' WHERE user_id = ? AND revoked_at IS NULL`,
		claims.UserID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	res, err := tx.ExecContext(r.Context(),
		`INSERT INTO chat_identity_keys (user_id, kem_pub, sign_pub, self_sig, backup) VALUES (?, ?, ?, ?, ?)`,
		claims.UserID, body.KemPub, body.SignPub, body.SelfSig, body.Backup)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	id, _ := res.LastInsertId()
	h.broadcastKeysChanged(r, claims.UserID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"keyId": id})
}

// PUT /api/chat/e2ee/backup {backup, sig}
//
// Neuer Wiederherstellungscode: dieselbe Identität, neu verschlüsselt. Die
// Unterschrift mit dem Konto-Schlüssel beweist, dass das Gerät ihn besitzt; eine
// gestohlene Sitzung allein kann die Sicherung nicht unbrauchbar machen.
func (h *Handler) UpdateBackup(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if h.e2eeMode() == "" {
		httpx.WriteError(w, r, http.StatusConflict, codeEncryptionOff, nil)
		return
	}
	if claims.ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return
	}
	var body struct {
		Backup string `json:"backup"`
		Sig    string `json:"sig"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	if !validB64(body.Backup, maxKeyFieldLen) || !validB64Bytes(body.Sig, ed25519.SignatureSize) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	var keyID int
	var signPub string
	err := h.db.QueryRowContext(r.Context(),
		`SELECT id, sign_pub FROM chat_identity_keys WHERE user_id = ? AND revoked_at IS NULL`, claims.UserID).
		Scan(&keyID, &signPub)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	pub, _ := base64.StdEncoding.DecodeString(signPub)
	sig, _ := base64.StdEncoding.DecodeString(body.Sig)
	// Gleiche Form wie signBackup in web/src/lib/chatE2ee/crypto.ts.
	msg := fmt.Sprintf("teamwerk-chat/v1/backup-update|%d|%d|%s", claims.UserID, keyID, body.Backup)
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, []byte(msg), sig) {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	if _, err := h.db.ExecContext(r.Context(),
		`UPDATE chat_identity_keys SET backup = ? WHERE id = ? AND revoked_at IS NULL`, body.Backup, keyID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// broadcastKeysChanged meldet allen Chat-Kontakten den neuen Konto-Schlüssel:
// ihre Geräte reichen ausstehende Chat-Schlüssel nach.
func (h *Handler) broadcastKeysChanged(r *http.Request, userID int) {
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT DISTINCT o.user_id FROM conversation_members me
		JOIN conversation_members o ON o.conversation_id = me.conversation_id AND o.left_at IS NULL
		WHERE me.user_id = ? AND me.left_at IS NULL`, userID)
	if err != nil {
		return
	}
	var ids []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		h.hub.BroadcastToUser(id, fmt.Sprintf("chat:keys-changed:%d", userID))
	}
}

type epochWrap struct {
	Epoch       int    `json:"epoch"`
	KeyID       int    `json:"keyId"`
	Wrapped     string `json:"wrapped"`
	SignerKeyID int    `json:"signerKeyId"`
	Sig         string `json:"sig"`
}

type keyMember struct {
	UserID int          `json:"userId"`
	Name   string       `json:"name"`
	Key    *identityKey `json:"key"`
}

// GET /api/chat/conversations/{id}/keys
//
// Alles, was ein Client zum Lesen und Schreiben braucht: Stand der Generation,
// Mitglieder mit öffentlichen Schlüsseln, die eigenen Umschläge und alle
// (auch widerrufenen) Schlüssel zur Signaturprüfung.
func (h *Handler) ConversationKeys(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	convID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	if !h.isMember(r, convID, claims.UserID) {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	fail := func(err error) {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
	}
	epoch, stale, err := epochState(r.Context(), h.db, convID)
	if err != nil {
		fail(err)
		return
	}
	holders, err := keyHolders(r.Context(), h.db, convID)
	if err != nil {
		fail(err)
		return
	}
	// Ausgetretene lesen nur noch ihren Verlauf: wer heute im Chat ist und
	// welche Schlüssel dazukamen, geht sie nichts mehr an.
	active := h.isActiveMember(r, convID, claims.UserID)
	members := make([]keyMember, 0, len(holders))
	for uid, k := range holders {
		if !active && uid != claims.UserID {
			continue
		}
		members = append(members, keyMember{UserID: uid, Name: h.senderName(r, uid, ""), Key: k})
	}

	wraps := []epochWrap{}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT epoch, key_id, wrapped, signer_key_id, sig FROM chat_epoch_members
		WHERE conversation_id = ? AND user_id = ? AND wrapped IS NOT NULL ORDER BY epoch`, convID, claims.UserID)
	if err != nil {
		fail(err)
		return
	}
	for rows.Next() {
		var e epochWrap
		if err := rows.Scan(&e.Epoch, &e.KeyID, &e.Wrapped, &e.SignerKeyID, &e.Sig); err != nil {
			rows.Close()
			fail(err)
			return
		}
		wraps = append(wraps, e)
	}
	rows.Close()

	signers := []identityKey{}
	rows, err = h.db.QueryContext(r.Context(), `
		SELECT id, user_id, kem_pub, sign_pub, self_sig FROM chat_identity_keys
		WHERE (? AND user_id IN (SELECT user_id FROM conversation_members WHERE conversation_id = ?))
		   OR id IN (SELECT signer_key_id FROM chat_epoch_members WHERE conversation_id = ? AND user_id = ?)
		   OR user_id IN (SELECT o.user_id FROM chat_epoch_members o
		                  JOIN chat_epoch_members mine ON mine.conversation_id = o.conversation_id AND mine.epoch = o.epoch
		                  WHERE o.conversation_id = ? AND mine.user_id = ?)`,
		active, convID, convID, claims.UserID, convID, claims.UserID)
	if err != nil {
		fail(err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var k identityKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.KemPub, &k.SignPub, &k.SelfSig); err != nil {
			fail(err)
			return
		}
		signers = append(signers, k)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"epoch": epoch, "stale": stale, "members": members, "wraps": wraps, "signers": signers,
	})
}

type wrapInput struct {
	UserID  int    `json:"userId"`
	KeyID   *int   `json:"keyId"`
	Wrapped string `json:"wrapped"`
	Sig     string `json:"sig"`
}

func (in wrapInput) valid() bool {
	return in.KeyID != nil && validB64(in.Wrapped, maxKeyFieldLen) && validB64Bytes(in.Sig, 64)
}

// ownKeyID liefert den aktiven Konto-Schlüssel des Aufrufers oder 0.
func ownKeyID(ctx context.Context, q queryer, userID int) (int, error) {
	var id int
	err := q.QueryRowContext(ctx,
		`SELECT id FROM chat_identity_keys WHERE user_id = ? AND revoked_at IS NULL`, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// POST /api/chat/conversations/{id}/epochs {epoch, members: [{userId, keyId, wrapped, sig}]}
//
// Neue Schlüssel-Generation. Die Mitgliederliste muss exakt dem Stand des
// Servers entsprechen, sonst 409: so kann kein Client jemanden vergessen oder
// eine ausgetretene Person weiter beliefern. Erlaubt ist das jederzeit, nicht nur
// bei veraltetem Stand: ein Client, der dem aktuellen Schlüssel nicht traut
// (fremde Unterschrift, zurückgedrehter Stand), ersetzt ihn, statt ihn zu nutzen.
func (h *Handler) CreateEpoch(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	convID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	if !h.isActiveMember(r, convID, claims.UserID) || claims.ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	if !h.e2eeOn() {
		httpx.WriteError(w, r, http.StatusConflict, codeEncryptionOff, nil)
		return
	}
	var body struct {
		Epoch   int         `json:"epoch"`
		Members []wrapInput `json:"members"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxEpochBody)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback()

	epoch, _, err := epochState(r.Context(), tx, convID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	holders, err := keyHolders(r.Context(), tx, convID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	own := holders[claims.UserID]
	if body.Epoch != epoch+1 || own == nil || len(body.Members) != len(holders) {
		httpx.WriteError(w, r, http.StatusConflict, codeEpochStale, nil)
		return
	}
	seen := map[int]bool{}
	for _, m := range body.Members {
		cur, member := holders[m.UserID]
		matches := (cur == nil && m.KeyID == nil) || (cur != nil && m.KeyID != nil && *m.KeyID == cur.ID)
		if !member || seen[m.UserID] || !matches {
			httpx.WriteError(w, r, http.StatusConflict, codeEpochStale, nil)
			return
		}
		seen[m.UserID] = true
		if cur != nil && !m.valid() {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
			return
		}
		if cur == nil {
			_, err = tx.ExecContext(r.Context(),
				`INSERT INTO chat_epoch_members (conversation_id, epoch, user_id) VALUES (?, ?, ?)`,
				convID, body.Epoch, m.UserID)
		} else {
			_, err = tx.ExecContext(r.Context(),
				`INSERT INTO chat_epoch_members (conversation_id, epoch, user_id, key_id, wrapped, signer_key_id, sig)
				 VALUES (?, ?, ?, ?, ?, ?, ?)`,
				convID, body.Epoch, m.UserID, cur.ID, m.Wrapped, own.ID, m.Sig)
		}
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	for _, uid := range h.activeMembers(r, convID, 0) {
		h.hub.BroadcastToUser(uid, fmt.Sprintf("chat:epoch:%d", convID))
	}
	w.WriteHeader(http.StatusCreated)
}

// GET /api/chat/e2ee/pending
//
// Umschläge, die der Aufrufer nachreichen kann: die Person war beim Anlegen der
// Generation Mitglied, hatte aber noch keinen Konto-Schlüssel.
func (h *Handler) PendingShares(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT p.conversation_id, p.epoch, k.id, k.user_id, k.kem_pub, k.sign_pub, k.self_sig
		FROM chat_epoch_members me
		JOIN chat_epoch_members p ON p.conversation_id = me.conversation_id AND p.epoch = me.epoch AND p.wrapped IS NULL
		JOIN chat_identity_keys k ON k.user_id = p.user_id AND k.revoked_at IS NULL
		JOIN conversation_members a ON a.conversation_id = p.conversation_id AND a.user_id = me.user_id AND a.left_at IS NULL
		JOIN conversation_members b ON b.conversation_id = p.conversation_id AND b.user_id = p.user_id AND b.left_at IS NULL
		WHERE me.user_id = ? AND me.wrapped IS NOT NULL
		ORDER BY p.conversation_id, p.epoch LIMIT 200`, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer rows.Close()
	type pending struct {
		ConversationID int         `json:"conversationId"`
		Epoch          int         `json:"epoch"`
		Key            identityKey `json:"key"`
	}
	out := []pending{}
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.ConversationID, &p.Epoch, &p.Key.ID, &p.Key.UserID, &p.Key.KemPub, &p.Key.SignPub, &p.Key.SelfSig); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		out = append(out, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// POST /api/chat/conversations/{id}/epochs/{epoch}/shares {userId, keyId, wrapped, sig}
//
// Reicht einem Mitglied, das beim Anlegen noch keinen Schlüssel hatte, den
// Chat-Schlüssel nach. Vorhandene Umschläge werden nie überschrieben.
func (h *Handler) ShareEpoch(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	convID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	epoch, err := strconv.Atoi(chi.URLParam(r, "epoch"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	if !h.isActiveMember(r, convID, claims.UserID) || claims.ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	own, err := ownKeyID(r.Context(), h.db, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	var in wrapInput
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	if !in.valid() {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	res, err := h.db.ExecContext(r.Context(), `
		UPDATE chat_epoch_members SET key_id = ?, wrapped = ?, signer_key_id = ?, sig = ?
		WHERE conversation_id = ? AND epoch = ? AND user_id = ? AND wrapped IS NULL
		  AND EXISTS (SELECT 1 FROM chat_identity_keys k WHERE k.id = ? AND k.user_id = ? AND k.revoked_at IS NULL)
		  AND EXISTS (SELECT 1 FROM conversation_members cm WHERE cm.conversation_id = ? AND cm.user_id = ? AND cm.left_at IS NULL)
		  AND EXISTS (SELECT 1 FROM chat_epoch_members me WHERE me.conversation_id = ? AND me.epoch = ?
		              AND me.user_id = ? AND me.key_id = ?)`,
		*in.KeyID, in.Wrapped, own, in.Sig,
		convID, epoch, in.UserID,
		*in.KeyID, in.UserID,
		convID, in.UserID,
		convID, epoch, claims.UserID, own)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusConflict, httpx.CodeConflict, nil)
		return
	}
	h.hub.BroadcastToUser(in.UserID, fmt.Sprintf("chat:epoch:%d", convID))
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/chat/search/encrypted?before=<id>
//
// Umschläge der eigenen Chats, neueste zuerst: der Server kann sie nicht
// durchsuchen, das übernimmt der Client nach dem Entschlüsseln.
func (h *Handler) SearchEncrypted(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	before := int64(1) << 62
	if v := r.URL.Query().Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
			return
		}
		before = n
	}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT m.id, m.conversation_id, m.sender_id, u.first_name || ' ' || u.last_name, m.enc_body, m.sent_at
		FROM messages m
		JOIN conversation_members cm ON cm.conversation_id = m.conversation_id AND cm.user_id = ? AND cm.left_at IS NULL
		JOIN users u ON u.id = m.sender_id
		WHERE m.enc_body IS NOT NULL AND m.deleted_at IS NULL AND m.id > cm.history_after_id AND m.id < ?
		ORDER BY m.id DESC LIMIT 200`, claims.UserID, before)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer rows.Close()
	type item struct {
		ID             int    `json:"id"`
		ConversationID int    `json:"conversationId"`
		SenderID       int    `json:"senderId"`
		SenderName     string `json:"senderName"`
		Enc            string `json:"enc"`
		SentAt         string `json:"sentAt"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.ConversationID, &it.SenderID, &it.SenderName, &it.Enc, &it.SentAt); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		out = append(out, it)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// limitHistory begrenzt den Verlauf eines neu aufgenommenen Mitglieds auf
// Nachrichten ab jetzt (nur mit eingeschalteter Verschlüsselung).
func limitHistory(ctx context.Context, tx execer, convID, userID int) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE conversation_members SET
		  history_after_id = (SELECT COALESCE(MAX(id), 0) FROM messages WHERE conversation_id = ?1),
		  last_read_message_id = (SELECT COALESCE(MAX(id), 0) FROM messages WHERE conversation_id = ?1)
		WHERE conversation_id = ?1 AND user_id = ?2`, convID, userID)
	return err
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}
