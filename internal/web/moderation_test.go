package web

// moderation_test.go – barnskyddet: åtkomstkontroll för /mod, ordfiltret,
// tystning och borttagning av telegram, plus moderatorhanteringen i /admin.

import (
	"database/sql"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"hemligatelegrafen/internal/config"
	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
)

// newAdminServer är newServer med HT_ADMIN_PASSWORD satt, så att /admin
// (och admin-delen av /mod) går att testa.
func newAdminServer(t *testing.T) (*Server, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "web.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	s, err := New(database, config.Config{Addr: "test", DBPath: path, AdminPassword: "långt-admin-lösenord-123"}, morse.Public(nil))
	if err != nil {
		t.Fatal(err)
	}
	return s, database
}

func TestModAccessControl(t *testing.T) {
	s, _ := newAdminServer(t)
	seedAgents(t, s.db)
	h := s.Routes()

	// Oinloggad: 404 (inte 303 – sidan ska inte avslöja att den finns).
	anon := newClient(t, h)
	if code, _ := anon.get(t, "/mod"); code != http.StatusNotFound {
		t.Errorf("oinloggad /mod ska ge 404, fick %d", code)
	}

	// Vanlig agent: 404.
	plain := newClient(t, h)
	plain.login(t, "agent1", "losen-agent1")
	if code, _ := plain.get(t, "/mod"); code != http.StatusNotFound {
		t.Errorf("vanlig agent ska inte se /mod (404), fick %d", code)
	}

	// Utsedd moderator: 200.
	if err := db.SetModerator(s.db, "agent1", true); err != nil {
		t.Fatal(err)
	}
	if code, _ := plain.get(t, "/mod"); code != http.StatusOK {
		t.Errorf("moderator ska se /mod (200), fick %d", code)
	}

	// Admin-cookie: 200 även utan agentsession.
	adminc := newClient(t, h)
	if _, res := adminc.adminLogin(t, "långt-admin-lösenord-123"); res.StatusCode != http.StatusSeeOther {
		t.Fatal("admin-inloggning misslyckades")
	}
	if code, _ := adminc.get(t, "/mod"); code != http.StatusOK {
		t.Errorf("admin ska se /mod (200), fick %d", code)
	}

	// Moderators POST utan CSRF-token avvisas.
	code, _ := plain.postForm(t, "/mod/mute", url.Values{"username": {"agent2"}, "action": {"mute"}})
	if code != http.StatusForbidden {
		t.Errorf("POST utan CSRF ska ge 403, fick %d", code)
	}

	// När moderatorrollen tas bort stängs åtkomsten igen.
	if err := db.SetModerator(s.db, "agent1", false); err != nil {
		t.Fatal(err)
	}
	if code, _ := plain.get(t, "/mod"); code != http.StatusNotFound {
		t.Errorf("före detta moderator ska inte längre se /mod (404), fick %d", code)
	}
}

// TestFilterHitDigits: siffror som ersätter bokstäver lurar inte filtret,
// men tal och vanliga ord med siffror släpps igenom.
func TestFilterHitDigits(t *testing.T) {
	words := []string{"idiot", "asna", "javla", "helvete", "skit", "dum", "fan", "hata", "ass"}
	for text, want := range map[string]string{
		"DU ÄR EN 1D1OT": "idiot",
		"1D10T":          "idiot",
		"Å5NA":           "asna",
		"JÄV1A":          "javla",
		"HE1VETE":        "helvete",
		"5K1T":           "skit",
		"DUM5":           "dum",
		"F4N":            "fan",
		"73":             "",
		"455":            "",
		"VI SES KL 18":   "",
		"AGENT 007":      "",
		"RUM 4B":         "",
		"F4NTASTISK":     "",
	} {
		if got := filterHit(text, words); got != want {
			t.Errorf("filterHit(%q) = %q, ska vara %q", text, got, want)
		}
	}
}

