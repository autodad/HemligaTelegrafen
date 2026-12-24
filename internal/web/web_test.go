package web

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"hemligatelegrafen/internal/auth"
	"hemligatelegrafen/internal/config"
	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
	webassets "hemligatelegrafen/web"
)

type client struct {
	base   string
	client *http.Client
}

func newServer(t *testing.T) (*Server, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "web.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	cfg := config.Config{Addr: "test", DBPath: path}
	s, err := New(database, cfg, morse.Public(nil))
	if err != nil {
		t.Fatal(err)
	}
	return s, database
}

func newClient(t *testing.T, h http.Handler) *client {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &client{base: ts.URL, client: &http.Client{
		Jar: jar,
		// Följ inte redirects – vi vill se de faktiska statuskoderna.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

var csrfFieldRe = regexp.MustCompile(`name="csrf" value="([a-f0-9]{32})"`)

// login hämtar inloggningssidan (för CSRF-cookien) och loggar in.
func (c *client) login(t *testing.T, username, password string) {
	t.Helper()
	res, err := c.client.Get(c.base + "/login")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	m := csrfFieldRe.FindSubmatch(body)
	if m == nil {
		t.Fatal("hittar ingen csrf-token i inloggningsformuläret")
	}
	form := url.Values{
		"csrf":     {string(m[1])},
		"username": {username},
		"password": {password},
	}
	res, err = c.client.PostForm(c.base+"/login", form)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("inloggning: status %d, vill ha 303", res.StatusCode)
	}
}

func (c *client) get(t *testing.T, path string) (int, string) {
	t.Helper()
	res, err := c.client.Get(c.base + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(body)
}

func (c *client) postJSON(t *testing.T, path string, payload any, csrf string) (int, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, c.base+path, strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	res, err := c.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return res.StatusCode, out
}

// sessionCSRF hämtar en skyddad sida och plockar token ur meta-taggen.
func (c *client) sessionCSRF(t *testing.T) string {
	t.Helper()
	_, body := c.get(t, "/hem")
	m := regexp.MustCompile(`name="csrf-token" content="([a-f0-9]{32})"`).FindSubmatch([]byte(body))
	if m == nil {
		t.Fatal("hittar ingen csrf-token i meta-taggen")
	}
	return string(m[1])
}

// TestStylesheetHasCoreClasses vaktar mot ett trasigt Tailwind-bygg:
// om content-globs pekar fel renser Tailwind bort @layer-klasserna och
// utility-klasserna, och gränssnittet blir oanvändbart. Detta test går
// då sönder direkt i `go test ./...`.
func TestStylesheetHasCoreClasses(t *testing.T) {
	f, err := webassets.FS.Open("static/css/app.css")
	if err != nil {
		t.Fatalf("app.css saknas i den inbäddade statiken: %v", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	css := string(raw)
	if len(css) < 20000 {
		t.Errorf("app.css är %d byte – ser ut som Tailwind skannade inga filer", len(css))
	}
	must := []string{
		".keyer-hit",          // telegrafknappen
		".keyer-ring-svg",     // pausringen
		".panel",              // panelkomponent
		".btn",                // knappar
		".alpha-card",         // kodboken
		".tree-node",          // avkodningsträdet
		".slot",               // bokstavsslots i träning
		".lamp",               // oläst-lampan
		".toast",              // toast
		".fusk-inline",        // nybörjarlägets always-open-panel
		".drawer-sheet",       // aspirantens fusk-lapp
		".diff-card",          // svårighetsgradsväljaren
		".choice-btn",         // lyssna-lägets bokstadsval
		".hidden{",            // JS-växling av paneler
		".flex{",              // layout
		".grid{",              // layout
		".bg-olive-950",       // sidbakgrund
		".text-stone-200",     // textfärg
		".min-h-\\[100dvh\\]", // body
		".diff-tone-agent",    // svårighetsgradens färg på Hem
		".mission-bar",        // uppdragsstapeln på Hem
		"@keyframes lamp-blink",
		"@keyframes card-guide",
	}
	for _, sel := range must {
		if !strings.Contains(css, sel) {
			t.Errorf("app.css saknar %q – kör `make css` och kontrollera tailwind.config.js", sel)
		}
	}
}

func seedAgents(t *testing.T, database *sql.DB) {
	t.Helper()
	for _, name := range []string{"agent1", "agent2"} {
		hash, err := auth.HashPassword("losen-" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.CreateUser(database, name, hash); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoginFlow(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	bad := newClient(t, h)
	code, _ := bad.get(t, "/hem")
	if code != http.StatusSeeOther {
		t.Fatalf("oinloggad på /hem ska redirectas (303), fick %d", code)
	}

	good := newClient(t, h)
	good.login(t, "agent1", "losen-agent1")
	code, body := good.get(t, "/hem")
	if code != http.StatusOK {
		t.Fatalf("/hem ska vara 200, fick %d", code)
	}
	if !strings.Contains(body, "agent1") {
		t.Error("hem-sidan ska visa agentnamnet")
	}
	if !strings.Contains(body, "Nybörjare") {
		t.Error("ny agent ska ha graden Rekryt")
	}
}

func TestSendAndDecodeTelegram(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	sender := newClient(t, h)
	sender.login(t, "agent1", "losen-agent1")
	csrf1 := sender.sessionCSRF(t)

	// Utan CSRF-token ska POST avvisas.
	code, _ := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "HEJ"}, "")
	if code != http.StatusForbidden {
		t.Fatalf("POST utan CSRF ska ge 403, fick %d", code)
	}

	code, resp := sender.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "hej  agent"}, csrf1)
	if code != http.StatusOK {
		t.Fatalf("sändning: %d %v", code, resp)
	}
	if resp["morse"] != ".... . .--- / .- --. . -. -" {
		t.Errorf("morse = %v", resp["morse"])
	}

	// Mottagaren agent2.
	receiver := newClient(t, h)
	receiver.login(t, "agent2", "losen-agent2")
	csrf2 := receiver.sessionCSRF(t)

	code, unreadBody := receiver.get(t, "/api/inbox/unread")
	if code != http.StatusOK {
		t.Fatalf("unread: %d", code)
	}
	if !strings.Contains(unreadBody, `"count":1`) {
		t.Errorf("olästa ska vara 1: %s", unreadBody)
	}

	_, inboxBody := receiver.get(t, "/inkorg")
	if !strings.Contains(inboxBody, "agent1") || !strings.Contains(inboxBody, "Nytt telegram") {
		t.Error("inkorgen ska visa avsändare och nytt-lampa")
	}

	_, telegramBody := receiver.get(t, "/inkorg/1")
	if !strings.Contains(telegramBody, ".... . .---") {
		t.Error("telegram-sidan ska visa morsesevensen")
	}
	if strings.Contains(telegramBody, "HEJ AGENT") {
		t.Error("klartext ska INTE skickas till mottagaren innan gissning/facit")
	}

	// Fel gissning…
	code, g := receiver.postJSON(t, "/api/messages/1/guess", map[string]any{"text": "NÅT ANNAT"}, csrf2)
	if code != http.StatusOK || g["correct"] == true {
		t.Errorf("fel gissning ska ge correct=false: %d %v", code, g)
	}
	// …rätt gissning.
	code, g = receiver.postJSON(t, "/api/messages/1/guess", map[string]any{"text": "hej agent"}, csrf2)
	if code != http.StatusOK || g["correct"] != true {
		t.Fatalf("rätt gissning ska ge correct=true: %d %v", code, g)
	}
	if g["text"] != "HEJ AGENT" {
		t.Errorf("facit-text = %v", g["text"])
	}

	// Avsändaren får inte läsa mottagarens telegram.
	code, _ = sender.get(t, "/inkorg/1")
	if code != http.StatusNotFound {
		t.Errorf("avsändaren ska inte ha tillgång till telegrammet (404), fick %d", code)
	}
}

func TestTrainingCompleteAndBadges(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)

	code, resp := c.postJSON(t, "/api/training/complete",
		map[string]any{"levelId": 1, "mode": "send", "firstTry": 5, "total": 5}, csrf)
	if code != http.StatusOK {
		t.Fatalf("training: %d %v", code, resp)
	}
	if resp["stars"].(float64) != 3 {
		t.Errorf("5/5 första försöket ska ge 3 stjärnor: %v", resp["stars"])
	}
	prog := resp["progress"].(map[string]any)
	if prog["rank"].(map[string]any)["key"] != "recruit" || prog["rankUp"] != true {
		t.Errorf("första uppdraget ska ge den nya graden Rekryt: %v", prog)
	}

	// Stapeln på Hem räknar uppdrag (Skicka och Lyssna var för sig).
	if _, home := c.get(t, "/hem"); !strings.Contains(home, "1 av 16") || strings.Count(home, `class="is-done"`) != 1 {
		t.Error("hem ska visa 1 av 16 klarade uppdrag")
	}

	// Lyssna-läget klart med 4/5.
	code, resp = c.postJSON(t, "/api/training/complete",
		map[string]any{"levelId": 1, "mode": "listen", "firstTry": 4, "total": 5}, csrf)
	if code != http.StatusOK || resp["stars"].(float64) != 2 {
		t.Fatalf("4/5 ska ge 2 stjärnor: %d %v", code, resp)
	}
	prog = resp["progress"].(map[string]any)
	if prog["rank"].(map[string]any)["key"] != "recruit" || prog["rankUp"] != false {
		t.Errorf("andra uppdraget ska inte ge en ny grad: %v", prog)
	}
	badges := prog["badges"].([]any)
	found := map[string]bool{}
	for _, b := range badges {
		found[b.(string)] = true
	}
	for _, want := range []string{"listener", "level1", "star_shooter"} {
		if !found[want] {
			t.Errorf("märke %q saknas: %v", want, badges)
		}
	}
}

// TestSentenceMission: meningsnivån har tre uppgifter per uppdrag,
// låses upp av nivå 6 och ger sitt eget märke.
func TestSentenceMission(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	c := newClient(t, s.Routes())
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)

	complete := func(level int, mode string, firstTry, total int) (int, map[string]any) {
		return c.postJSON(t, "/api/training/complete",
			map[string]any{"levelId": level, "mode": mode, "firstTry": firstTry, "total": total}, csrf)
	}
	unlocked7 := func(resp map[string]any) bool {
		levels := resp["progress"].(map[string]any)["levels"].([]any)
		return levels[6].(map[string]any)["unlocked"].(bool)
	}
	var resp map[string]any
	for level := 1; level <= 6; level++ {
		_, resp = complete(level, "send", 5, 5)
		if unlocked7(resp) {
			t.Fatalf("nivå 7 ska vara låst innan nivå %d är klar", level)
		}
		_, resp = complete(level, "listen", 5, 5)
	}
	if !unlocked7(resp) {
		t.Fatal("nivå 7 ska låsas upp av nivå 6")
	}
	if code, _ := complete(7, "send", 5, 5); code != http.StatusBadRequest {
		t.Errorf("fel antal uppgifter ska ge 400, fick %d", code)
	}
	if code, resp := complete(7, "send", 1, 3); code != http.StatusOK || resp["stars"].(float64) != 1 {
		t.Errorf("1/3 ska ge en stjärna: %d %v", code, resp)
	}
	_, resp = complete(7, "listen", 3, 3)
	got := map[string]bool{}
	for _, b := range resp["progress"].(map[string]any)["newBadges"].([]any) {
		got[b.(map[string]any)["key"].(string)] = true
	}
	if !got["level7"] || got["master_agent"] {
		t.Errorf("klar nivå 7 ska ge level7 men inte master_agent: %v", got)
	}
	// Nivå 8 låses upp av nivå 7, och först då är alla nivåer klara.
	complete(8, "send", 5, 5)
	_, resp = complete(8, "listen", 5, 5)
	got = map[string]bool{}
	for _, b := range resp["progress"].(map[string]any)["newBadges"].([]any) {
		got[b.(map[string]any)["key"].(string)] = true
	}
	if !got["level8"] || !got["master_agent"] {
		t.Errorf("klar nivå 8 ska ge level8 och master_agent: %v", got)
	}
	// Medaljen gäller bara svårighetsgraden man spelade i.
	if !got["medal_nyborjare"] || got["medal_aspirant"] || got["medal_agent"] {
		t.Errorf("alla uppdrag som nybörjare ska ge bara nybörjarmedaljen: %v", got)
	}
	_, home := c.get(t, "/hem")
	for _, want := range []string{"peg-map.webp", "peg-efterlyst.webp", "peg-forkladnad.webp", "peg-peruk1.webp", "peg-medal1.webp"} {
		if !strings.Contains(home, want) {
			t.Errorf("hem ska visa %s", want)
		}
	}
	for _, not := range []string{"peg-peruk2.webp", "peg-medal2.webp", "peg-medal3.webp"} {
		if strings.Contains(home, not) {
			t.Errorf("hem ska inte visa %s än", not)
		}
	}
	// Kodboken på träningssidan har siffrorna, dolda tills nivå 8 spelas.
	if _, body := c.get(t, "/trana"); !strings.Contains(body, `class="alpha-card hidden" data-extra-char data-char="7"`) {
		t.Error("träningens kodbok ska ha siffrorna dolda")
	}
	// Radions kodbok har Å, Ä, Ö framme och siffrorna dolda bakom 0–9-knappen.
	_, radio := c.get(t, "/radio")
	for _, want := range []string{`class="alpha-card" data-char="Å"`, `class="alpha-card hidden" data-extra-char data-char="7"`, "data-digits-toggle"} {
		if !strings.Contains(radio, want) {
			t.Errorf("radions kodbok saknar %s", want)
		}
	}
}

// TestRankFollowsDifficulty: graden följer det svåraste spåret, sjunker inte
// när man byter tillbaka, tar yrke efter avataren och syns för avsändaren.
func TestRankFollowsDifficulty(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()
	c := newClient(t, h)
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)
	c.postJSON(t, "/api/settings/avatar", map[string]any{"avatar": "dino_ghost"}, csrf)
	set := func(d string) {
		if code, _ := c.postJSON(t, "/api/settings/difficulty", map[string]any{"difficulty": d}, csrf); code != http.StatusOK {
			t.Fatalf("svårighetsgrad %s: %d", d, code)
		}
	}
	set("agent")
	if _, body := c.get(t, "/hem"); strings.Contains(body, "Fältspökjägare") {
		t.Error("att bara byta svårighetsgrad ska inte ge en grad")
	}
	c.postJSON(t, "/api/training/complete", map[string]any{"levelId": 1, "mode": "send", "firstTry": 5, "total": 5}, csrf)
	set("nyborjare")
	if _, body := c.get(t, "/hem"); !strings.Contains(body, "Fältspökjägare") || !strings.Contains(body, "★★★") {
		t.Error("graden ska finnas kvar i en lättare svårighetsgrad")
	}
	other := newClient(t, h)
	other.login(t, "agent2", "losen-agent2")
	if _, body := other.get(t, "/radio"); !strings.Contains(body, `data-rank="Fältspökjägare" data-stars="★★★"`) {
		t.Error("radion ska visa mottagarens grad")
	}
}

// TestMilestoneBadges: upprepningsmärkena delas ut vid exakt rätt antal och
// varje märke i Milestones finns i märkeslistan.
func TestMilestoneBadges(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	c := newClient(t, s.Routes())
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)

	names := map[string]bool{}
	for _, b := range morse.Badges {
		names[b.Key] = true
	}
	want := map[int]map[int]string{} // nivå -> antal -> märke
	for _, m := range morse.Milestones {
		if !names[m.Badge] {
			t.Errorf("märket %q saknas i Badges", m.Badge)
		}
		if want[m.Level] == nil {
			want[m.Level] = map[int]string{}
		}
		want[m.Level][m.Count] = m.Badge
	}
	for level := 4; level <= 7; level++ {
		total := 5
		if level == 7 {
			total = 3
		}
		for n := 1; n <= 51; n++ {
			mode := "send"
			if n%2 == 0 {
				mode = "listen"
			}
			_, resp := c.postJSON(t, "/api/training/complete",
				map[string]any{"levelId": level, "mode": mode, "firstTry": total, "total": total}, csrf)
			got := ""
			for _, b := range resp["progress"].(map[string]any)["newBadges"].([]any) {
				if key := b.(map[string]any)["key"].(string); strings.HasPrefix(key, "lvl") {
					got += key
				}
			}
			if got != want[level][n] {
				t.Errorf("nivå %d, gång %d: nytt märke %q, vill ha %q", level, n, got, want[level][n])
			}
		}
	}
	_, body := c.get(t, "/hem")
	if strings.Contains(body, "×20") || !strings.Contains(body, "Korta meningar ×50") {
		t.Error("hem ska visa de nya upprepningsmärkena, inte de gamla")
	}
}

