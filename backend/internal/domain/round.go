package domain

import "time"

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

func (r Round) Checked() bool { return r.CheckedAt != nil }
