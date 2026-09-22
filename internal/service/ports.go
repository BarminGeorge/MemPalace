package service

import "mempalace/internal/domain"

// RoundStore is the persistence port.
type RoundStore interface {
	Save(r domain.Round) error
	Get(id string) (domain.Round, error)
	MarkChecked(id string) error
}

// IDGen generates round IDs (UUIDv7 in prod).
type IDGen interface {
	NewID() string
}

// Rand is the randomness port.
type Rand interface {
	Intn(n int) int
}
