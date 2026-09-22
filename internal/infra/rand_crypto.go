package infra

import (
	"crypto/rand"
	"encoding/binary"

	"github.com/google/uuid"
)

// CryptoRand implements service.Rand via crypto/rand.
type CryptoRand struct{}

// Intn returns [0,n) using crypto/rand (modulo bias negligible for MVP).
func (CryptoRand) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	v := binary.LittleEndian.Uint64(b[:])
	return int(v % uint64(n))
}

// UUIDv7Gen implements service.IDGen via UUIDv7.
type UUIDv7Gen struct{}

// NewID returns a UUIDv7 string.
func (UUIDv7Gen) NewID() string {
	id, err := uuid.NewV7()
	if err != nil {
		// fallback: random v4 (never fails in practice)
		return uuid.NewString()
	}
	return id.String()
}
