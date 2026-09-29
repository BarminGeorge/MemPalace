// Package domain holds pure game rules: exercise types, tunable limits,
// sequence generation, and answer checking. It depends on the standard
// library only; randomness arrives as a Rand parameter, and it never
// touches storage, time, or HTTP.
package domain

import (
	"fmt"
	"slices"
	"strings"
)

// Type is the exercise kind: numbers, colors, or cards.
type Type string

// Supported exercise types.
const (
	TypeNumbers Type = "numbers"
	TypeColors  Type = "colors"
	TypeCards   Type = "cards"
)

// supportedTypes is the canonical list in stable API order; Validate and
// error text both derive from it so they can never disagree.
var supportedTypes = []Type{TypeNumbers, TypeColors, TypeCards}

// typeNames joins supported types for errors: "numbers|colors|cards".
func typeNames() string {
	names := make([]string, len(supportedTypes))
	for i, t := range supportedTypes {
		names[i] = string(t)
	}
	return strings.Join(names, "|")
}

// Validate reports whether t is a supported exercise type.
func (t Type) Validate() error {
	if slices.Contains(supportedTypes, t) {
		return nil
	}
	return fmt.Errorf("type must be %s", typeNames())
}
