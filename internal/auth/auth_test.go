package auth

import "testing"

func TestPasswordHashRoundtrip(t *testing.T) {
	h, err := HashPassword("radio77")
	if err != nil {
		t.Fatal(err)
	}
	if h == "radio77" || len(h) < 40 {
		t.Fatalf("hashen ser fel ut: %q", h)
	}
	if !VerifyPassword(h, "radio77") {
		t.Error("rätt lösenord ska verifiera")
	}
	if VerifyPassword(h, "radio78") {
		t.Error("fel lösenord ska inte verifiera")
	}
}

func TestValidateUsername(t *testing.T) {
	for _, ok := range []string{"agent1", "ab-1", "a_b_c", "123"} {
		if err := ValidateUsername(ok); err != nil {
			t.Errorf("%q ska vara giltigt: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "ab", "AGENT", "agent 1", "långt-namn-över-tjugo-tecken!", "agent.1"} {
		if err := ValidateUsername(bad); err == nil {
			t.Errorf("%q ska vara ogiltigt", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	// Minst 4 tecken – lösenorden ska vara korta nog för åttaåringar.
	if err := ValidatePassword("abc"); err == nil {
		t.Error("för kort lösenord ska refuseras")
	}
	if err := ValidatePassword("katt"); err != nil {
		t.Errorf("kort men barnvänligt lösenord ska gå: %v", err)
	}
	if err := ValidatePassword("lagom123"); err != nil {
		t.Errorf("lagom lösenord ska gå: %v", err)
	}
}

func TestCSRFAndTokens(t *testing.T) {
	raw, hash, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(hash) != 32 {
		t.Fatalf("hash längd: %d", len(hash))
	}
	if string(HashToken(raw)) != string(hash) {
		t.Error("HashToken ska matcha NewSessionToken")
	}
	c1, c2 := NewCSRF(), NewCSRF()
	if !ValidCSRF(c1) || !ValidCSRF(c2) || c1 == c2 {
		t.Errorf("csrf: %q %q", c1, c2)
	}
	if ValidCSRF("ogiltigt") {
		t.Error("ogiltig csrf ska refuseras")
	}
}
