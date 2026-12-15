package domain

import (
	"crypto/rand"
	"encoding/hex"
)

// NewID returns a prefixed random identifier.
func NewID(prefix string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
