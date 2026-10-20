package rounds

import (
	"errors"
	"time"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
)

type RoundStore interface {
	Save(round game.Round) error
	Get(id string) (game.Round, error)
	MarkChecked(id string) error
}

type CheckResult struct {
	Success  bool
	Expected []string
	Actual   []string
	Diff     []bool
}

type Service struct {
	store  RoundStore
	rand   game.Rand
	idGen  service.IDGen
	now    func() time.Time
	limits game.Limits
}

func New(store RoundStore, rand game.Rand, idGen service.IDGen, limits game.Limits) *Service {
	return &Service{store: store, rand: rand, idGen: idGen, now: time.Now, limits: limits.Sanitized()}
}

func (s *Service) CreateRound(userID string, typ game.Type, length, memSec int) (game.Round, error) {
	if userID == "" {
		return game.Round{}, service.ErrNotFound
	}
	if err := s.limits.ValidateRoundParams(typ, length, memSec); err != nil {
		return game.Round{}, errors.Join(service.ErrValidation, err)
	}
	sequence, err := s.limits.Generate(typ, length, s.rand)
	if err != nil {
		return game.Round{}, errors.Join(service.ErrValidation, err)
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
	if err := s.store.Save(round); err != nil {
		return game.Round{}, err
	}
	return round, nil
}

func (s *Service) CheckRound(userID, id string, answer []string) (CheckResult, error) {
	round, err := s.store.Get(id)
	if err != nil {
		return CheckResult{}, service.ErrNotFound
	}
	if userID == "" || round.UserID != userID {
		return CheckResult{}, service.ErrNotFound
	}
	if round.Checked() {
		return CheckResult{}, service.ErrNotFound
	}
	if err := s.limits.ValidateAnswer(round.Type, answer, round.Length); err != nil {
		return CheckResult{}, errors.Join(service.ErrValidation, err)
	}
	diff := game.Diff(round.Expected, answer)
	result := CheckResult{
		Success:  game.AllEqual(diff),
		Expected: append([]string(nil), round.Expected...),
		Actual:   append([]string(nil), answer...),
		Diff:     diff,
	}
	if err := s.store.MarkChecked(id); err != nil {
		return CheckResult{}, service.ErrNotFound
	}
	return result, nil
}
