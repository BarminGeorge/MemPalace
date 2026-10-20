package memory

import (
	"context"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

func subKey(provider identity.Provider, sub string) string {
	return string(provider) + "|" + sub
}

func (m *MemoryStore) Upsert(ctx context.Context, user identity.User) (identity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.bySub[subKey(user.Provider, user.ProviderSub)]; ok {
		existing := m.users[id]
		existing.Email = user.Email
		existing.Name = user.Name
		existing.AvatarURL = user.AvatarURL
		existing.LastLoginAt = user.LastLoginAt
		m.users[id] = existing
		return existing, nil
	}
	m.users[user.ID] = user
	m.bySub[subKey(user.Provider, user.ProviderSub)] = user.ID
	return user, nil
}

func (m *MemoryStore) GetByID(ctx context.Context, id string) (identity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[id]
	if !ok {
		return identity.User{}, service.ErrNotFound
	}
	return user, nil
}
