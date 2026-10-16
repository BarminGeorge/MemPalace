package domain

import (
	"fmt"
	"slices"
	"strings"
)

type Type string

const (
	TypeNumbers Type = "numbers"
	TypeColors  Type = "colors"
	TypeCards   Type = "cards"
)

var supportedTypes = []Type{TypeNumbers, TypeColors, TypeCards}

func typeNames() string {
	names := make([]string, len(supportedTypes))
	for i, t := range supportedTypes {
		names[i] = string(t)
	}
	return strings.Join(names, "|")
}

func (t Type) Validate() error {
	if slices.Contains(supportedTypes, t) {
		return nil
	}
	return fmt.Errorf("type must be %s", typeNames())
}
