package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestSecretTelegram(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()
	a := newClient(t, h)
	a.login(t, "agent1", "losen-agent1")
	csrfA := a.sessionCSRF(t)
	b := newClient(t, h)
	b.login(t, "agent2", "losen-agent2")
	csrfB := b.sessionCSRF(t)

	send := func(extra map[string]any) (int, map[string]any) {
		msg := map[string]any{"to": "agent2", "text": "hej agent", "cipher": "caesar", "key": "3"}
		for k, v := range extra {
			msg[k] = v
		}
		return a.postJSON(t, "/api/messages", msg, csrfA)
	}

	// Ordfiltret läser klartexten och kodordet, inte den kodade texten.
	for name, extra := range map[string]map[string]any{
		"elak klartext": {"text": "DIN IDIOT"},
		"elakt kodord":  {"cipher": "kodord", "key": "IDIOT"},
		"okänt chiffer": {"cipher": "enigma"},
		"fel nyckel":    {"key": "0"},
		"för långt":     {"text": strings.Repeat("HEJ ", 11)},
	} {
		if code, _ := send(extra); code != http.StatusBadRequest {
			t.Errorf("%s ska ge 400, fick %d", name, code)
		}
	}

	// Kontrollen kodar men sänder inget.
	if code, r := send(map[string]any{"check": true}); code != http.StatusOK || r["coded"] != "KHM DJHQW" {
		t.Fatalf("kontroll: %d %v", code, r)
	}
	if _, body := b.get(t, "/api/inbox/unread"); !strings.Contains(body, `"count":0`) {
		t.Fatalf("kontrollen ska inte sända något: %s", body)
	}
	if code, r := send(nil); code != http.StatusOK || r["id"] != float64(1) {
		t.Fatalf("sändning: %d %v", code, r)
	}

	// Kodknäckaren är stängd tills morsen är avkodad.
	if code, _ := b.postJSON(t, "/api/messages/1/hint", map[string]any{"step": 2}, csrfB); code != http.StatusBadRequest {
		t.Errorf("ledtråd före avkodning: %d", code)
	}
	if code, r := b.postJSON(t, "/api/messages/1/guess", map[string]any{"text": "KHM DJHQW"}, csrfB); code != http.StatusOK || r["correct"] != true || r["secret"] != true {
		t.Fatalf("avkodning: %d %v", code, r)
	}
	for _, path := range []string{"/inkorg", "/inkorg/1", "/inkorg/1/knack"} {
		if _, body := b.get(t, path); strings.Contains(body, "HEJ AGENT") {
			t.Errorf("%s visar klartexten innan koden är knäckt", path)
		}
	}
	if _, r := b.postJSON(t, "/api/messages/1/hint", map[string]any{"step": 1}, csrfB); r["cipher"] != "caesar" || r["key"] != nil {
		t.Errorf("första ledtråden: %v", r)
	}
	if _, r := b.postJSON(t, "/api/messages/1/solve", map[string]any{"text": "KHM DJHQW"}, csrfB); r["correct"] != false || r["text"] != nil {
		t.Errorf("fel lösning: %v", r)
	}
	if _, r := b.postJSON(t, "/api/messages/1/solve", map[string]any{"text": "HEJAGENT"}, csrfB); r["correct"] != true || r["text"] != "HEJ AGENT" {
		t.Errorf("rätt lösning: %v", r)
	}
	if _, body := b.get(t, "/inkorg/1/knack"); !strings.Contains(body, "HEJ AGENT") {
		t.Error("den knäckta texten ska finnas kvar")
	}
	if code, _ := a.get(t, "/inkorg/1/knack"); code != http.StatusNotFound {
		t.Errorf("bara mottagaren får öppna kodknäckaren, fick %d", code)
	}

	// Vuxna ser klartexten, och ett borttaget telegram lämnar inget kvar.
	if _, err := database.Exec(`UPDATE users SET is_moderator = 1 WHERE username = 'agent1'`); err != nil {
		t.Fatal(err)
	}
	if _, body := a.get(t, "/mod"); !strings.Contains(body, "HEJ AGENT") || !strings.Contains(body, "KHM DJHQW") {
		t.Error("/mod ska visa både klartext och kodad text")
	}
}
