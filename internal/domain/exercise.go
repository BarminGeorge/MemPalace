package domain

import "fmt"

// Type is the exercise type.
type Type string

const (
	TypeNumbers Type = "numbers"
	TypeColors  Type = "colors"
	TypeCards   Type = "cards"
)

// Validate checks the type enum.
func (t Type) Validate() error {
	switch t {
	case TypeNumbers, TypeColors, TypeCards:
		return nil
	default:
		return fmt.Errorf("type must be numbers|colors|cards")
	}
}

// ValidateLength checks length 3..15.
func ValidateLength(n int) error {
	if n < 3 || n > 15 {
		return fmt.Errorf("length must be 3..15")
	}
	return nil
}

// ValidateMemorizeSec checks memorize_sec 3..120.
func ValidateMemorizeSec(sec int) error {
	if sec < 3 || sec > 120 {
		return fmt.Errorf("memorize_sec must be 3..120")
	}
	return nil
}

// ValidateRoundParams validates the full create payload.
func ValidateRoundParams(t Type, length, memSec int) error {
	if err := t.Validate(); err != nil {
		return err
	}
	if err := ValidateLength(length); err != nil {
		return err
	}
	if err := ValidateMemorizeSec(memSec); err != nil {
		return err
	}
	return nil
}
