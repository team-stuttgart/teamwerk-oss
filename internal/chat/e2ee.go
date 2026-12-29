package chat

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Ende-zu-Ende-Verschlüsselung mit dem Signal-Protokoll (Change
// chat-signal-protokoll). Verschlüsselt wird je Gerät; der Server stellt nur zu
// (devices.go, queue.go). Er prüft Form, Zugehörigkeit und Vollständigkeit der
// Empfänger-Geräte, den Rest prüfen die Clients.

// encPlaceholder steht in messages.body verschlüsselter Nachrichten und ist
// zugleich Push-Text.
const encPlaceholder = "Verschlüsselte Nachricht"

const (
	maxSendBody   = 8 << 20   // Gruppenschlüssel für ~1000 Geräte
	maxCipherLen  = 48 * 1024 // eine Nachricht für ein Gerät oder eine Gruppe
	kindGroup     = 7
	kindGone      = 0
	frankLen      = 32
	maxCidLen     = 64
	keyCurveLen   = 33   // Typ-Byte + Curve25519
	keyKyberLen   = 1569 // Typ-Byte + Kyber1024
	signatureLen  = 64
	maxOwnDevices = 10
)

const (
	codeDevicesStale       = "devices_stale"
	codeEncryptionRequired = "encryption_required"
	codeEncryptionOff      = "encryption_off"
	codeImpersonated       = "impersonated"
)

var errDevicesStale = errors.New("recipient devices changed")

func (h *Handler) e2eeMode() string {
	if h.cfg == nil {
		return ""
	}
	return h.cfg.ChatE2EE
}

func (h *Handler) e2eeOn() bool { return h.e2eeMode() == "on" }

// cipher ist ein Umschlag für genau ein Gerät.
type cipher struct {
	Device int    `json:"d"`
	Kind   int    `json:"k"`
	Body   string `json:"b"`
}

// outgoing ist, was der Client im Feld `enc` schickt.
type outgoing struct {
	V       int      `json:"v"`
	Cid     string   `json:"c"`
	Device  int      `json:"d"`
	Frank   string   `json:"f"`
	Group   string   `json:"g,omitempty"`
	Devices []int    `json:"devices"`
	Missing []int    `json:"missing"`
	Env     []cipher `json:"env"`
}

// marker bleibt in messages.enc_body: Kennung, Absender-Gerät, Prüfwert und bei
// Gruppen der Inhalt.
type marker struct {
	V      int    `json:"v"`
	Cid    string `json:"c"`
	Device int    `json:"d"`
	Frank  string `json:"f"`
	Group  string `json:"g,omitempty"`
}

func (o *outgoing) marker() string {
	b, _ := json.Marshal(marker{o.V, o.Cid, o.Device, o.Frank, o.Group})
	return string(b)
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

func validCiphers(env []cipher) bool {
	for _, c := range env {
		if (c.Kind != 2 && c.Kind != 3) || !validB64(c.Body, maxCipherLen) {
			return false
		}
	}
	return true
}

// chatDevices liefert für alle, die eine Nachricht bekommen müssen, die aktiven
// Geräte. Im Direktchat zählt auch, wer ihn ausgeblendet hat: die nächste
// Nachricht holt die Person zurück.
func chatDevices(ctx context.Context, q queryer, convID int) (map[int][]int, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT cm.user_id, d.id
		FROM conversation_members cm
		JOIN conversations c ON c.id = cm.conversation_id
		JOIN users u ON u.id = cm.user_id
		LEFT JOIN chat_devices d ON d.user_id = cm.user_id AND d.removed_at IS NULL
		WHERE cm.conversation_id = ? AND u.closed_at IS NULL
		  AND (cm.left_at IS NULL OR c.type = 'direct')`, convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]int{}
	for rows.Next() {
		var uid int
		var dev sql.NullInt64
		if err := rows.Scan(&uid, &dev); err != nil {
			return nil, err
		}
		if dev.Valid {
			out[uid] = append(out[uid], int(dev.Int64))
		} else if out[uid] == nil {
			out[uid] = nil
		}
	}
	return out, rows.Err()
}

func sameSet(got []int, want map[int]bool) bool {
	if len(got) != len(want) {
		return false
	}
	seen := map[int]bool{}
	for _, id := range got {
		if !want[id] || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func ownsDevice(ctx context.Context, q queryer, userID, deviceID int) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM chat_devices WHERE id = ? AND user_id = ? AND removed_at IS NULL`, deviceID, userID).Scan(&n)
	return n > 0, err
}

// parseOutgoing prüft eine zu sendende Nachricht. errDevicesStale heißt: Die
// Geräteliste des Clients ist veraltet; er holt sie neu und verschlüsselt noch
// einmal. So wird kein Gerät vergessen und kein abgemeldetes weiter beliefert.
func parseOutgoing(ctx context.Context, q queryer, convID, userID int, raw string) (*outgoing, error) {
	var o outgoing
	if err := json.Unmarshal([]byte(raw), &o); err != nil {
		return nil, err
	}
	if o.V != 2 || o.Cid == "" || len(o.Cid) > maxCidLen || !validB64Bytes(o.Frank, frankLen) || !validCiphers(o.Env) ||
		(o.Group != "" && !validB64(o.Group, maxCipherLen)) {
		return nil, errors.New("malformed message")
	}
	own, err := ownsDevice(ctx, q, userID, o.Device)
	if err != nil {
		return nil, err
	}
	byUser, err := chatDevices(ctx, q, convID)
	if err != nil {
		return nil, err
	}
	want, missing := map[int]bool{}, map[int]bool{}
	for uid, devs := range byUser {
		if len(devs) == 0 {
			missing[uid] = true
		}
		for _, d := range devs {
			if d != o.Device {
				want[d] = true
			}
		}
	}
	if !own || !sameSet(o.Devices, want) || !sameSet(o.Missing, missing) {
		return nil, errDevicesStale
	}
	// Ohne Gruppeninhalt braucht jedes Gerät seinen eigenen Umschlag.
	covered := map[int]bool{}
	for _, c := range o.Env {
		if !want[c.Device] || covered[c.Device] {
			return nil, errors.New("unexpected device")
		}
		covered[c.Device] = true
	}
	if o.Group == "" && len(covered) != len(want) {
		return nil, errors.New("missing envelope")
	}
	return &o, nil
}

// enqueue stellt eine gespeicherte Nachricht allen Empfänger-Geräten zu.
func enqueue(ctx context.Context, tx *sql.Tx, msgID int64, userID int, o *outgoing) error {
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO chat_franks (message_id, frank) VALUES (?, ?)`, msgID, o.Frank); err != nil {
		return err
	}
	ins, err := tx.PrepareContext(ctx, `
		INSERT INTO chat_queue (device_id, message_id, sender_user_id, sender_device_id, kind, body) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer ins.Close()
	// Erst die Umschläge (in Gruppen: der Schlüssel), dann der Gruppeninhalt.
	for _, c := range o.Env {
		if _, err := ins.ExecContext(ctx, c.Device, msgID, userID, o.Device, c.Kind, c.Body); err != nil {
			return err
		}
	}
	if o.Group != "" {
		for _, d := range o.Devices {
			if _, err := ins.ExecContext(ctx, d, msgID, userID, o.Device, kindGroup, ""); err != nil {
				return err
			}
		}
	}
	for _, uid := range o.Missing {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO chat_resends (message_id, user_id) VALUES (?, ?)`, msgID, uid); err != nil {
			return err
		}
	}
	return nil
}

// enqueueGone sagt allen Geräten der Mitglieder, dass eine Nachricht gelöscht ist:
// Ihr Inhalt liegt nur noch dort.
func enqueueGone(ctx context.Context, q execer, convID, msgID, userID int) error {
	_, err := q.ExecContext(ctx, `
		INSERT INTO chat_queue (device_id, message_id, sender_user_id, sender_device_id, kind, body)
		SELECT d.id, ?, ?, 0, ?, '' FROM chat_devices d
		JOIN conversation_members cm ON cm.user_id = d.user_id AND cm.conversation_id = ?
		WHERE d.removed_at IS NULL`, msgID, userID, kindGone, convID)
	return err
}

func writeOutgoingError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errDevicesStale) {
		httpx.WriteError(w, r, http.StatusConflict, codeDevicesStale, err)
		return
	}
	httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, err)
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
