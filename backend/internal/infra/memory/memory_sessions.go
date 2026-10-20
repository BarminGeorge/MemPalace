package memory

import (
	"time"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

func (m *MemoryStore) CreateSession(sess identity.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[sess.TokenHash] = sess
	return nil
}

func (m *MemoryStore) TouchSession(tokenHash string, expiresAt time.Time) error {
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

func (m *MemoryStore) GetSession(tokenHash string) (identity.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sess, ok := m.sessions[tokenHash]
	if !ok {
		return identity.Session{}, service.ErrNotFound
	}
	return sess, nil
}

func (m *MemoryStore) DeleteSession(tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tokenHash)
	return nil
}

func (m *MemoryStore) DeleteExpiredSessions(now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for hash, sess := range m.sessions {
		if sess.Expired(now) {
			delete(m.sessions, hash)
		}
	}
	return nil
}
