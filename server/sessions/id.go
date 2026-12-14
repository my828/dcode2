// Package sessions creates DCode session IDs and stores session state.
package sessions

import (
	"crypto/rand"
	"fmt"
)

// ID identifies a DCode session. It forms the shareable page link.
type ID string

// IDs are short enough to read aloud or type: 6 characters from A-Z, a-z
// and 0-9, about 56.8 billion possibilities. Because they are short, Create
// checks that a new ID isn't already in use.
const (
	idAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	idLength   = 6
)

// maxUnbiased is the largest multiple of len(idAlphabet) that fits in a byte.
// Random bytes at or above it are skipped so every character is equally likely.
const maxUnbiased = 256 - 256%len(idAlphabet)

// NewID returns a new random session ID.
func NewID() (ID, error) {
	id := make([]byte, 0, idLength)
	buf := make([]byte, idLength*2)
	for len(id) < idLength {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("generating session id: %w", err)
		}
		for _, b := range buf {
			if int(b) < maxUnbiased && len(id) < idLength {
				id = append(id, idAlphabet[int(b)%len(idAlphabet)])
			}
		}
	}
	return ID(id), nil
}

// Valid reports whether id has the shape of an ID made by NewID.
func (id ID) Valid() bool {
	if len(id) != idLength {
		return false
	}
	for _, c := range []byte(id) {
		if !('A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9') {
			return false
		}
	}
	return true
}

func (id ID) String() string { return string(id) }
