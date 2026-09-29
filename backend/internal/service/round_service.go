// Package service implements the round use-cases CreateRound and CheckRound
// plus login sessions, enforcing ownership, expiry, and single-check
// semantics. It depends on domain plus the standard library only; storage
// arrives through ports, never as SQL, HTTP codes, or HTML.
package service

import (
	"errors"
	"time"

	"mempalace/internal/domain"
)

// Round errors: ErrNotFound covers missing, expired, checked, and foreign
// rounds alike; ErrValidation wraps rule violations with detail.
var (
	ErrNotFound   = errors.New("round not found or expired")
	ErrValidation = errors.New("validation error")
)

// CheckResult is the outcome of one CheckRound call: strict success plus
// the expected answer, the given answer, and the per-position diff.
type CheckResult struct {
	Success  bool
	Expected []string
	Actual   []string
	Diff     []bool
}

// Service implements the round use-cases against a RoundStore, enforcing
// ownership, expiry, and single-check semantics on every call.
type Service struct {
	store  RoundStore
	rand   domain.Rand
	idGen  IDGen
	now    func() time.Time
	limits domain.Limits
}

// New wires a Service; limits are sanitized so bad config can never break
// later validation or generation.
func New(store RoundStore, rand domain.Rand, idGen IDGen, limits domain.Limits) *Service {
	return &Service{store: store, rand: rand, idGen: idGen, now: time.Now, limits: limits.Sanitized()}
}

// CreateRound validates params against limits, generates the sequence,
// persists the round, and returns it. An empty userID is ErrNotFound.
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

// CheckRound enforces ownership, expiry, and single use, diffs the answer
// strictly, marks the round checked, and returns the result.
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
