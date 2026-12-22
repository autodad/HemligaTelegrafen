package web

// displayname_test.go – visningsnamn i /admin, skiftlägesokänslig
// inloggning och moderatorknappen på Hem.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"hemligatelegrafen/internal/db"
)

func TestDisplayName(t *testing.T) {
	s, database := newAdminServer(t)
	seedAgents(t, database)
	h := s.Routes()
	adminc := newClient(t, h)
	adminc.adminLogin(t, "långt-admin-lösenord-123")
	csrf := adminc.adminCSRF(t)
	set := func(username, display string) string {
		t.Helper()
		code, res := adminc.postForm(t, "/admin/agents/display", url.Values{
			"csrf": {csrf}, "username": {username}, "display": {display},
		})
		if code != http.StatusSeeOther {
			t.Fatalf("visningsnamn ska ge 303, fick %d", code)
		}
		_, body := adminc.get(t, res.Header.Get("Location"))
		return body
	}
	if body := set("agent1", "  Åsa   B "); !strings.Contains(body, "visas nu som Åsa B") || !strings.Contains(body, "loggar in som agent1") {
		t.Error("admin ska bekräfta och visa både visningsnamn och agentnamn")
	}

	// Inloggningen bryr sig inte om stora och små bokstäver.
	c := newClient(t, h)
	c.login(t, "AGENT1", "losen-agent1")
	_, home := c.get(t, "/hem")
	if !strings.Contains(home, "Åsa B") {
		t.Error("hem ska visa visningsnamnet")
	}
	if strings.Contains(home, `href="/mod"`) {
		t.Error("vanlig agent ska inte se moderatorknappen")
	}

	// Andra ser visningsnamnet, men telegrammet går till agentnamnet.
	other := newClient(t, h)
	other.login(t, "agent2", "losen-agent2")
	if _, radio := other.get(t, "/radio"); !strings.Contains(radio, `<option value="agent1"`) || !strings.Contains(radio, ">Åsa B</option>") {
		t.Error("radion ska visa visningsnamnet med agentnamnet som värde")
	}
	code, resp := other.postJSON(t, "/api/messages", map[string]any{"to": "agent1", "text": "HEJ"}, other.sessionCSRF(t))
	if code != http.StatusOK || resp["to"] != "Åsa B" {
		t.Errorf("sändning: %d %v", code, resp)
	}
	if code, _ := c.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ"}, c.sessionCSRF(t)); code != http.StatusOK {
		t.Fatalf("svar: %d", code)
	}
	if _, inbox := other.get(t, "/inkorg"); !strings.Contains(inbox, "Åsa B") {
		t.Error("inkorgen ska visa avsändarens visningsnamn")
	}

	// Moderatorn får knappen, och tystar rätt agent trots visningsnamnet.
	if err := db.SetModerator(database, "agent2", true); err != nil {
		t.Fatal(err)
	}
	if _, body := other.get(t, "/hem"); !strings.Contains(body, `href="/mod"`) {
		t.Error("moderatorn ska ha en knapp på Hem")
	}
	if _, mod := other.get(t, "/mod"); !strings.Contains(mod, "Åsa B") || !strings.Contains(mod, `name="username" value="agent1"`) {
		t.Error("/mod ska visa visningsnamnet men tysta via agentnamnet")
	}

	// Upptagna namn (även med å/ä/ö i annat skiftläge) och konstiga tecken stoppas.
	if body := set("agent2", "åSA b"); !strings.Contains(body, "används redan") {
		t.Error("någon annans visningsnamn ska avvisas")
	}
	if body := set("agent2", "Agent1"); !strings.Contains(body, "används redan") {
		t.Error("någon annans agentnamn ska avvisas")
	}
	if body := set("agent2", "<b>"); !strings.Contains(body, "får bara innehålla") {
		t.Error("otillåtna tecken ska avvisas")
	}
	// Tomt fält återgår till agentnamnet.
	set("agent1", "")
	if u, _, err := db.GetUserByUsername(database, "agent1"); err != nil || u.DisplayName != "agent1" {
		t.Errorf("tomt visningsnamn ska ge agentnamnet: %+v %v", u, err)
	}
	// Ny agent kan få visningsnamn direkt.
	adminc.postForm(t, "/admin/agents/create", url.Values{
		"csrf": {csrf}, "username": {"Eda"}, "display": {"Eda Ö"}, "password": {"dino123"},
	})
	if u, _, err := db.GetUserByUsername(database, "eda"); err != nil || u.DisplayName != "Eda Ö" {
		t.Errorf("ny agent: %+v %v", u, err)
	}
}
