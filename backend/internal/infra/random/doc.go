// Package random adapts crypto randomness to the domain.Rand and service
// IDGen ports. CryptoRand falls back to time-based values if crypto/rand
// fails, and UUIDv7Gen falls back to UUIDv4 if UUIDv7 creation fails.
package random
