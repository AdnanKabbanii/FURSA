// Package auth implements FURSA's own authentication: argon2id passwords,
// opaque server-side sessions, single-use email tokens and rate limits.
// Tokens and passwords are never stored in plaintext.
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

// Argon2id parameters from the OWASP Password Storage Cheat Sheet
// (m=19 MiB, t=2, p=1). Stored with each hash so they can be raised later;
// Verify reports when a stored hash uses weaker parameters.
var params = argonParams{memoryKiB: 19 * 1024, iterations: 2, parallelism: 1, saltLen: 16, keyLen: 32}

type argonParams struct {
	memoryKiB   uint32
	iterations  uint32
	parallelism uint8
	saltLen     int
	keyLen      uint32
}

const (
	MinPasswordLen = 10
	MaxPasswordLen = 128 // bounds hashing cost per request
)

var ErrWeakPassword = fmt.Errorf("password must be %d to %d characters", MinPasswordLen, MaxPasswordLen)

func CheckPasswordPolicy(pw string) error {
	n := utf8.RuneCountInString(pw)
	if n < MinPasswordLen || n > MaxPasswordLen {
		return ErrWeakPassword
	}
	return nil
}

// HashPassword returns a PHC-format argon2id string.
func HashPassword(pw string) (string, error) {
	salt := make([]byte, params.saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(pw), salt, params.iterations, params.memoryKiB, params.parallelism, params.keyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, params.memoryKiB, params.iterations,
		params.parallelism, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// VerifyPassword compares in constant time. needsRehash is true when the
// stored hash used weaker parameters than the current ones.
func VerifyPassword(pw, encoded string) (ok, needsRehash bool, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, false, errors.New("unsupported hash format")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, false, errors.New("unsupported argon2 version")
	}
	var p argonParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memoryKiB, &p.iterations, &p.parallelism); err != nil {
		return false, false, err
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, false, err
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false, false, err
	}
	got := argon2.IDKey([]byte(pw), salt, p.iterations, p.memoryKiB, p.parallelism, uint32(len(want)))
	ok = subtle.ConstantTimeCompare(got, want) == 1
	needsRehash = p.memoryKiB < params.memoryKiB || p.iterations < params.iterations || len(want) < int(params.keyLen)
	return ok, needsRehash, nil
}

// dummyHash is verified against when an email has no password, so a login
// attempt for an unknown account costs the same time as for a known one.
var dummyHash = func() string {
	h, err := HashPassword("not-a-real-password-placeholder")
	if err != nil {
		panic(err)
	}
	return h
}()

// BurnPasswordCheck spends one verification's worth of work.
func BurnPasswordCheck(pw string) { _, _, _ = VerifyPassword(pw, dummyHash) }
