package web

// moderation.go – barnskyddet: ordfilter, telegraf-tillsyn (/mod) och
// tystning. Endast admin (HT_ADMIN_PASSWORD) eller utsedda moderatorer
// (is_moderator i databasen) kommer in på /mod; alla andra får 404,
// precis som för /admin – en obehörig ska inte ens veta att sidan finns.

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"hemligatelegrafen/internal/db"
)

// plainLetters gör bokstäver med prickar och accenter till vanliga.
var plainLetters = strings.NewReplacer(
	"À", "A", "Á", "A", "Â", "A", "Ã", "A", "Ä", "A", "Å", "A", "Ą", "A", "Æ", "AE",
	"Ç", "C", "Ć", "C", "Č", "C", "Ď", "D", "È", "E", "É", "E", "Ê", "E", "Ë", "E", "Ę", "E", "Ě", "E",
	"Ì", "I", "Í", "I", "Î", "I", "Ï", "I", "Ł", "L", "Ñ", "N", "Ń", "N", "Ň", "N",
	"Ò", "O", "Ó", "O", "Ô", "O", "Õ", "O", "Ö", "O", "Ø", "O", "Œ", "OE", "Ř", "R",
	"Ś", "S", "Š", "S", "ß", "SS", "ẞ", "SS", "Ť", "T", "Ù", "U", "Ú", "U", "Û", "U", "Ü", "U", "Ů", "U",
	"Ý", "Y", "Ÿ", "Y", "Ź", "Z", "Ż", "Z", "Ž", "Z")

// normalizeForFilter gör text jämförbar: versaler, å/ä -> A, ö -> O och
// allt annat (skiljetecken, siffror) blir mellanslag. Ordlistan lagras utan
// å/ä/ö, medan både telegram och föräldrars filterord kan innehålla dem.
func normalizeForFilter(s string) string {
	var b strings.Builder
	for _, r := range plainLetters.Replace(strings.ToUpper(s)) {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Siffror som liknar bokstäver ("1D1OT"). Ettan kan vara både I och L, så
// båda läsningarna prövas.
var (
	digitsOneAsI = strings.NewReplacer("0", "O", "1", "I", "3", "E", "4", "A", "5", "S", "6", "G", "7", "T", "8", "B", "9", "G")
	digitsOneAsL = strings.NewReplacer("0", "O", "1", "L", "3", "E", "4", "A", "5", "S", "6", "G", "7", "T", "8", "B", "9", "G")
)

// digitsAsLetters byter siffror mot bokstäver i ord som blandar båda. Rena
// tal lämnas i fred, så att till exempel 455 aldrig läses som ett ord.
func digitsAsLetters(s string, digits *strings.Replacer) string {
	fields := strings.Fields(s)
	for i, f := range fields {
		if strings.IndexFunc(f, unicode.IsLetter) >= 0 {
			fields[i] = digits.Replace(f)
		}
	}
	return strings.Join(fields, " ")
}

// filterHit returnerar det första filterord som förekommer som helt ord
// (eller hel fras) i texten, eller "" när texten är ren. Båda sidor
// normaliseras, så "Åsna" i listan fångar "ASNA" i telegrammet. Siffror
// prövas både som mellanrum ("DUM5") och som bokstäver ("1D1OT").
func filterHit(text string, words []string) string {
	readings := []string{
		" " + normalizeForFilter(text) + " ",
		" " + normalizeForFilter(digitsAsLetters(text, digitsOneAsI)) + " ",
		" " + normalizeForFilter(digitsAsLetters(text, digitsOneAsL)) + " ",
	}
	for _, w := range words {
		nw := normalizeForFilter(w)
		if nw == "" {
			continue
		}
		for _, norm := range readings {
			if strings.Contains(norm, " "+nw+" ") {
				return w
			}
		}
	}
	return ""
}

// canModerate: antingen en öppnad vuxen-central (admin-cookie) eller en
// inloggad agent som är utsedd moderator i databasen.
func (s *Server) canModerate(r *http.Request, session *sess) bool {
	if admin.valid(r) {
		return true
	}
	if session == nil {
		return false
	}
	isMod, err := db.IsModeratorByID(s.db, session.UserID)
	return err == nil && isMod
}

// modGuard skyddar /mod och dess formulär. Obehöriga får 404.
func (s *Server) modGuard(next func(http.ResponseWriter, *http.Request, *sess)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := s.sessionFromRequest(r)
		if !s.canModerate(r, session) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r, session)
	}
}