// TestSendSwedishLettersAndDigits: radion sänder A–Ö och siffror även utan
// HT_EXTRA_LETTERS, och ordfiltret känner igen orden med prickar.
func TestSendSwedishLettersAndDigits(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	c := newClient(t, s.Routes())
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)

	code, resp := c.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": "åäö 73"}, csrf)
	if code != http.StatusOK || resp["text"] != "ÅÄÖ 73" || resp["morse"] != ".--.- .-.- ---. / --... ...--" {
		t.Fatalf("sändning: %d %v", code, resp)
	}
	for _, text := range []string{"DIN ÅSNA", "DIN 1D1OT"} {
		if code, _ := c.postJSON(t, "/api/messages", map[string]any{"to": "agent2", "text": text}, csrf); code != http.StatusBadRequest {
			t.Errorf("%s ska stoppas av ordfiltret (400), fick %d", text, code)
		}
	}
}

func TestSendMessageValidation(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)

	cases := []struct {
		name string
		to   string
		text string
	}{
		{"tomt", "agent2", "   "},
		{"till sig själv", "agent1", "HEJ"},
		{"otillåtet tecken", "agent2", "HEJ!"},
		{"okänd mottagare", "spion", "HEJ"},
	}
	for _, tc := range cases {
		code, _ := c.postJSON(t, "/api/messages", map[string]any{"to": tc.to, "text": tc.text}, csrf)
		if code != http.StatusBadRequest {
			t.Errorf("%s: ska ge 400, fick %d", tc.name, code)
		}
	}
}

