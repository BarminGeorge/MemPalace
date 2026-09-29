package infra

import (
	"crypto/rand"
	"encoding/binary"
	"time"

	"github.com/google/uuid"
)

// CryptoRand implements domain.Rand from crypto/rand, falling back to
// nanotime when entropy is unavailable.
type CryptoRand struct{}

// Intn returns a value in [0, n); non-positive n yields 0.
func (CryptoRand) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return int(time.Now().UnixNano() % int64(n))
	}
	return int(binary.LittleEndian.Uint64(buf[:]) % uint64(n))
}

// UUIDv7Gen mints time-ordered UUIDv7 identifiers, falling back to UUIDv4.
type UUIDv7Gen struct{}

// NewID returns a new identifier string.
func (UUIDv7Gen) NewID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}
