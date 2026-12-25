package db

import "database/sql"

type Message struct {
	ID            int64
	Sender        string // visningsnamn, liksom Recipient
	SenderAvatar  string
	Recipient     string
	BodyText      string
	Morse         string
	CreatedAt     string
	Read, Decoded bool

	// Bara i telegram från den hemliga radion: BodyText är då den kodade texten.
	Cipher, CipherKey, PlainText string
	Solved                       bool
}

// InsertSecretMessage sparar ett telegram som är kodat med ett chiffer.
func InsertSecretMessage(database *sql.DB, senderID, recipientID int64, coded, morse, cipher, key, plain string) (int64, error) {
	res, err := database.Exec(`INSERT INTO messages (sender_id, recipient_id, body_text, morse, cipher, cipher_key, plain_text) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		senderID, recipientID, coded, morse, cipher, key, plain)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// MarkSolved noterar att mottagaren har knäckt chiffret.
func MarkSolved(database *sql.DB, id, recipientID int64) error {
	_, err := database.Exec(`UPDATE messages SET solved_at = COALESCE(solved_at, datetime('now')) WHERE id = ? AND recipient_id = ?`, id, recipientID)
	return err
}

func InsertMessage(database *sql.DB, senderID, recipientID int64, text, morse string) (int64, error) {
	res, err := database.Exec(`INSERT INTO messages (sender_id, recipient_id, body_text, morse) VALUES (?, ?, ?, ?)`,
		senderID, recipientID, text, morse)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func UnreadCount(database *sql.DB, userID int64) (int, error) {
	var n int
	err := database.QueryRow(`SELECT COUNT(*) FROM messages WHERE recipient_id = ? AND read_at IS NULL`, userID).Scan(&n)
	return n, err
}

const messageCols = `m.id, COALESCE(NULLIF(su.display_name, ''), su.username), su.avatar, COALESCE(NULLIF(ru.display_name, ''), ru.username), m.body_text, m.morse, m.created_at, m.read_at, m.decoded_at, m.cipher, m.cipher_key, m.plain_text, (m.solved_at IS NOT NULL)`

func scanMessage(scan func(dest ...any) error) (*Message, error) {
	var m Message
	var readAt, decodedAt sql.NullString
	if err := scan(&m.ID, &m.Sender, &m.SenderAvatar, &m.Recipient, &m.BodyText, &m.Morse, &m.CreatedAt, &readAt, &decodedAt, &m.Cipher, &m.CipherKey, &m.PlainText, &m.Solved); err != nil {
		return nil, err
	}
	m.Read = readAt.Valid
	m.Decoded = decodedAt.Valid
	return &m, nil
}

func ListInbox(database *sql.DB, userID int64) ([]Message, error) {
	rows, err := database.Query(`
		SELECT `+messageCols+`
		FROM messages m
		JOIN users su ON su.id = m.sender_id
		JOIN users ru ON ru.id = m.recipient_id
		WHERE m.recipient_id = ?
		ORDER BY m.created_at DESC, m.id DESC LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		m, err := scanMessage(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func ListSent(database *sql.DB, userID int64) ([]Message, error) {
	rows, err := database.Query(`
		SELECT `+messageCols+`
		FROM messages m
		JOIN users su ON su.id = m.sender_id
		JOIN users ru ON ru.id = m.recipient_id
		WHERE m.sender_id = ?
		ORDER BY m.created_at DESC, m.id DESC LIMIT 20`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		m, err := scanMessage(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// GetMessageForRecipient hämtar ett telegram bara om mottagaren äger det.
func GetMessageForRecipient(database *sql.DB, id, recipientID int64) (*Message, error) {
	row := database.QueryRow(`
		SELECT `+messageCols+`
		FROM messages m
		JOIN users su ON su.id = m.sender_id
		JOIN users ru ON ru.id = m.recipient_id
		WHERE m.id = ? AND m.recipient_id = ?`, id, recipientID)
	m, err := scanMessage(row.Scan)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return m, err
}

func MarkRead(database *sql.DB, id, recipientID int64) error {
	_, err := database.Exec(`UPDATE messages SET read_at = COALESCE(read_at, datetime('now')) WHERE id = ? AND recipient_id = ?`, id, recipientID)
	return err
}

func MarkDecoded(database *sql.DB, id, recipientID int64) error {
	_, err := database.Exec(`UPDATE messages SET decoded_at = COALESCE(decoded_at, datetime('now')) WHERE id = ? AND recipient_id = ?`, id, recipientID)
	return err
}
