package domain

import "fmt"

type Type string

const (
	TypeNumbers Type = "numbers"
	TypeColors  Type = "colors"
	TypeCards   Type = "cards"
)

func (t Type) Validate() error {
	switch t {
	case TypeNumbers, TypeColors, TypeCards:
		return nil
	default:
		return fmt.Errorf("type must be numbers|colors|cards")
	}
}
