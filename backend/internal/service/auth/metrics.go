package auth

import "mempalace/internal/domain/identity"

// Metrics receives business events of the auth use-cases. The adapter lives
// in infra; the service only knows this narrow port.
type Metrics interface {
	LoginAttempt(provider identity.Provider, success bool)
}

type noopMetrics struct{}

func (noopMetrics) LoginAttempt(identity.Provider, bool) {}
