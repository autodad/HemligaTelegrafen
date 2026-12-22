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
}

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request, session *sess) {
	var req sendRequest
	if err := readJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	text := morse.NormalizeText(req.Text)
	if text == "" {
		writeJSONError(w, http.StatusBadRequest, "Telegrammet är tomt – knappa in något först!")
		return
	}
	if len([]rune(text)) > s.morse.Limits.MaxMessageLength {
		writeJSONError(w, http.StatusBadRequest, "Telegrammet är för långt.")
		return
	}
	rec := trimName(req.To)
	if rec == strings.ToLower(session.Username) {
		writeJSONError(w, http.StatusBadRequest, "Du kan inte sända ett telegram till dig själv.")
		return
	}
	// Barnskydd 1: en tystad agent får inte sända (sätts av vuxna i /mod).
	if muted, err := db.MutedUntilByID(s.db, session.UserID); err == nil && muted != "" {
		writeJSONError(w, http.StatusForbidden, "Din sändare är pausad av radiooperatören – försök igen lite senare.")
		return
	}
	// Barnskydd 2: ordfiltret stoppar elaka telegram innan de sparas.
	// Försöket loggas för vuxna (/mod); barnet får bara en vänlig uppmaning.
	words, err := db.FilterWords(s.db)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	if hit := filterHit(text, words); hit != "" {
		if err := db.InsertModerationEvent(s.db,
			sql.NullInt64{Int64: session.UserID, Valid: true},
			session.Username, text, hit); err != nil {
			s.logger.Printf("moderation_event: %v", err)
		}
		writeJSONError(w, http.StatusBadRequest, "Det där lät inte så snällt – försök skriva om ditt meddelande!")
		return
	}
	recipient, _, err := db.GetUserByUsername(s.db, rec)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Agenten finns inte i radiorummet.")
		return
	}
	morseText, err := morse.EncodeText(text, morse.CharMap(s.morse.Radio.Full.Alphabet.Letters))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Telegrafen kan bara sända tecknen i kodboken.")
		return
	}
	id, err := db.InsertMessage(s.db, session.UserID, recipient.ID, text, morseText)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internt fel")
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
		writeJSONError(w, http.StatusInternalServerError, "internt fel")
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
		writeJSONError(w, http.StatusNotFound, "Telegrammet finns inte.")
		return 0, nil, false
	}
	msg, err := db.GetMessageForRecipient(s.db, id, session.UserID)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "Telegrammet finns inte.")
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
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	correct := morse.NormalizeText(req.Text) == morse.NormalizeText(msg.BodyText)
	if correct {
		if err := db.MarkDecoded(s.db, id, session.UserID); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internt fel")
			return
		}
		// Facit lämnas först vid rätt gissning (ingen ledtråd på fel svar).
		writeJSON(w, http.StatusOK, map[string]any{"correct": true, "text": msg.BodyText, "morse": msg.Morse})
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
		writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"text": msg.BodyText, "morse": msg.Morse})
}
