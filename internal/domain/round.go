package domain

import (
	"time"
)

// Round is the persisted round entity.
type Round struct {
	ID          string
	Type        Type
	Length      int
	MemorizeSec int
	Expected    []string
	CreatedAt   time.Time
	CheckedAt   *time.Time
}

// Checked reports whether the round was already checked.
func (r Round) Checked() bool { return r.CheckedAt != nil }