func TestProfanityFilterBlocksSending(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	sender := newClient(t, h)
	sender.login(t, "agent1", "losen-agent1")
	csrf := sender.sessionCSRF(t)

	// Rent meddelande går igenom.
	code, resp := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ PA DIG"}, csrf)
	if code != http.StatusOK {
		t.Fatalf("rent meddelande ska gå igenom, fick %d %v", code, resp)
	}

	// Elakt meddelande stoppas med vänligt meddelande.
	code, resp = sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "DU AR EN IDIOT"}, csrf)
	if code != http.StatusBadRequest {
		t.Fatalf("elakt meddelande ska stoppas (400), fick %d %v", code, resp)
	}
	if msg, _ := resp["error"].(string); !strings.Contains(msg, "skriva om") {
		t.Errorf("vänlig feedback ska ges, fick %q", msg)
	}

	// Försöket är loggat för vuxna (med träffat ord, aldrig till barnet).
	events, err := db.ListModerationEvents(database, 10)
	if err != nil || len(events) != 1 {
		t.Fatalf("stoppade försök ska vara loggade: %v %v", err, events)
	}
	if events[0].AgentName != "agent1" || events[0].MatchedWord != "idiot" {
		t.Errorf("loggrad: %+v", events[0])
	}
	if events[0].Text != "DU AR EN IDIOT" {
		t.Errorf("loggrad ska spara texten: %+v", events[0])
	}

	// Det stoppade meddelandet sparades ALDRIG som telegram.
	inbox, _ := db.ListInbox(database, 2)
	if len(inbox) != 1 {
		t.Errorf("bara det rena telegrammet ska finnas, fick %d", len(inbox))
	}

	// Heltordsmatchning: "FAN" inuti "FANTASTISKA" släpper igenom.
	code, _ = sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "VI AR FANTASTISKA"}, csrf)
	if code != http.StatusOK {
		t.Errorf("ord inuti annat ord ska inte stoppas (200), fick %d", code)
	}

	// Vuxen kan lägga till egna ord (även med å/ä/ö – jämförs som a/a/o).
	if _, err := db.AddFilterWord(database, "ÅSNA"); err != nil {
		t.Fatal(err)
	}
	code, _ = sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "DU ASNA"}, csrf)
	if code != http.StatusBadRequest {
		t.Errorf("asna ska matcha över translittereringen (400), fick %d", code)
	}
}

func TestMuteBlocksSending(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	sender := newClient(t, h)
	sender.login(t, "agent1", "losen-agent1")
	csrf := sender.sessionCSRF(t)

	future := db.MuteUntilFormat(time.Now().Add(time.Hour))
	if err := db.SetMuted(database, "agent1", &future); err != nil {
		t.Fatal(err)
	}
	code, _ := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ"}, csrf)
	if code != http.StatusForbidden {
		t.Fatalf("tystad agent ska avvisas (403), fick %d", code)
	}

	// Släppt fram igen: sändning fungerar.
	if err := db.SetMuted(database, "agent1", nil); err != nil {
		t.Fatal(err)
	}
	code, _ = sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ"}, csrf)
	if code != http.StatusOK {
		t.Fatalf("släppt agent ska kunna sända (200), fick %d", code)
	}

	// Gammal tystnad (tiden passerad) blockerar inte.
	past := db.MuteUntilFormat(time.Now().Add(-time.Minute))
	if err := db.SetMuted(database, "agent1", &past); err != nil {
		t.Fatal(err)
	}
	code, _ = sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ DA"}, csrf)
	if code != http.StatusOK {
		t.Fatalf("utgången tystnad ska inte blockera (200), fick %d", code)
	}
}

