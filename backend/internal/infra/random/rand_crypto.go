package random

import (
	"crypto/rand"
	"encoding/binary"
	"time"

	"github.com/google/uuid"
)

type CryptoRand struct{}

func (CryptoRand) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return int(time.Now().UnixNano() % int64(n))
	}
	return int(binary.LittleEndian.Uint64(buf[:]) % uint64(n)) //nolint:gosec // modulo n keeps the value within int range
}

type UUIDv7Gen struct{}

func (UUIDv7Gen) NewID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}
