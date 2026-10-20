// Package rounds implements the round use-cases CreateRound and CheckRound,
// enforcing ownership, expiry, and single-check semantics. Storage arrives
// through the RoundStore port.
//
// The store is policy-free: Get returns a row or ErrNotFound for a missing
// one, and MarkChecked reports ErrNotFound when no row was updated. The
// service owns the TTL passed to New, so it alone decides whether a round is
// foreign, expired, or already checked. Each rejected use-case wraps
// ErrNotFound in Unavailable with a reason (missing, expired, checked,
// foreign); the API still answers one 404. Both use-cases require an
// authenticated userID; the session middleware is what guarantees it.
// CreateRound validates against runtime Limits (including card-deck capacity)
// before generating; after validation a generator failure is internal, not a
// 400. CheckRound validates the answer, diffs it strictly, marks the round
// checked exactly once, and returns copies of the sequences.
//
// Any other store failure is wrapped with context and returned untouched so
// the API layer logs it and answers 500 rather than pretending the round
// vanished.
package rounds
