package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"regexp"
)

// NewSessionToken skapar en ny slumpad sessionstoken. Cookien får råtoken;
// databasen lagrar bara SHA-256-hashen, så ett dataläckage i SQLite räcker
// inte för att kapas som någon annan.
func NewSessionToken() (raw string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(raw))
	return raw, h[:], nil
}

func HashToken(raw string) []byte {
	h := sha256.Sum256([]byte(raw))
	return h[:]
}

// NewCSRF skapar en slumpad CSRF-token (32 hex-tecken).
func NewCSRF() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("kryptorandom saknas: " + err.Error())
	}
	return hex.EncodeToString(b)
}

var csrfRe = regexp.MustCompile(`^[a-f0-9]{32}$`)

// ValidCSRF kontrollerar formatet på en CSRF-token.
func ValidCSRF(v string) bool { return csrfRe.MatchString(v) }
