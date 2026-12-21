// Package auth innehåller lösenordshashning, sessionstokens och validering.
package auth

import (
	"errors"
	"regexp"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash används när agentnamnet saknas, så att svaret tar lika lång
// tid oavsett – skyddar mot tidsanalysering.
var dummyHash, _ = HashPassword("finns-ej-agent")

func VerifyDummy() bool {
	return VerifyPassword(dummyHash, "fel-lösenord-aldrig-rätt")
}

var usernameRe = regexp.MustCompile(`^[a-z0-9_-]{3,20}$`)

func ValidateUsername(u string) error {
	if !usernameRe.MatchString(u) {
		return errors.New("agentnamnet ska vara 3–20 tecken: a-z, 0-9, _ eller -")
	}
	return nil
}

// ValidatePassword kräver minst 4 tecken. Lösenorden ska vara så korta
// att åttaåringar kan dem (t.ex. "dino123") – onlinerate-limitern i
// inloggningsflödet bromsar gissningar, och kontona skapas alltid av en vuxen.
func ValidatePassword(p string) error {
	if n := utf8.RuneCountInString(p); n < 4 {
		return errors.New("lösenordet ska ha minst 4 tecken")
	} else if n > 72 {
		return errors.New("lösenordet får vara högst 72 tecken")
	}
	return nil
}
