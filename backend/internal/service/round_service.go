package service

import (
	"errors"
	"time"

	"mempalace/internal/domain"
)

var (
	ErrNotFound   = errors.New("round not found or expired")
	ErrValidation = errors.New("validation error")
)

type CheckResult struct {
	Success  bool
	Expected []string
	Actual   []string
	Diff     []bool
}

type Service struct {
	store  RoundStore
	rand   domain.Rand
	idGen  IDGen
	now    func() time.Time
	limits domain.Limits
}

func New(store RoundStore, rand domain.Rand, idGen IDGen, limits domain.Limits) *Service {
	return &Service{store: store, rand: rand, idGen: idGen, now: time.Now, limits: limits.Sanitized()}
}

func (s *Service) CreateRound(userID string, typ domain.Type, length, memSec int) (domain.Round, error) {
	if userID == "" {
		return domain.Round{}, ErrNotFound
	}
	if err := s.limits.ValidateRoundParams(typ, length, memSec); err != nil {
		return domain.Round{}, errors.Join(ErrValidation, err)
	}
	sequence, err := s.limits.Generate(typ, length, s.rand)
	if err != nil {
		return domain.Round{}, errors.Join(ErrValidation, err)
	}
	round := domain.Round{
		ID:          s.idGen.NewID(),
		UserID:      userID,
		Type:        typ,
		Length:      length,
		MemorizeSec: memSec,
		Expected:    sequence,
		CreatedAt:   s.now(),
	}
	if err := s.store.Save(round); err != nil {
		return domain.Round{}, err
	}
	return round, nil
}

func (s *Service) CheckRound(userID, id string, answer []string) (CheckResult, error) {
	round, err := s.store.Get(id)
	if err != nil {
		return CheckResult{}, ErrNotFound
	}
	if userID == "" || round.UserID != userID {
		return CheckResult{}, ErrNotFound
	}
	if round.Checked() {
		return CheckResult{}, ErrNotFound
	}
	if err := s.limits.ValidateAnswer(round.Type, answer, round.Length); err != nil {
		return CheckResult{}, errors.Join(ErrValidation, err)
	}
	diff := domain.Diff(round.Expected, answer)
	result := CheckResult{
		Success:  domain.AllEqual(diff),
		Expected: append([]string(nil), round.Expected...),
		Actual:   append([]string(nil), answer...),
		Diff:     diff,
	}
	if err := s.store.MarkChecked(id); err != nil {
		return CheckResult{}, ErrNotFound
	}
	return result, nil
}
