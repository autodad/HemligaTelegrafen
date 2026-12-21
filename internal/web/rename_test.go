package web

// rename_test.go – namnbyte i /admin: sessioner, telegram, framsteg och
// moderatorrollen ska följa med, gamla namnet ska sluta gälla och upptagna
// namn avvisas.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"hemligatelegrafen/internal/db"
)

func TestAdminRename(t *testing.T) {
	s, database := newAdminServer(t)
	seedAgents(t, database)
	h := s.Routes()

	adminc := newClient(t, h)
	adminc.adminLogin(t, "långt-admin-lösenord-123")
	csrf := adminc.adminCSRF(t)

	// agent1 sänder ett telegram och görs till moderator – båda ska
	// följa med vid namnbytet.
	sender := newClient(t, h)
	sender.login(t, "agent1", "losen-agent1")
	csrf1 := sender.sessionCSRF(t)
	if code, resp := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ"}, csrf1); code != http.StatusOK {
		t.Fatalf("sändning: %d %v", code, resp)
	}
	if err := db.SetModerator(database, "agent1", true); err != nil {
		t.Fatal(err)
	}

	// Byt namn agent1 -> agent-eda.
	code, res := adminc.postForm(t, "/admin/agents/rename", url.Values{
		"csrf": {csrf}, "username": {"agent1"}, "newname": {"agent-eda"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("namnbyte ska redirecta (303), fick %d", code)
	}
	loc := res.Header.Get("Location")
	if !strings.HasPrefix(loc, "/admin?msg=") {
		t.Fatalf("saknar flash-redirect: %q", loc)
	}
	_, flashBody := adminc.get(t, loc)
	if !strings.Contains(flashBody, "heter nu") || !strings.Contains(flashBody, "agent-eda") {
		t.Error("flashen ska bekräfta namnbytet")
	}

	// Det nya namnet gäller direkt: samma lösenord, samma moderatorroll.
	c2 := newClient(t, h)
	c2.login(t, "agent-eda", "losen-agent1")
	if code, _ := c2.get(t, "/mod"); code != http.StatusOK {
		t.Errorf("moderatorrollen ska följa med (200), fick %d", code)
	}
	_, hem := c2.get(t, "/hem")
	if !strings.Contains(hem, "agent-eda") {
		t.Error("hem-sidan ska visa det nya namnet")
	}

	// Gamla namnet loggar inte längre in.
	old := newClient(t, h)
	_, loginBody := old.get(t, "/login")
	m := csrfFieldRe.FindSubmatch([]byte(loginBody))
	if m == nil {
		t.Fatal("ingen csrf på /login")
	}
	old.postForm(t, "/login", url.Values{
		"username": {"agent1"}, "password": {"losen-agent1"}, "csrf": {string(m[1])},
	})
	if code, _ := old.get(t, "/hem"); code != http.StatusSeeOther {
		t.Errorf("gammalt namn ska inte kunna logga in (303 på /hem), fick %d", code)
	}

	// Telegrammet följer med: mottagaren ser nya avsändarnamnet.
	receiver := newClient(t, h)
	receiver.login(t, "agent2", "losen-agent2")
	_, inkorg := receiver.get(t, "/inkorg")
	if !strings.Contains(inkorg, "agent-eda") {
		t.Error("inkorgen ska visa avsändarens nya namn")
	}

	// Upptagna namn (även versaler) avvisas.
	code, res = adminc.postForm(t, "/admin/agents/rename", url.Values{
		"csrf": {csrf}, "username": {"agent-eda"}, "newname": {"AGENT2"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("upptaget namn ska redirecta med fel (303), fick %d", code)
	}
	_, flashBody = adminc.get(t, res.Header.Get("Location"))
	if !strings.Contains(flashBody, "redan upptaget") {
		t.Error("flash ska varna om upptaget namn")
	}
	if err := db.RenameUser(database, "agent-eda", "AGENT2"); err != db.ErrTaken {
		t.Errorf("db-nivå: samma namn med versaler ska ge ErrTaken, fick %v", err)
	}

	// POST utan CSRF avvisas.
	code, _ = adminc.postForm(t, "/admin/agents/rename", url.Values{
		"username": {"agent-eda"}, "newname": {"xyz"},
	})
	if code != http.StatusForbidden {
		t.Errorf("POST utan CSRF ska ge 403, fick %d", code)
	}
}
