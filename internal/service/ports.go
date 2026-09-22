package service

import "mempalace/internal/domain"

type RoundStore interface {
	Save(round domain.Round) error
	Get(id string) (domain.Round, error)
	MarkChecked(id string) error
}

type IDGen interface {
	NewID() string
}
