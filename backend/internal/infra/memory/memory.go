package memory

import (
	"sync"
	"time"

	"mempalace/internal/domain/game"
	"mempalace/internal/domain/identity"
)

type MemoryStore struct {
	mu       sync.Mutex
	rounds   map[string]game.Round
	users    map[string]identity.User
	bySub    map[string]string
	sessions map[string]identity.Session
	ttl      time.Duration
	now      func() time.Time
}

func NewMemoryStore(ttl time.Duration) *MemoryStore {
	return &MemoryStore{
		rounds: map[string]game.Round{}, users: map[string]identity.User{},
		bySub: map[string]string{}, sessions: map[string]identity.Session{},
		ttl: ttl, now: time.Now,
	}
}
