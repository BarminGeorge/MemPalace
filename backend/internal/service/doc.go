// Package service implements the round use-cases CreateRound and CheckRound
// plus login sessions, enforcing ownership, expiry, and single-check
// semantics. It depends on domain plus the standard library only; storage
// arrives through ports, never as SQL, HTTP codes, or HTML.
//
// ErrNotFound covers missing, expired, checked, and foreign rounds alike;
// ErrValidation wraps rule violations, joining the detail after a newline.
// CreateRound treats an empty userID as ErrNotFound. CheckRound enforces
// ownership, expiry, and single use, validates the answer, diffs it
// strictly, marks the round checked exactly once, and returns copies of the
// sequences.
//
// Only verified provider profiles reach AuthService.Login; OAuth code
// exchange lives in infra. Google logins additionally require a verified
// email. Me resolves sha256(raw), renews the session on a sliding window
// capped by the absolute deadline, deletes expired sessions, and reports
// them as unauthorized. Logout is idempotent.
package service
