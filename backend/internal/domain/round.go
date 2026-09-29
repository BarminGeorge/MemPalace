package domain

import "time"

// Round is one memorization attempt: the generated Expected sequence plus
// lifecycle timestamps. A round is single-use; the first check marks it
// checked and hides it from later reads.
type Round struct {
	ID          string
	UserID      string
	Type        Type
	Length      int
	MemorizeSec int
	Expected    []string
	CreatedAt   time.Time
	CheckedAt   *time.Time
}

// Checked reports whether the round was already checked.
func (r Round) Checked() bool { return r.CheckedAt != nil }
