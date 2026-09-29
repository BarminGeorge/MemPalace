// Package domain holds pure game rules: exercise types, tunable limits,
// sequence generation, and answer checking. It depends on the standard
// library only; randomness arrives as a Rand parameter, and it never
// touches storage, time, or HTTP.
package domain

import "fmt"

// Type is the exercise kind: numbers, colors, or cards.
type Type string

// Supported exercise types.
const (
	TypeNumbers Type = "numbers"
	TypeColors  Type = "colors"
	TypeCards   Type = "cards"
)

// Validate reports whether t is a supported exercise type.
func (t Type) Validate() error {
	switch t {
	case TypeNumbers, TypeColors, TypeCards:
		return nil
	default:
		return fmt.Errorf("type must be numbers|colors|cards")
	}
}
