// Package auth innehåller lösenordshashning, sessionstokens och validering.
package auth

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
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

// CleanDisplayName städar och kontrollerar ett visningsnamn: bokstäver (även
// stora och å/ä/ö), siffror, mellanslag och enkla skiljetecken. Tomt är
// tillåtet och betyder att agentnamnet visas.
func CleanDisplayName(v string) (string, error) {
	v = strings.Join(strings.Fields(v), " ")
	if utf8.RuneCountInString(v) > 20 {
		return "", errors.New("visningsnamnet får vara högst 20 tecken")
	}
	for _, r := range v {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(" _-.'", r) {
			return "", errors.New("visningsnamnet får bara innehålla bokstäver, siffror, mellanslag och _ - . '")
		}
	}
	return v, nil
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
