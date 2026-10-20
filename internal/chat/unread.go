package chat

import (
	"database/sql"
	"strings"
)

// ComputeUnreadForUser liefert die Summe aller ungelesenen 1:1-/Gruppen-Nachrichten
// plus die Anzahl ungelesener Broadcasts (nicht selbst gesendet) für den User.
//
// Semantik bewusst identisch zu:
//   - GET /api/chat/conversations (Feld unreadCount, handler.go Z. 157)
//   - GET /api/chat/broadcasts    (Filter br.read_at IS NULL, b.sender_id != ?, handler.go Z. 783)
func ComputeUnreadForUser(db *sql.DB, userID int) (int, error) {
	counts, err := ComputeUnreadForUsers(db, []int{userID})
	if err != nil {
		return 0, err
	}
	return counts[userID], nil
}

// ComputeUnreadForUsers rechnet ComputeUnreadForUser für viele Nutzer in einem
// Statement. Der Chat-Push braucht den Badge je Empfänger; einzeln waren das bei
// einer vereinsweiten Mitteilung Hunderte Queries. Nutzer ohne Ungelesenes
// fehlen in der Map (Wert 0).
func ComputeUnreadForUsers(db *sql.DB, userIDs []int) (map[int]int, error) {
	counts := make(map[int]int, len(userIDs))
	if len(userIDs) == 0 {
		return counts, nil
	}
	in := "?" + strings.Repeat(",?", len(userIDs)-1)
	args := make([]any, 0, 2*len(userIDs))
	for range 2 {
		for _, id := range userIDs {
			args = append(args, id)
		}
	}
	rows, err := db.Query(`
		SELECT cm.user_id, COUNT(*) FROM messages m
		JOIN conversation_members cm ON cm.conversation_id = m.conversation_id
		WHERE cm.user_id IN (`+in+`) AND cm.left_at IS NULL
		  AND m.sender_id != cm.user_id
		  AND NOT EXISTS (
		    SELECT 1 FROM message_reads mr
		    WHERE mr.message_id = m.id AND mr.user_id = cm.user_id
		  )
		GROUP BY cm.user_id
		UNION ALL
		SELECT br.user_id, COUNT(*) FROM broadcast_reads br
		JOIN broadcasts b ON b.id = br.broadcast_id
		WHERE br.user_id IN (`+in+`)
		  AND br.read_at IS NULL
		  AND br.hidden_at IS NULL
		  AND b.sender_id != br.user_id
		GROUP BY br.user_id`,
		args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var uid, n int
		if err := rows.Scan(&uid, &n); err != nil {
			return nil, err
		}
		counts[uid] += n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}
