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

func ValidateLength(length int) error {
	if length < 3 || length > 15 {
		return fmt.Errorf("length must be 3..15")
	}
	return nil
}

func ValidateMemorizeSec(sec int) error {
	if sec < 3 || sec > 120 {
		return fmt.Errorf("memorize_sec must be 3..120")
	}
	return nil
}

func ValidateRoundParams(typ Type, length, memSec int) error {
	if err := typ.Validate(); err != nil {
		return err
	}
	if err := ValidateLength(length); err != nil {
		return err
	}
	return ValidateMemorizeSec(memSec)
}
