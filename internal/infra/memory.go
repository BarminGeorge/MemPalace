package infra

import (
	"sync"
	"time"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

type MemoryStore struct {
	mu     sync.Mutex
	rounds map[string]domain.Round
	ttl    time.Duration
	now    func() time.Time
}

func NewMemoryStore(ttl time.Duration) *MemoryStore {
	return &MemoryStore{rounds: map[string]domain.Round{}, ttl: ttl, now: time.Now}
}

func (m *MemoryStore) Save(round domain.Round) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rounds[round.ID] = round
	return nil
}

func (m *MemoryStore) Get(id string) (domain.Round, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	round, ok := m.rounds[id]
	if !ok {
		return domain.Round{}, service.ErrNotFound
	}
	if m.now().Sub(round.CreatedAt) > m.ttl {
		delete(m.rounds, id)
		return domain.Round{}, service.ErrNotFound
	}
	if round.Checked() {
		return domain.Round{}, service.ErrNotFound
	}
	return round, nil
}

func (m *MemoryStore) MarkChecked(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	round, ok := m.rounds[id]
	if !ok || round.Checked() {
		return service.ErrNotFound
	}
	now := m.now()
	round.CheckedAt = &now
	m.rounds[id] = round
	return nil
}
