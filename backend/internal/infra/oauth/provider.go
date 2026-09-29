// Package oauth logs users in through Google OIDC and GitHub OAuth2 with
// PKCE S256, state, and nonce, then normalizes verified profiles for
// service.Login. A nil provider entry means that upstream is disabled.
package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"sync"
	"time"

	"mempalace/internal/service"
)

// Providers holds enabled upstream IdPs. A nil entry means that upstream
// is disabled.
type Providers struct {
	Google *Google
	GitHub *GitHub
	Pending *Pending
}

// Enabled reports whether the named provider is configured.
func (p *Providers) Enabled(name string) bool {
	switch name {
	case "google":
		return p.Google != nil
	case "github":
		return p.GitHub != nil
	default:
		return false
	}
}

// Names lists the configured providers.
func (p *Providers) Names() []string {
	var out []string
	if p.Google != nil {
		out = append(out, "google")
	}
	if p.GitHub != nil {
		out = append(out, "github")
	}
	return out
}

// Exchange verifies code and returns a normalized profile for service.Login.
func (p *Providers) Exchange(ctx context.Context, provider, code, verifier, nonce string) (service.OAuthProfile, error) {
	switch provider {
	case "google":
		if p.Google == nil {
			return service.OAuthProfile{}, service.ErrAuthFailed
		}
		return p.Google.Exchange(ctx, code, verifier, nonce)
	case "github":
		if p.GitHub == nil {
			return service.OAuthProfile{}, service.ErrAuthFailed
		}
		return p.GitHub.Exchange(ctx, code, verifier)
	default:
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
}

// AuthURL builds the provider login URL for an in-flight flow.
func (p *Providers) AuthURL(provider, state, verifier, nonce string) (string, error) {
	switch provider {
	case "google":
		if p.Google == nil {
			return "", service.ErrAuthFailed
		}
		return p.Google.AuthURL(state, verifier, nonce), nil
	case "github":
		if p.GitHub == nil {
			return "", service.ErrAuthFailed
		}
		return p.GitHub.AuthURL(state, verifier), nil
	default:
		return "", service.ErrAuthFailed
	}
}

// Pending is a server-side single-use store for state->verifier+nonce
// (replay protection, 10 min TTL).
// ponytail: in-memory, single replica only; sticky routing or a shared
// store if replicas ever serve OAuth callbacks.
type Pending struct {
	mu   sync.Mutex
	vals map[string]pendingVal
}

type pendingVal struct {
	verifier string
	nonce    string
	exp      time.Time
}

// NewPending returns an empty single-use store.
func NewPending() *Pending { return &Pending{vals: map[string]pendingVal{}} }

// Put stores verifier and nonce under state for 10 minutes.
func (s *Pending) Put(state, verifier, nonce string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gc()
	s.vals[state] = pendingVal{verifier: verifier, nonce: nonce, exp: time.Now().Add(10 * time.Minute)}
}

// Take consumes state exactly once, rejecting unknown or expired entries.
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

// NewState returns a random state token.
func NewState() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

// NewVerifier returns a random PKCE verifier.
func NewVerifier() (string, error) {
	var buf [48]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

// Challenge returns base64url(sha256(verifier)) for PKCE S256.
func Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