// modRedirectFlash lagrar ett engångsmeddelande och skickar till /mod.
func (s *Server) modRedirectFlash(w http.ResponseWriter, r *http.Request, msg adminFlashMsg) {
	http.Redirect(w, r, "/mod?msg="+admin.putFlash(msg), http.StatusSeeOther)
}

// modFormCheck läser formuläret och kräver dubbel-submit-CSRF (samma
// mekanism som /admin – fungerar för både admin-cookie och moderator).
func (s *Server) modFormCheck(w http.ResponseWriter, r *http.Request) bool {
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return false
	}
	return true
}

// handleMod visar tillsynen: senaste telegrammen (med text och morse),
// stoppade försök från ordfiltret och möjlighet att ta bort, byta mottagare och tysta.
func (s *Server) handleMod(w http.ResponseWriter, r *http.Request, _ *sess) {
	messages, err := db.ListRecentMessages(s.db, 100)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	events, err := db.ListModerationEvents(s.db, 50)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	words, err := db.FilterWords(s.db)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	agents, err := db.ListAgents(s.db, 0)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	data := map[string]any{
		"Page":         "mod",
		"Agents":       agents,
		"Messages":     messages,
		"Events":       events,
		"IsAdmin":      admin.valid(r),
		"FilterWords":  words,
		"FilterAction": "/mod/filter",
	}
	if msg, ok := admin.takeFlash(r.URL.Query().Get("msg")); ok {
		data["Flash"] = msg
	}
	s.render(w, http.StatusOK, "mod", Page{
		Title: "Telegraf-tillsyn",
		CSRF:  s.ensureCSRFCookie(w, r),
		Data:  data,
	})
}

// handleModRemove tar bort ett telegram helt, även hos mottagaren.
func (s *Server) handleModRemove(w http.ResponseWriter, r *http.Request, _ *sess) {
	if !s.modFormCheck(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	if err != nil {
		s.modRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t("Telegrammet hittades inte.")})
		return
	}
	if err := db.DeleteMessage(s.db, id); err != nil {
		msg := s.t("Kunde inte ta bort telegrammet: {0}", s.t(err.Error()))
		if err == db.ErrNotFound {
			msg = s.t("Telegrammet finns inte (kanske redan borttaget).")
		}
		s.modRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg})
		return
	}
	s.modRedirectFlash(w, r, adminFlashMsg{Kind: "ok", Text: s.t("Telegrammet är borttaget och syns inte längre hos mottagaren.")})
}

// handleModReassign flyttar ett telegram som sänts till fel agent.
func (s *Server) handleModReassign(w http.ResponseWriter, r *http.Request, _ *sess) {
	if !s.modFormCheck(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	if err != nil {
		s.modRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t("Telegrammet hittades inte.")})
		return
	}
	recipient, _, err := db.GetUserByUsername(s.db, trimName(r.PostFormValue("to")))
	if err != nil {
		s.modRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t("Välj en agent som finns i radiorummet.")})
		return
	}
	if err := db.ReassignMessage(s.db, id, recipient.ID); err != nil {
		msg := s.t("Kunde inte byta mottagare: {0}", s.t(err.Error()))
		if err == db.ErrNotFound {
			msg = s.t("Telegrammet kunde inte flyttas: det är borttaget, ligger redan hos {0} eller är sänt av samma agent.", recipient.DisplayName)
		}
		s.modRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg})
		return
	}
	s.modRedirectFlash(w, r, adminFlashMsg{Kind: "ok", Text: s.t("Telegrammet ligger nu som nytt i inkorgen hos {0}.", recipient.DisplayName)})
}