func TestDifficultySetting(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)

	// Ny agent har nyborjare som default.
	_, body := c.get(t, "/hem")
	if !strings.Contains(body, `data-difficulty="nyborjare"`) {
		t.Error("default ska vara nyborjare")
	}

	// Ogiltig svårighetsgrad avvisas.
	code, _ := c.postJSON(t, "/api/settings/difficulty", map[string]any{"difficulty": "spion"}, csrf)
	if code != http.StatusBadRequest {
		t.Fatalf("ogiltig svårighetsgrad ska ge 400, fick %d", code)
	}

	// Giltig svårighetsgrad sparas och styr renderingen.
	code, resp := c.postJSON(t, "/api/settings/difficulty", map[string]any{"difficulty": "agent"}, csrf)
	if code != http.StatusOK || resp["difficulty"] != "agent" {
		t.Fatalf("spara agent: %d %v", code, resp)
	}
	_, body = c.get(t, "/hem")
	if !strings.Contains(body, `data-difficulty="agent"`) {
		t.Error("hem ska rapportera agent")
	}
	_, trainBody := c.get(t, "/trana")
	if strings.Contains(trainBody, "data-drawer-toggle") {
		t.Error("agent ska inte ha någon fusk-lapp-knapp")
	}
	if strings.Contains(trainBody, "fusk-inline") {
		t.Error("agent ska inte ha någon fusk-panel")
	}

	// Aspirant får knappen och den stängbara panelen.
	code, _ = c.postJSON(t, "/api/settings/difficulty", map[string]any{"difficulty": "aspirant"}, csrf)
	if code != http.StatusOK {
		t.Fatalf("spara aspirant: %d", code)
	}
	_, trainBody = c.get(t, "/trana")
	if !strings.Contains(trainBody, "data-drawer-toggle") {
		t.Error("aspirant ska ha fusk-lapp-knappen")
	}
	if !strings.Contains(trainBody, "drawer-sheet") {
		t.Error("aspirant ska ha den stängbara panelen")
	}

	// Nybörjare: panelen alltid framme (inline), ingen knapp.
	code, _ = c.postJSON(t, "/api/settings/difficulty", map[string]any{"difficulty": "nyborjare"}, csrf)
	if code != http.StatusOK {
		t.Fatalf("spara nyborjare: %d", code)
	}
	_, trainBody = c.get(t, "/trana")
	if strings.Contains(trainBody, "data-drawer-toggle") {
		t.Error("nybörjare ska inte ha fusk-lapp-knappen")
	}
	if !strings.Contains(trainBody, "fusk-inline") {
		t.Error("nybörjare ska ha panelen alltid framme")
	}
	// Uppgiftszonen visar målordet även i lyssna-läget (JS styr), men
	// mallen ska innehålla både target-word och keyer-word.
	if !strings.Contains(trainBody, "data-target-word") || !strings.Contains(trainBody, "data-keyer-word") {
		t.Error("ord-speglarna saknas i mallen")
	}
}

