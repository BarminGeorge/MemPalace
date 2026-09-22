package infra

import (
	"sync"
	"time"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

// MemoryStore is an in-process RoundStore with TTL (fallback when no DATABASE_URL).
type MemoryStore struct {
	mu     sync.Mutex
	rounds map[string]domain.Round
	ttl    time.Duration
	now    func() time.Time
}

// NewMemoryStore creates the fallback store.
func NewMemoryStore(ttl time.Duration) *MemoryStore {
	return &MemoryStore{rounds: map[string]domain.Round{}, ttl: ttl, now: time.Now}
}

func (m *MemoryStore) Save(r domain.Round) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rounds[r.ID] = r
	return nil
}

func (m *MemoryStore) Get(id string) (domain.Round, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rounds[id]
	if !ok {
		return domain.Round{}, service.ErrNotFound
	}
	if m.now().Sub(r.CreatedAt) > m.ttl {
		delete(m.rounds, id)
		return domain.Round{}, service.ErrNotFound
	}
	if r.Checked() {
		return domain.Round{}, service.ErrNotFound
	}
	return r, nil
}

func (m *MemoryStore) MarkChecked(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rounds[id]
	if !ok || r.Checked() {
		return service.ErrNotFound
	}
	now := m.now()
	r.CheckedAt = &now
	m.rounds[id] = r
	return nil
}