// handleModMute tystar (eller släpper fram) en agent i 24 timmar.
func (s *Server) handleModMute(w http.ResponseWriter, r *http.Request, _ *sess) {
	if !s.modFormCheck(w, r) {
		return
	}
	name := trimName(r.PostFormValue("username"))
	switch r.PostFormValue("action") {
	case "unmute":
		if err := db.SetMuted(s.db, name, nil); err != nil {
			msg := s.t("Kunde inte släppa fram agenten: {0}", s.t(err.Error()))
			if err == db.ErrNotFound {
				msg = s.t("Det finns ingen agent med det namnet.")
			}
			s.modRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
			return
		}
		s.modRedirectFlash(w, r, adminFlashMsg{Kind: "ok", Agent: name, Text: s.t("{0} får sända igen.", name)})
	default: // "mute"
		until := db.MuteUntilFormat(time.Now().Add(24 * time.Hour))
		if err := db.SetMuted(s.db, name, &until); err != nil {
			msg := s.t("Kunde inte tysta agenten: {0}", s.t(err.Error()))
			if err == db.ErrNotFound {
				msg = s.t("Det finns ingen agent med det namnet.")
			}
			s.modRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
			return
		}
		s.modRedirectFlash(w, r, adminFlashMsg{
			Kind: "ok", Agent: name,
			Text: s.t("{0} får inte sända i 24 timmar (kan släppas fram tidigare här).", name),
		})
	}
}

// handleAdminModerator gör en agent till moderator (eller tvärtom).
// Endast admin når hit via adminGuard.
func (s *Server) handleAdminModerator(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return
	}
	name := trimName(r.PostFormValue("username"))
	on := r.PostFormValue("on") == "1"
	if err := db.SetModerator(s.db, name, on); err != nil {
		msg := s.t("Kunde inte uppdatera moderatorrollen: {0}", s.t(err.Error()))
		if err == db.ErrNotFound {
			msg = s.t("Det finns ingen agent med det namnet.")
		}
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
		return
	}
	text := s.t("{0} är inte längre moderator.", name)
	if on {
		text = s.t("{0} är nu moderator och har fått knappen Moderator på startsidan.", name)
	}
	s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "ok", Agent: name, Text: text})
}

// Ordfiltret redigeras av admin på /admin och av moderatorer på /mod. Samma
// logik, men svaret går tillbaka till sidan man kom från.
func (s *Server) handleAdminFilterAdd(w http.ResponseWriter, r *http.Request) {
	if s.modFormCheck(w, r) {
		s.adminRedirectFlash(w, r, s.addFilterWord(r.PostFormValue("word")))
	}
}

func (s *Server) handleAdminFilterRemove(w http.ResponseWriter, r *http.Request) {
	if s.modFormCheck(w, r) {
		s.adminRedirectFlash(w, r, s.removeFilterWord(r.PostFormValue("word")))
	}
}

func (s *Server) handleModFilterAdd(w http.ResponseWriter, r *http.Request, _ *sess) {
	if s.modFormCheck(w, r) {
		s.modRedirectFlash(w, r, s.addFilterWord(r.PostFormValue("word")))
	}
}

func (s *Server) handleModFilterRemove(w http.ResponseWriter, r *http.Request, _ *sess) {
	if s.modFormCheck(w, r) {
		s.modRedirectFlash(w, r, s.removeFilterWord(r.PostFormValue("word")))
	}
}

// addFilterWord lägger till ett ord och ger meddelandet som ska visas.
func (s *Server) addFilterWord(word string) adminFlashMsg {
	word = strings.ToLower(strings.TrimSpace(word))
	if word == "" {
		return adminFlashMsg{Kind: "error", Text: s.t("Skriv ett ord att filtrera.")}
	}
	if len([]rune(word)) > 40 {
		return adminFlashMsg{Kind: "error", Text: s.t("Ordet är för långt (högst 40 tecken).")}
	}
	added, err := db.AddFilterWord(s.db, word)
	if err != nil {
		return adminFlashMsg{Kind: "error", Text: s.t("Kunde inte spara ordet: {0}", s.t(err.Error()))}
	}
	if !added {
		return adminFlashMsg{Kind: "ok", Text: s.t("Ordet finns redan i filtret.")}
	}
	return adminFlashMsg{Kind: "ok", Text: s.t("Ordet \"{0}\" stoppas nu från att skickas.", word)}
}

// removeFilterWord tar bort ett ord och ger meddelandet som ska visas.
func (s *Server) removeFilterWord(word string) adminFlashMsg {
	word = strings.ToLower(strings.TrimSpace(word))
	if err := db.DeleteFilterWord(s.db, word); err != nil {
		if err == db.ErrNotFound {
			return adminFlashMsg{Kind: "error", Text: s.t("Ordet finns inte i filtret.")}
		}
		return adminFlashMsg{Kind: "error", Text: s.t("Kunde inte ta bort ordet: {0}", s.t(err.Error()))}
	}
	return adminFlashMsg{Kind: "ok", Text: s.t("Ordet \"{0}\" är borttaget ur filtret.", word)}
}
