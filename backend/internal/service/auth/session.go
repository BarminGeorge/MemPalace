package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type SessionTTL struct {
	TTL      time.Duration
	Sliding  time.Duration
	Absolute time.Duration
}

func DefaultSessionTTL() SessionTTL {
	return SessionTTL{TTL: 7 * 24 * time.Hour, Sliding: 24 * time.Hour, Absolute: 30 * 24 * time.Hour}
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func newRawToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}