func TestModRemoveMessage(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	sender := newClient(t, h)
	sender.login(t, "agent1", "losen-agent1")
	csrf := sender.sessionCSRF(t)
	code, resp := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "ELAKT ORD"}, csrf)
	if code != http.StatusOK {
		t.Fatalf("sändning: %d %v", code, resp)
	}
	if err := db.SetModerator(database, "agent2", true); err != nil {
		t.Fatal(err)
	}

	// Moderatorn ser telegrammet med klartext och morse.
	mod := newClient(t, h)
	mod.login(t, "agent2", "losen-agent2")
	_, body := mod.get(t, "/mod")
	if !strings.Contains(body, "ELAKT ORD") {
		t.Error("tillsynen ska visa telegrammen")
	}

	// Ta bort telegrammet via formuläret (CSRF från /mod-sidan).
	_, modPage := mod.get(t, "/mod")
	m := csrfFieldRe.FindSubmatch([]byte(modPage))
	if m == nil {
		t.Fatal("ingen csrf-token på /mod")
	}
	code, _ = mod.postForm(t, "/mod/remove", url.Values{
		"csrf": {string(m[1])}, "id": {"1"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("borttagning ska redirecta (303), fick %d", code)
	}

	// Telegrammet är helt borta hos mottagaren.
	if code, _ := mod.get(t, "/inkorg/1"); code != http.StatusNotFound {
		t.Errorf("borttaget telegram ska ge 404, fick %d", code)
	}
	if _, body := mod.get(t, "/inkorg"); strings.Contains(body, "/inkorg/1") {
		t.Error("borttaget telegram ska inte ligga kvar i inkorgen")
	}

	// Byt mottagare: agent2 blir av med telegrammet och den nya får det.
	if _, err := db.CreateUser(database, "agent9", "hash"); err != nil {
		t.Fatal(err)
	}
	nine, _, err := db.GetUserByUsername(database, "agent9")
	if err != nil {
		t.Fatal(err)
	}
	if code, r := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "FEL AGENT"}, csrf); code != http.StatusOK {
		t.Fatalf("sändning: %d %v", code, r)
	}
	if _, body := mod.get(t, "/mod"); !strings.Contains(body, `<option value="agent9">`) || strings.Contains(body, `<option value="agent1">`) || strings.Contains(body, `<option value="agent2">`) {
		t.Error("listan ska ha andra agenter men inte avsändaren eller nuvarande mottagare")
	}
	if code, _ := mod.postForm(t, "/mod/reassign", url.Values{"id": {"2"}, "to": {"agent9"}}); code != http.StatusForbidden {
		t.Errorf("byte utan csrf ska ge 403, fick %d", code)
	}
	if code, _ := mod.postForm(t, "/mod/reassign", url.Values{"csrf": {string(m[1])}, "id": {"2"}, "to": {"agent9"}}); code != http.StatusSeeOther {
		t.Fatalf("byte ska redirecta (303), fick %d", code)
	}
	if code, _ := mod.get(t, "/inkorg/2"); code != http.StatusNotFound {
		t.Errorf("flyttat telegram ska ge 404 hos den gamla mottagaren, fick %d", code)
	}
	if msg, err := db.GetMessageForRecipient(database, 2, nine.ID); err != nil || msg.BodyText != "FEL AGENT" {
		t.Errorf("den nya mottagaren ska ha telegrammet: %v %+v", err, msg)
	}

	// Tystningsflödet: moderatorn tystar agent1 och agent1 blockeras.
	code, _ = mod.postForm(t, "/mod/mute", url.Values{
		"csrf": {string(m[1])}, "username": {"agent1"}, "action": {"mute"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("tystning ska redirecta (303), fick %d", code)
	}
	sendCode, _ := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ IGEN"}, csrf)
	if sendCode != http.StatusForbidden {
		t.Errorf("tystad agent ska inte kunna sända (403), fick %d", sendCode)
	}
	code, _ = mod.postForm(t, "/mod/mute", url.Values{
		"csrf": {string(m[1])}, "username": {"agent1"}, "action": {"unmute"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("släpp fram ska redirecta (303), fick %d", code)
	}
	sendCode, _ = sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ IGEN"}, csrf)
	if sendCode != http.StatusOK {
		t.Errorf("släppt agent ska kunna sända (200), fick %d", sendCode)
	}
}

func TestAdminModeratorAndFilterManagement(t *testing.T) {
	s, database := newAdminServer(t)
	seedAgents(t, database)
	h := s.Routes()

	adminc := newClient(t, h)
	adminc.adminLogin(t, "långt-admin-lösenord-123")
	csrf := adminc.adminCSRF(t)

	// Gör agent1 till moderator via /admin-formuläret.
	code, _ := adminc.postForm(t, "/admin/agents/moderator", url.Values{
		"csrf": {csrf}, "username": {"agent1"}, "on": {"1"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("moderatorväljaren ska redirecta (303), fick %d", code)
	}
	if ok, _ := db.IsModeratorByID(database, 1); !ok {
		t.Error("agent1 ska vara moderator i databasen")
	}
	_, body := adminc.get(t, "/admin")
	if !strings.Contains(body, "moderator") {
		t.Error("agentlistan ska markera moderatorn")
	}

	// Agent1 kan nu öppna /mod.
	agent := newClient(t, h)
	agent.login(t, "agent1", "losen-agent1")
	if code, _ := agent.get(t, "/mod"); code != http.StatusOK {
		t.Errorf("ny moderator ska se /mod (200), fick %d", code)
	}

	// Ordfilter: lägg till + visas; ta bort + försvinner.
	code, _ = adminc.postForm(t, "/admin/filter/add", url.Values{"csrf": {csrf}, "word": {"TestOrd"}})
	if code != http.StatusSeeOther {
		t.Fatalf("filtertillägg ska redirecta (303), fick %d", code)
	}
	words, _ := db.FilterWords(database)
	found := false
	for _, w := range words {
		if w == "testord" {
			found = true
		}
	}
	if !found {
		t.Errorf("testord ska finnas i filtret: %v", words)
	}
	code, _ = adminc.postForm(t, "/admin/filter/remove", url.Values{"csrf": {csrf}, "word": {"testord"}})
	if code != http.StatusSeeOther {
		t.Fatalf("filterborttag ska redirecta (303), fick %d", code)
	}
	words, _ = db.FilterWords(database)
	for _, w := range words {
		if w == "testord" {
			t.Error("testord ska vara borttaget")
		}
	}
}

// TestModeratorEditsWordFilter: moderatorer redigerar samma ordfilter som
// admin, men bara med rollen och en giltig CSRF-token.
func TestModeratorEditsWordFilter(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	c := newClient(t, s.Routes())
	c.login(t, "agent1", "losen-agent1")
	if code, _ := c.postForm(t, "/mod/filter/add", url.Values{"word": {"tönt"}}); code != http.StatusNotFound {
		t.Errorf("vanlig agent ska få 404, fick %d", code)
	}
	if err := db.SetModerator(database, "agent1", true); err != nil {
		t.Fatal(err)
	}
	if code, _ := c.postForm(t, "/mod/filter/add", url.Values{"word": {"tönt"}}); code != http.StatusForbidden {
		t.Errorf("utan CSRF ska ge 403, fick %d", code)
	}
	_, page := c.get(t, "/mod")
	m := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(page)
	if m == nil || !strings.Contains(page, `action="/mod/filter/add"`) {
		t.Fatal("/mod ska ha ordfiltrets formulär")
	}
	post := func(path, word string) string {
		t.Helper()
		code, res := c.postForm(t, path, url.Values{"csrf": {m[1]}, "word": {word}})
		if code != http.StatusSeeOther || !strings.HasPrefix(res.Header.Get("Location"), "/mod?") {
			t.Fatalf("%s: %d %s", path, code, res.Header.Get("Location"))
		}
		_, body := c.get(t, res.Header.Get("Location"))
		return body
	}
	send := func() int {
		code, _ := c.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "DU TONT"}, c.sessionCSRF(t))
		return code
	}
	if body := post("/mod/filter/add", " Tönt "); !strings.Contains(body, "stoppas nu") || send() != http.StatusBadRequest {
		t.Error("ordet ska stoppas direkt")
	}
	if body := post("/mod/filter/remove", "tönt"); !strings.Contains(body, "borttaget ur filtret") || send() != http.StatusOK {
		t.Error("ordet ska släppas igenom igen")
	}
}

// TestRecipientMustBeChosen: med flera agenter är ingen förvald, så att ett
// telegram inte råkar gå till den första i listan.
func TestRecipientMustBeChosen(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	c := newClient(t, s.Routes())
	c.login(t, "agent1", "losen-agent1")
	const placeholder = `<option value="">Välj agent …</option>`
	check := func(want bool) {
		t.Helper()
		for _, path := range []string{"/radio", "/radio/hemlig"} {
			if _, body := c.get(t, path); strings.Contains(body, placeholder) != want {
				t.Errorf("%s: \"Välj agent …\" ska finnas: %v", path, want)
			}
		}
	}
	check(false) // bara en möjlig mottagare: inget att välja på
	if _, err := db.CreateUser(database, "agent9", "hash"); err != nil {
		t.Fatal(err)
	}
	check(true)
}
