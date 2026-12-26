package web

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
)

type sendRequest struct {
	To   string `json:"to"`
	Text string `json:"text"`

	// Hemliga radion: Text är klartexten och servern kodar den själv, så att
	// ordfiltret och de vuxna alltid ser vad som egentligen står.
	Cipher string `json:"cipher"`
	Key    string `json:"key"`
	Check  bool   `json:"check"` // kontrollera och koda, men sänd inte
}

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request, session *sess) {
	var req sendRequest
	if err := readJSON(w, r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	text := morse.NormalizeText(req.Text)
	if text == "" {
		s.writeJSONError(w, http.StatusBadRequest, "Telegrammet är tomt – knappa in något först!")
		return
	}
	key := morse.NormalizeText(req.Key)
	limit := s.morse.Limits.MaxMessageLength
	if req.Cipher != "" {
		limit = s.morse.Limits.MaxSecretLength
	}
	if len([]rune(text)) > limit {
		s.writeJSONError(w, http.StatusBadRequest, "Telegrammet är för långt.")
		return
	}
	rec := trimName(req.To)
	if rec == strings.ToLower(session.Username) {
		s.writeJSONError(w, http.StatusBadRequest, "Du kan inte sända ett telegram till dig själv.")
		return
	}
	// Barnskydd 1: en tystad agent får inte sända (sätts av vuxna i /mod).
	if muted, err := db.MutedUntilByID(s.db, session.UserID); err == nil && muted != "" {
		s.writeJSONError(w, http.StatusForbidden, "Din sändare är pausad av radiooperatören – försök igen lite senare.")
		return
	}
	// Barnskydd 2: ordfiltret stoppar elaka telegram innan de sparas.
	// Försöket loggas för vuxna (/mod); barnet får bara en vänlig uppmaning.
	words, err := db.FilterWords(s.db)
	if err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	hit := filterHit(text, words)
	if hit == "" && key != "" {
		if hit = filterHit(key, words); hit != "" {
			text += s.t(" (kodord: {0})", key)
		}
	}
	if hit != "" {
		if err := db.InsertModerationEvent(s.db,
			sql.NullInt64{Int64: session.UserID, Valid: true},
			session.Username, text, hit); err != nil {
			s.logger.Printf("moderation_event: %v", err)
		}
		s.writeJSONError(w, http.StatusBadRequest, "Det där lät inte så snällt – försök skriva om ditt meddelande!")
		return
	}
	recipient, _, err := db.GetUserByUsername(s.db, rec)
	if err != nil {
		s.writeJSONError(w, http.StatusBadRequest, "Agenten finns inte i radiorummet.")
		return
	}
	sent := text
	if req.Cipher != "" {
		if sent, err = s.morse.Encipher(req.Cipher, key, text); err != nil {
			s.writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	morseText, err := morse.EncodeText(sent, morse.CharMap(s.morse.Radio.Full.Alphabet.Letters))
	if err != nil {
		s.writeJSONError(w, http.StatusBadRequest, "Telegrafen kan bara sända tecknen i kodboken.")
		return
	}
	if req.Check {
		writeJSON(w, http.StatusOK, map[string]any{"coded": sent, "morse": morseText})
		return
	}
	var id int64
	if req.Cipher != "" {
		id, err = db.InsertSecretMessage(s.db, session.UserID, recipient.ID, sent, morseText, req.Cipher, key, text)
	} else {
		id, err = db.InsertMessage(s.db, session.UserID, recipient.ID, text, morseText)
	}
	if err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	if _, err := db.GrantBadge(s.db, session.UserID, "first_contact"); err != nil {
		s.logger.Printf("märke: %v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": id, "to": recipient.DisplayName, "text": text, "morse": morseText,
	})
}

func (s *Server) handleUnread(w http.ResponseWriter, r *http.Request, session *sess) {
	n, err := db.UnreadCount(s.db, session.UserID)
	if err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": n})
}

type guessRequest struct {
	Text string `json:"text"`
}

func (s *Server) telegramFor(w http.ResponseWriter, r *http.Request, session *sess) (int64, *db.Message, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.writeJSONError(w, http.StatusNotFound, "Telegrammet finns inte.")
		return 0, nil, false
	}
	msg, err := db.GetMessageForRecipient(s.db, id, session.UserID)
	if err != nil {
		s.writeJSONError(w, http.StatusNotFound, "Telegrammet finns inte.")
		return 0, nil, false
	}
	return id, msg, true
}

func (s *Server) handleGuess(w http.ResponseWriter, r *http.Request, session *sess) {
	id, msg, ok := s.telegramFor(w, r, session)
	if !ok {
		return
	}
	var req guessRequest
	if err := readJSON(w, r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	correct := morse.NormalizeText(req.Text) == morse.NormalizeText(msg.BodyText)
	if correct {
		if err := db.MarkDecoded(s.db, id, session.UserID); err != nil {
			s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
			return
		}
		// Facit lämnas först vid rätt gissning (ingen ledtråd på fel svar).
		writeJSON(w, http.StatusOK, map[string]any{"correct": true, "text": msg.BodyText, "morse": msg.Morse, "secret": msg.Cipher != ""})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"correct": false})
}

func (s *Server) handleDecode(w http.ResponseWriter, r *http.Request, session *sess) {
	id, msg, ok := s.telegramFor(w, r, session)
	if !ok {
		return
	}
	if err := db.MarkDecoded(s.db, id, session.UserID); err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": msg.BodyText, "morse": msg.Morse, "secret": msg.Cipher != ""})
}

// secretFor hämtar ett hemligt telegram vars morse redan är avkodad.
func (s *Server) secretFor(w http.ResponseWriter, r *http.Request, session *sess) (int64, *db.Message, bool) {
	id, msg, ok := s.telegramFor(w, r, session)
	if !ok {
		return 0, nil, false
	}
	if msg.Cipher == "" || !msg.Decoded {
		s.writeJSONError(w, http.StatusBadRequest, "Avkoda morsen först.")
		return 0, nil, false
	}
	return id, msg, true
}

// handleSolve provar om kodknäckaren har fått fram rätt text. Med giveUp
// lämnas facit ut ändå.
func (s *Server) handleSolve(w http.ResponseWriter, r *http.Request, session *sess) {
	id, msg, ok := s.secretFor(w, r, session)
	if !ok {
		return
	}
	var req struct {
		Text   string `json:"text"`
		GiveUp bool   `json:"giveUp"`
	}
	if err := readJSON(w, r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !req.GiveUp && !morse.SameLetters(req.Text, msg.PlainText) {
		writeJSON(w, http.StatusOK, map[string]any{"correct": false})
		return
	}
	if err := db.MarkSolved(s.db, id, session.UserID); err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"correct": true, "text": msg.PlainText, "cipher": msg.Cipher, "key": msg.CipherKey})
}

// handleHint ger en ledtråd: steg 1 är chiffret, steg 2 även nyckeln.
func (s *Server) handleHint(w http.ResponseWriter, r *http.Request, session *sess) {
	_, msg, ok := s.secretFor(w, r, session)
	if !ok {
		return
	}
	var req struct {
		Step int `json:"step"`
	}
	if err := readJSON(w, r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	hint := map[string]any{"cipher": msg.Cipher}
	if req.Step >= 2 {
		hint["key"] = msg.CipherKey
	}
	writeJSON(w, http.StatusOK, hint)
}
