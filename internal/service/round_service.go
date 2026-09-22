package service

import (
	"errors"
	"time"

	"mempalace/internal/domain"
)

// Sentinel errors mapped to HTTP codes in api layer.
var (
	ErrNotFound   = errors.New("round not found or expired")
	ErrValidation = errors.New("validation error")
)

// CheckResult is the service-level check output.
type CheckResult struct {
	Success  bool
	Expected []string
	Actual   []string
	Diff     []bool
}

// Service orchestrates Create/Check use-cases.
type Service struct {
	store RoundStore
	rand  Rand
	ids   IDGen
	now   func() time.Time
}

// New wires the service.
func New(store RoundStore, r Rand, ids IDGen) *Service {
	return &Service{store: store, rand: r, ids: ids, now: time.Now}
}

type randAdapter struct{ r Rand }

func (a randAdapter) Intn(n int) int { return a.r.Intn(n) }

// CreateRound validates, generates, persists.
func (s *Service) CreateRound(t domain.Type, length, memSec int) (domain.Round, error) {
	if err := domain.ValidateRoundParams(t, length, memSec); err != nil {
		return domain.Round{}, errors.Join(ErrValidation, err)
	}
	seq, err := domain.Generate(t, length, randAdapter{s.rand})
	if err != nil {
		return domain.Round{}, errors.Join(ErrValidation, err)
	}
	r := domain.Round{
		ID:          s.ids.NewID(),
		Type:        t,
		Length:      length,
		MemorizeSec: memSec,
		Expected:    seq,
		CreatedAt:   s.now(),
	}
	if err := s.store.Save(r); err != nil {
		return domain.Round{}, err
	}
	return r, nil
}

// CheckRound enforces single-check + strict diff.
func (s *Service) CheckRound(id string, answer []string) (CheckResult, error) {
	r, err := s.store.Get(id)
	if err != nil {
		return CheckResult{}, ErrNotFound
	}
	if r.Checked() {
		return CheckResult{}, ErrNotFound
	}
	if err := domain.ValidateAnswer(r.Type, answer, r.Length); err != nil {
		return CheckResult{}, errors.Join(ErrValidation, err)
	}
	diff := domain.Diff(r.Expected, answer)
	res := CheckResult{
		Success:  domain.AllEqual(diff),
		Expected: append([]string(nil), r.Expected...),
		Actual:   append([]string(nil), answer...),
		Diff:     diff,
	}
	if err := s.store.MarkChecked(id); err != nil {
		return CheckResult{}, ErrNotFound
	}
	return res, nil
}
