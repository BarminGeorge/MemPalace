package infra

import (
	"sync"
	"time"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

// MemoryStore is the in-memory adapter for local dev (DATABASE_URL empty).
// It implements service.RoundStore, service.UserStore and service.SessionStore.
type MemoryStore struct {
	mu       sync.Mutex
	rounds   map[string]domain.Round
	users    map[string]domain.User
	bySub    map[string]string // provider|sub -> user id
	sessions map[string]domain.Session
	ttl      time.Duration
	now      func() time.Time
}

// NewMemoryStore returns an empty store with the given round TTL.
func NewMemoryStore(ttl time.Duration) *MemoryStore {
	return &MemoryStore{
		rounds: map[string]domain.Round{}, users: map[string]domain.User{},
		bySub: map[string]string{}, sessions: map[string]domain.Session{},
		ttl: ttl, now: time.Now,
	}
}

// Save stores the round in memory.
func (m *MemoryStore) Save(round domain.Round) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rounds[round.ID] = round
	return nil
}

// Get loads a round unless it is missing, expired, or already checked.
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

// MarkChecked marks a round checked exactly once.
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

func subKey(provider domain.Provider, sub string) string {
	return string(provider) + "|" + sub
}

// Upsert inserts the user or refreshes profile fields on re-login.
func (m *MemoryStore) Upsert(user domain.User) (domain.User, error) {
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

// GetByID loads a user or returns service.ErrNotFound.
func (m *MemoryStore) GetByID(id string) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[id]
	if !ok {
		return domain.User{}, service.ErrNotFound
	}
	return user, nil
}

// CreateSession stores a new session.
func (m *MemoryStore) CreateSession(sess domain.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[sess.TokenHash] = sess
	return nil
}

// TouchSession extends the session expiry.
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

// GetSession loads a session or returns service.ErrNotFound.
func (m *MemoryStore) GetSession(tokenHash string) (domain.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sess, ok := m.sessions[tokenHash]
	if !ok {
		return domain.Session{}, service.ErrNotFound
	}
	return sess, nil
}

// DeleteSession removes a session idempotently.
func (m *MemoryStore) DeleteSession(tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tokenHash)
	return nil
}

// DeleteExpiredSessions purges sessions past either deadline.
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
