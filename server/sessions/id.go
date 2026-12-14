// Package sessions creates DCode session IDs and stores session state.
package sessions

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// ID identifies a DCode session. It forms the shareable page link.
type ID string

// idBytes is the number of random bytes in an ID (128 bits, 22 URL-safe characters).
const idBytes = 16

// NewID returns a new random, URL-safe session ID.
func NewID() (ID, error) {
	b := make([]byte, idBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating session id: %w", err)
	}
	return ID(base64.RawURLEncoding.EncodeToString(b)), nil
}

// Valid reports whether id has the shape of an ID made by NewID.
func (id ID) Valid() bool {
	b, err := base64.RawURLEncoding.DecodeString(string(id))
	return err == nil && len(b) == idBytes
}

func (id ID) String() string { return string(id) }
