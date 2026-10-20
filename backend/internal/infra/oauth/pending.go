package oauth

import (
	"sync"
	"time"
)

type Pending struct {
	mu   sync.Mutex
	vals map[string]pendingVal
}

type pendingVal struct {
	verifier string
	nonce    string
	exp      time.Time
}

func NewPending() *Pending { return &Pending{vals: map[string]pendingVal{}} }

func (s *Pending) Put(state, verifier, nonce string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gc()
	s.vals[state] = pendingVal{verifier: verifier, nonce: nonce, exp: time.Now().Add(10 * time.Minute)}
}

func (s *Pending) Take(state string) (verifier, nonce string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val, found := s.vals[state]
	if !found {
		return "", "", false
	}
	delete(s.vals, state)
	if time.Now().After(val.exp) {
		return "", "", false
	}
	return val.verifier, val.nonce, true
}

func (s *Pending) gc() {
	now := time.Now()
	for k, v := range s.vals {
		if now.After(v.exp) {
			delete(s.vals, k)
		}
	}
}
