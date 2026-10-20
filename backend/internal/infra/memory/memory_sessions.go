package memory

import (
	"context"
	"time"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

func (m *MemoryStore) CreateSession(ctx context.Context, sess identity.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[sess.TokenHash] = sess
	return nil
}

func (m *MemoryStore) TouchSession(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	sess, ok := m.sessions[tokenHash]
	if !ok {
		return service.ErrNotFound
	}
	sess.ExpiresAt = expiresAt
	m.sessions[tokenHash] = sess
	return nil
}

func (m *MemoryStore) GetSession(ctx context.Context, tokenHash string) (identity.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sess, ok := m.sessions[tokenHash]
	if !ok {
		return identity.Session{}, service.ErrNotFound
	}
	return sess, nil
}

func (m *MemoryStore) DeleteSession(ctx context.Context, tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tokenHash)
	return nil
}

func (m *MemoryStore) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for hash, sess := range m.sessions {
		if sess.Expired(now) {
			delete(m.sessions, hash)
		}
	}
	return nil
}
