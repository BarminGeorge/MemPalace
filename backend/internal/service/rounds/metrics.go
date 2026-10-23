package rounds

import "mempalace/internal/domain/game"

// Metrics receives business events of the rounds use-cases. The adapter lives
// in infra; the service only knows this narrow port.
type Metrics interface {
	RoundCreated(typ game.Type)
	RoundChecked(typ game.Type, success bool, seconds, accuracy float64)
}

type noopMetrics struct{}

func (noopMetrics) RoundCreated(game.Type) {}

func (noopMetrics) RoundChecked(game.Type, bool, float64, float64) {}
