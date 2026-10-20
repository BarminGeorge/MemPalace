package memory

import (
	"context"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
)

func (m *MemoryStore) Save(ctx context.Context, round game.Round) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rounds[round.ID] = round
	return nil
}

func (m *MemoryStore) Get(ctx context.Context, id string) (game.Round, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	round, ok := m.rounds[id]
	if !ok {
		return game.Round{}, service.ErrNotFound
	}
	return round, nil
}

func (m *MemoryStore) MarkChecked(ctx context.Context, id string) error {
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