// TestAvatarSetting kontrollerar att avatarvalet valideras, sparas och
// dyker upp i renderingen (Hem och Radios "Från"-rad).
func TestAvatarSetting(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)
	c.login(t, "agent1", "losen-agent1")
	csrf := c.sessionCSRF(t)

	// Ny agent har ingen avatar (fallback-märket används i stället).
	_, body := c.get(t, "/hem")
	if !strings.Contains(body, "data-avatar-picker") {
		t.Error("hem ska ha en avatarväljare")
	}
	if strings.Contains(body, `avatar-active`) {
		t.Error("ny agent ska inte ha någon aktiv avatar")
	}

	// Ogiltig avatar avvisas.
	code, _ := c.postJSON(t, "/api/settings/avatar", map[string]any{"avatar": "hacker"}, csrf)
	if code != http.StatusBadRequest {
		t.Fatalf("ogiltig avatar ska ge 400, fick %d", code)
	}

	// Giltig avatar sparas och syns i renderingen.
	code, resp := c.postJSON(t, "/api/settings/avatar", map[string]any{"avatar": "dino_agent"}, csrf)
	if code != http.StatusOK || resp["avatar"] != "dino_agent" {
		t.Fatalf("spara avatar: %d %v", code, resp)
	}
	_, body = c.get(t, "/hem")
	if !strings.Contains(body, "avatar/dino_agent.png") {
		t.Error("hem ska visa den valda avataren")
	}
	if !strings.Contains(body, `class="avatar-card avatar-active"`) {
		t.Error("valda avataren ska vara markerad i väljaren")
	}

	// Radio-sidan visar "Från"-raden med avataren.
	_, radioBody := c.get(t, "/radio")
	if !strings.Contains(radioBody, "Från agent") || !strings.Contains(radioBody, "avatar/dino_agent.png") {
		t.Error("radio ska visa avsändarens avatar")
	}
}

