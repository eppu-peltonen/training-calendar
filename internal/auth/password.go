// Package auth decides who is logged in: it hashes and checks the password, makes session
// tokens and the CSRF tokens tied to them, and limits login attempts. It owns the hash format
// and the session policy; it does not read cookies, clocks or the database.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// MinPasswordLength is the shortest password NewHash accepts, in characters.
const MinPasswordLength = 16

// argon2id parameters for new hashes: RFC 9106's second recommended option. Hashes keep their
// own parameters, so changing these later does not lock out a stored hash.
const (
	argonTime    = 3
	argonMemory  = 64 * 1024 // KiB
	argonThreads = 4
	argonKeyLen  = 32
	argonSaltLen = 16
)

// Hash is an argon2id password hash with its salt and parameters.
type Hash struct {
	time, memory uint32
	threads      uint8
	salt, key    []byte
}

// NewHash hashes password with a new random salt.
func NewHash(password string) (Hash, error) {
	if n := utf8.RuneCountInString(password); n < MinPasswordLength {
		return Hash{}, fmt.Errorf("the password has %d characters; use at least %d", n, MinPasswordLength)
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return Hash{}, err
	}
	h := Hash{time: argonTime, memory: argonMemory, threads: argonThreads, salt: salt}
	h.key = h.derive(password)
	return h, nil
}

// ParseHash reads a hash in the form String writes.
func ParseHash(s string) (Hash, error) {
	const want = "$argon2id$v=19$m=<memory>,t=<time>,p=<threads>$<salt>$<key>, as hash-password prints it"
	parts := strings.Split(s, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return Hash{}, fmt.Errorf("the password hash is not %s", want)
	}
	var h Hash
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &h.memory, &h.time, &h.threads); err != nil {
		return Hash{}, fmt.Errorf("the password hash parameters are not %s: %w", want, err)
	}
	var err1, err2 error
	h.salt, err1 = base64.RawStdEncoding.DecodeString(parts[4])
	h.key, err2 = base64.RawStdEncoding.DecodeString(parts[5])
	if err := errors.Join(err1, err2); err != nil || len(h.salt) == 0 || len(h.key) == 0 || h.time == 0 || h.threads == 0 {
		return Hash{}, fmt.Errorf("the password hash is not %s", want)
	}
	return h, nil
}

// String writes the hash in the PHC string format.
func (h Hash) String() string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, h.memory, h.time, h.threads,
		base64.RawStdEncoding.EncodeToString(h.salt), base64.RawStdEncoding.EncodeToString(h.key))
}

// Matches reports whether password is the one h was made from.
func (h Hash) Matches(password string) bool {
	if len(h.key) == 0 {
		return false
	}
	return subtle.ConstantTimeCompare(h.derive(password), h.key) == 1
}

func (h Hash) derive(password string) []byte {
	keyLen := uint32(len(h.key))
	if keyLen == 0 {
		keyLen = argonKeyLen
	}
	return argon2.IDKey([]byte(password), h.salt, h.time, h.memory, h.threads, keyLen)
}
