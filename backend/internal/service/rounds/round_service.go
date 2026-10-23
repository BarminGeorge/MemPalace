package rounds

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
)

type RoundStore interface {
	Save(ctx context.Context, round game.Round) error
	Get(ctx context.Context, id string) (game.Round, error)
	MarkChecked(ctx context.Context, id string) error
}

type CheckResult struct {
	Success  bool
	Expected []string
	Actual   []string
	Diff     []bool
}

type Service struct {
	store   RoundStore
	rand    game.Rand
	idGen   service.IDGen
	now     func() time.Time
	limits  game.Limits
	ttl     time.Duration
	metrics Metrics
}

func New(store RoundStore, rand game.Rand, idGen service.IDGen, limits game.Limits, ttl time.Duration, metrics ...Metrics) *Service {
	m := Metrics(noopMetrics{})
	if len(metrics) > 0 && metrics[0] != nil {
		m = metrics[0]
	}
	return &Service{store: store, rand: rand, idGen: idGen, now: time.Now, limits: limits.Sanitized(), ttl: ttl, metrics: m}
}

func (s *Service) CreateRound(ctx context.Context, userID string, typ game.Type, length, memSec int) (game.Round, error) {
	if err := s.limits.ValidateRoundParams(typ, length, memSec); err != nil {
		return game.Round{}, service.Invalid(err)
	}
	sequence, err := s.limits.Generate(typ, length, s.rand)
	if err != nil {
		return game.Round{}, fmt.Errorf("generate %s sequence: %w", typ, err)
	}
	round := game.Round{
		ID:          s.idGen.NewID(),
		UserID:      userID,
		Type:        typ,
		Length:      length,
		MemorizeSec: memSec,
		Expected:    sequence,
		CreatedAt:   s.now(),
	}
	if err := s.store.Save(ctx, round); err != nil {
		return game.Round{}, fmt.Errorf("save round %q: %w", round.ID, err)
	}
	s.metrics.RoundCreated(typ)
	return round, nil
}

func (s *Service) CheckRound(ctx context.Context, userID, id string, answer []string) (CheckResult, error) {
	round, err := s.store.Get(ctx, id)
	if errors.Is(err, service.ErrNotFound) {
		return CheckResult{}, service.Unavailable(service.ReasonMissing)
	}
	if err != nil {
		return CheckResult{}, fmt.Errorf("get round %q: %w", id, err)
	}
	if round.UserID != userID {
		return CheckResult{}, service.Unavailable(service.ReasonForeign)
	}
	if round.Checked() {
		return CheckResult{}, service.Unavailable(service.ReasonChecked)
	}
	if s.now().Sub(round.CreatedAt) > s.ttl {
		return CheckResult{}, service.Unavailable(service.ReasonExpired)
	}
	if err := s.limits.ValidateAnswer(round.Type, answer, round.Length); err != nil {
		return CheckResult{}, service.Invalid(err)
	}
	diff := game.Diff(round.Expected, answer)
	result := CheckResult{
		Success:  game.AllEqual(diff),
		Expected: append([]string(nil), round.Expected...),
		Actual:   append([]string(nil), answer...),
		Diff:     diff,
	}
	if err := s.store.MarkChecked(ctx, id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return CheckResult{}, service.Unavailable(service.ReasonChecked)
		}
		return CheckResult{}, fmt.Errorf("mark round %q checked: %w", id, err)
	}
	s.metrics.RoundChecked(round.Type, result.Success,
		s.now().Sub(round.CreatedAt).Seconds(), accuracy(diff))
	return result, nil
}

func accuracy(diff []bool) float64 {
	if len(diff) == 0 {
		return 0
	}
	correct := 0
	for _, mismatch := range diff {
		if !mismatch {
			correct++
		}
	}
	return float64(correct) / float64(len(diff))
}
