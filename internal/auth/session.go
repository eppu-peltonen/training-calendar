package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// SessionLifetime is how long a login lasts: about a year and a month, the longest cookie
// lifetime browsers keep, so the user logs in once.
const SessionLifetime = 400 * 24 * time.Hour

// Token is the secret a session cookie carries.
type Token string

// NewToken returns a new random session token.
func NewToken() (Token, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return Token(base64.RawURLEncoding.EncodeToString(b)), nil
}

// ID is what the database keeps for the session: a hash of the token, so that a copy of the
// database does not log anyone in.
func (t Token) ID() string { return digest("session", t) }

// CSRF is the token requests that change something must send back in a header. It is tied to
// the session, so another site cannot know it.
func (t Token) CSRF() string { return digest("csrf", t) }

// CSRFMatches reports whether sent is the session's CSRF token.
func (t Token) CSRFMatches(sent string) bool {
	return subtle.ConstantTimeCompare([]byte(sent), []byte(t.CSRF())) == 1
}

func digest(purpose string, t Token) string {
	sum := sha256.Sum256([]byte(purpose + "\x00" + string(t)))
	return hex.EncodeToString(sum[:])
}
