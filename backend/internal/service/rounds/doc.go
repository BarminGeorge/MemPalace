// Package rounds implements the round use-cases CreateRound and CheckRound,
// enforcing ownership, expiry, and single-check semantics. Storage arrives
// through the RoundStore port.
//
// ErrNotFound covers missing, expired, checked, and foreign rounds alike;
// ErrValidation wraps rule violations. CreateRound treats an empty userID as
// ErrNotFound. CheckRound enforces ownership, expiry, and single use,
// validates the answer, diffs it strictly, marks the round checked exactly
// once, and returns copies of the sequences.
package rounds
