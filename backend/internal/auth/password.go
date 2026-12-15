// Package auth implements bounded password hashing and authentication primitives.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// A single hash worker bounds memory and CPU pressure from login attempts.
// Callers must apply rate limits before entering this worker.
var hashSlot = make(chan struct{}, 1)
var ErrPassword = errors.New("password must contain 12 to 1024 bytes")
var ErrBusy = errors.New("authentication busy")

const memory = 19 * 1024
const iterations = 2

func derive(password string, salt []byte) ([]byte, error) {
	select {
	case hashSlot <- struct{}{}:
	default:
		return nil, ErrBusy
	}
	defer func() { <-hashSlot }()
	return argon2.IDKey([]byte(password), salt, iterations, memory, 1, 32), nil
}

// HashPassword produces an explicitly versioned Argon2id encoded hash.
func HashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 1024 {
		return "", ErrPassword
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash, err := derive(password, salt)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$argon2id$v=19$m=19456,t=2,p=1$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}

// VerifyPassword accepts only bounded, supported parameters, even for corrupt DB data.
func VerifyPassword(encoded, password string) (bool, error) {
	if len(password) > 1024 || len(encoded) > 256 {
		return false, nil
	}
	p := strings.Split(encoded, "$")
	if len(p) != 6 || p[0] != "" || p[1] != "argon2id" || p[2] != "v=19" || p[3] != "m=19456,t=2,p=1" {
		return false, nil
	}
	salt, err := base64.RawStdEncoding.Strict().DecodeString(p[4])
	if err != nil || len(salt) != 16 {
		return false, nil
	}
	want, err := base64.RawStdEncoding.Strict().DecodeString(p[5])
	if err != nil || len(want) != 32 {
		return false, nil
	}
	got, err := derive(password, salt)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