// TestAdmin kontrollerar vuxen-centralen: avstängd utan HT_ADMIN_PASSWORD,
// inloggning, skapande av agenter (även korta barnvänliga lösenord) och
// lösenordsbyten.
func TestAdmin(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)

	// Utan admin-lösenord är allt /admin avstängt (404).
	if code, _ := c.get(t, "/admin"); code != http.StatusNotFound {
		t.Errorf("avstängd /admin ska ge 404, fick %d", code)
	}
	if code, _ := c.get(t, "/admin/login"); code != http.StatusNotFound {
		t.Errorf("avstängd /admin/login ska ge 404, fick %d", code)
	}

	// Starta en server med admin-lösenord (samma mönster som newServer).
	path := filepath.Join(t.TempDir(), "web.db")
	database2, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database2.Close() })
	s2, err := New(database2, config.Config{Addr: "test", DBPath: path, AdminPassword: "långt-admin-lösenord-123"}, morse.Public(nil))
	if err != nil {
		t.Fatal(err)
	}
	seedAgents(t, database2)
	c2 := newClient(t, s2.Routes())

	// /admin utan session skickas till inloggningen.
	if code, _ := c2.get(t, "/admin"); code != http.StatusSeeOther {
		t.Errorf("/admin utan session ska ge 303, fick %d", code)
	}

	// Fel admin-lösenord avvisas.
	if code, _ := c2.adminLogin(t, "fel-lösenord"); code != http.StatusSeeOther {
		t.Errorf("fel admin-lösenord ska ge 303 (tillbaka till formuläret), fick %d", code)
	}
	if code, _ := c2.get(t, "/admin"); code != http.StatusSeeOther {
		t.Error("fel admin-lösenord ska inte ge tillgång till /admin")
	}

	// Rätt admin-lösenord loggar in.
	if code, _ := c2.adminLogin(t, "långt-admin-lösenord-123"); code != http.StatusSeeOther {
		t.Errorf("rätt admin-lösenord ska ge 303, fick %d", code)
	}
	code, body := c2.get(t, "/admin")
	if code != http.StatusOK {
		t.Fatalf("/admin efter inloggning: %d", code)
	}
	if !strings.Contains(body, "Ny agent") || !strings.Contains(body, "Byt lösenord") {
		t.Error("centralen saknar formulären")
	}

	// Skapa agent med kort barnvänligt lösenord direkt i formuläret.
	csrf := c2.adminCSRF(t)
	code, _ = c2.postForm(t, "/admin/agents/create", url.Values{
		"csrf": {csrf}, "username": {"maja"}, "password": {"dino123"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("skapa agent: %d", code)
	}
	// Kontot finns och lösenordet är exakt det vuxenvalda.
	_, hash, err := db.GetUserByUsername(database2, "maja")
	if err != nil {
		t.Fatalf("maja saknas: %v", err)
	}
	if !auth.VerifyPassword(hash, "dino123") {
		t.Error("majas lösenord ska vara dino123")
	}

	// Tomt lösenord -> slumpas och visas exakt en gång i flashen.
	code, res := c2.postForm(t, "/admin/agents/create", url.Values{
		"csrf": {csrf}, "username": {"bosse"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("skapa agent utan lösenord: %d", code)
	}
	loc := res.Header.Get("Location")
	if !strings.HasPrefix(loc, "/admin?msg=") {
		t.Fatalf("saknar flash-redirect: %q", loc)
	}
	_, flashBody := c2.get(t, loc)
	m := flashPwRe.FindStringSubmatch(flashBody)
	if m == nil {
		t.Fatalf("slumpat lösenord syns inte i flashen: %s", flashBody)
	}
	// Flashen visas bara en gång.
	_, again := c2.get(t, loc)
	if flashPwRe.MatchString(again) {
		t.Error("flashen ska bara visas en gång")
	}
	_, bosseHash, err := db.GetUserByUsername(database2, "bosse")
	if err != nil {
		t.Fatalf("bosse saknas: %v", err)
	}
	if !auth.VerifyPassword(bosseHash, m[1]) {
		t.Errorf("bosse:s slumpade lösenord %q fungerar inte", m[1])
	}

	// Byt lösenord till ett barnvänligt.
	code, _ = c2.postForm(t, "/admin/agents/password", url.Values{
		"csrf": {csrf}, "username": {"maja"}, "password": {"katt"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("byt lösenord: %d", code)
	}
	_, hash, err = db.GetUserByUsername(database2, "maja")
	if err != nil {
		t.Fatal(err)
	}
	if auth.VerifyPassword(hash, "dino123") || !auth.VerifyPassword(hash, "katt") {
		t.Error("lösenordsbytet tog inte effekt")
	}

	// CSRF saknas -> 403.
	code, _ = c2.postForm(t, "/admin/agents/create", url.Values{"username": {"x-agent"}})
	if code != http.StatusForbidden {
		t.Errorf("post utan csrf ska ge 403, fick %d", code)
	}

	// Ta bort en agent: skapa först tima + ett oläst telegram till agent1,
	// så cascadet (telegram försvinner med agenten) kan verifieras.
	if _, err := db.CreateUser(database2, "tima", mustHash(t, "dino999")); err != nil {
		t.Fatal(err)
	}
	tima, _, err := db.GetUserByUsername(database2, "tima")
	if err != nil {
		t.Fatal(err)
	}
	agent1, _, err := db.GetUserByUsername(database2, "agent1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.InsertMessage(database2, tima.ID, agent1.ID, "KATT", "km.-.-"); err != nil {
		t.Fatal(err)
	}
	before, err := db.UnreadCount(database2, agent1.ID)
	if err != nil {
		t.Fatal(err)
	}

	csrf = c2.adminCSRF(t)
	code, _ = c2.postForm(t, "/admin/agents/delete", url.Values{
		"csrf": {csrf}, "username": {"tima"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("ta bort agent: %d", code)
	}
	if _, _, err := db.GetUserByUsername(database2, "tima"); err != db.ErrNotFound {
		t.Error("tima ska vara borttagen")
	}
	after, err := db.UnreadCount(database2, agent1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after != before-1 {
		t.Errorf("telegram från tima ska cascade-raderas: före %d, efter %d", before, after)
	}

	// Saknad agent -> tydligt felmeddelande i flashen, ingen krasch.
	code, res = c2.postForm(t, "/admin/agents/delete", url.Values{
		"csrf": {csrf}, "username": {"finnsej"},
	})
	if code != http.StatusSeeOther {
		t.Fatalf("ta bort saknad agent: %d", code)
	}
	_, flashBody = c2.get(t, res.Header.Get("Location"))
	if !strings.Contains(flashBody, "Det finns ingen agent med det namnet.") {
		t.Error("saknad agent ska ge tydligt felmeddelande")
	}
}

// mustHash hashas ett lösenord för testfixturer.
func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

var flashPwRe = regexp.MustCompile(`tracking-widest">([a-z0-9]{8})<`)

// adminLogin postar admin-lösenordet till /admin/login.
func (c *client) adminLogin(t *testing.T, password string) (int, *http.Response) {
	t.Helper()
	res, err := c.client.Get(c.base + "/admin/login")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	m := csrfFieldRe.FindSubmatch(body)
	if m == nil {
		t.Fatal("hittar ingen csrf-token i admin-inloggningen")
	}
	return c.postForm(t, "/admin/login", url.Values{"csrf": {string(m[1])}, "password": {password}})
}

// adminCSRF hämtar en giltig token från /admin.
func (c *client) adminCSRF(t *testing.T) string {
	t.Helper()
	_, body := c.get(t, "/admin")
	m := csrfFieldRe.FindSubmatch([]byte(body))
	if m == nil {
		t.Fatal("hittar ingen csrf-token på /admin")
	}
	return string(m[1])
}

// postForm postar ett HTML-formulär (cookies/jar följer med automatiskt).
func (c *client) postForm(t *testing.T, path string, form url.Values) (int, *http.Response) {
	t.Helper()
	res, err := c.client.PostForm(c.base+path, form)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res.StatusCode, res
}

// TestPwaBasics kontrollerar det installerbara webbappen: manifestet
// serveras med rätt innehållstyp, ikonerna finns och head har PWA-taggarna.
func TestPwaBasics(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)

	// Manifestet serveras med rätt innehållstyp och är giltig JSON.
	res, err := c.client.Get(c.base + "/static/manifest.webmanifest")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("manifest: %d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "application/manifest+json") {
		t.Errorf("manifest Content-Type = %q", ct)
	}
	var manifest map[string]any
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatalf("manifest är inte giltig JSON: %v", err)
	}
	if manifest["name"] != "Hemliga Telegrafen" || manifest["display"] != "standalone" {
		t.Error("manifest saknar namn/display")
	}
	icons, _ := manifest["icons"].([]any)
	if len(icons) < 4 {
		t.Errorf("manifest ska ha minst 4 ikoner (any + maskable), fick %d", len(icons))
	}

	// Ikonerna finns.
	for _, icon := range []string{"icon-192.png", "icon-512.png", "icon-maskable-192.png", "apple-touch-icon.png"} {
		res, err := c.client.Get(c.base + "/static/img/" + icon)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Errorf("%s: %d", icon, res.StatusCode)
		}
	}

	// Head har manifest + theme-color + iOS-taggar.
	_, loginBody := c.get(t, "/login")
	for _, want := range []string{
		`rel="manifest"`,
		`name="theme-color"`,
		`apple-mobile-web-app-capable`,
		`rel="apple-touch-icon"`,
		`viewport-fit=cover`,
	} {
		if !strings.Contains(loginBody, want) {
			t.Errorf("head saknar %q", want)
		}
	}
}

// TestOfflineSupport kontrollerar offline-grunderna: tjänstearbetaren
// serveras från roten med rätt typ och /offline är publik fallback-sida.
func TestOfflineSupport(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)

	code, body := c.get(t, "/sw.js")
	if code != http.StatusOK {
		t.Fatalf("sw.js: %d", code)
	}
	if !strings.Contains(body, "ht-v2") || !strings.Contains(body, "networkFirst") {
		t.Error("sw.js saknar cache- och nätverksstrategin")
	}

	code, body = c.get(t, "/offline")
	if code != http.StatusOK {
		t.Fatalf("offline: %d", code)
	}
	if !strings.Contains(body, "basstationen") || !strings.Contains(body, "/trana") {
		t.Error("offline-sidan saknar text eller träna-länk")
	}
}

func TestConfigAndSecurityHeaders(t *testing.T) {
	s, database := newServer(t)
	seedAgents(t, database)
	h := s.Routes()

	c := newClient(t, h)
	c.login(t, "agent1", "losen-agent1")

	code, body := c.get(t, "/api/config")
	if code != http.StatusOK {
		t.Fatalf("config: %d", code)
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(body), &cfg); err != nil {
		t.Fatalf("config är inte giltig JSON: %v", err)
	}
	levels := cfg["levels"].([]any)
	if len(levels) != 8 {
		t.Errorf("8 nivåer i konfigen, fick %d", len(levels))
	}
	for _, l := range levels {
		lvl := l.(map[string]any)
		if words, _ := lvl["words"].([]any); len(words) == 0 {
			t.Errorf("nivå %v saknar ord från databasen", lvl["id"])
		}
	}

	res, err := http.Get(c.base + "/login")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
		t.Errorf("CSP saknas: %q", csp)
	}
	if ref := res.Header.Get("Referrer-Policy"); ref != "no-referrer" {
		t.Errorf("Referrer-Policy = %q", ref)
	}
}
