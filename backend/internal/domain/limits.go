package domain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Limits holds the tunable game rules. Everything that may change without
// recompiling (ranges, palette, deck, numbers domain) lives here and is
// populated from environment in infra.Load. Use DefaultLimits in tests.
type Limits struct {
	MinLength      int
	MaxLength      int
	MinMemorizeSec int
	MaxMemorizeSec int

	DefaultType        Type
	DefaultLength      int
	DefaultMemorizeSec int

	// NumbersDomain is the exclusive upper bound: values are 0..NumbersDomain-1.
	NumbersDomain int
	Palette       []string
	CardRanks     []string
	CardSuits     []string
}

// DefaultLimits returns the built-in limits used when no config file or env
// overrides exist; tests use it directly.
func DefaultLimits() Limits {
	return Limits{
		MinLength:          3,
		MaxLength:          15,
		MinMemorizeSec:     3,
		MaxMemorizeSec:     120,
		DefaultType:        TypeNumbers,
		DefaultLength:      5,
		DefaultMemorizeSec: 10,
		NumbersDomain:      100,
		Palette:            []string{"red", "blue", "green", "yellow", "purple", "orange"},
		CardRanks:          []string{"2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"},
		CardSuits:          []string{"S", "H", "D", "C"},
	}
}

// Sanitized returns a copy with invalid values replaced by defaults,
// so a bad env var can never break validation or generation.
func (l Limits) Sanitized() Limits {
	def := DefaultLimits()
	l.MinLength, l.MaxLength = sanitizeRange(l.MinLength, l.MaxLength, def.MinLength, def.MaxLength)
	l.MinMemorizeSec, l.MaxMemorizeSec = sanitizeRange(l.MinMemorizeSec, l.MaxMemorizeSec, def.MinMemorizeSec, def.MaxMemorizeSec)
	if err := l.DefaultType.Validate(); err != nil {
		l.DefaultType = def.DefaultType
	}
	l.DefaultLength = sanitizeDefault(l.DefaultLength, def.DefaultLength, l.MinLength, l.MaxLength)
	l.DefaultMemorizeSec = sanitizeDefault(l.DefaultMemorizeSec, def.DefaultMemorizeSec, l.MinMemorizeSec, l.MaxMemorizeSec)
	if l.NumbersDomain < 2 {
		l.NumbersDomain = def.NumbersDomain
	}
	if len(l.Palette) == 0 {
		l.Palette = def.Palette
	}
	if len(l.CardRanks) == 0 {
		l.CardRanks = def.CardRanks
	}
	if len(l.CardSuits) == 0 {
		l.CardSuits = def.CardSuits
	}
	return l
}

// sanitizeRange repairs a min..max pair with defaults: a min below 1 falls
// back to defMin, a max below min falls back to defMax (and min to defMin
// if still inverted), so the result is always a usable range.
func sanitizeRange(min, max, defMin, defMax int) (int, int) {
	if min < 1 {
		min = defMin
	}
	if max < min {
		max = defMax
		if max < min {
			min = defMin
		}
	}
	return min, max
}

// sanitizeDefault replaces a zero default with fallback and clamps it into
// the sanitized range.
func sanitizeDefault(value, fallback, lo, hi int) int {
	if value == 0 {
		value = fallback
	}
	return clamp(value, lo, hi)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// DeckSize is the number of distinct cards (ranks × suits).
func (l Limits) DeckSize() int { return len(l.CardRanks) * len(l.CardSuits) }

// NumbersDigits is how many decimal digits a numbers answer item can hold.
func (l Limits) NumbersDigits() int { return len(strconv.Itoa(l.NumbersDomain - 1)) }

// NumbersMax is the largest generatable/accepted numbers value.
func (l Limits) NumbersMax() int { return l.NumbersDomain - 1 }

// ValidateLength reports whether length fits the configured range.
func (l Limits) ValidateLength(length int) error {
	if length < l.MinLength || length > l.MaxLength {
		return fmt.Errorf("length must be %d..%d", l.MinLength, l.MaxLength)
	}
	return nil
}

// ValidateMemorizeSec reports whether sec fits the configured range.
func (l Limits) ValidateMemorizeSec(sec int) error {
	if sec < l.MinMemorizeSec || sec > l.MaxMemorizeSec {
		return fmt.Errorf("memorize_sec must be %d..%d", l.MinMemorizeSec, l.MaxMemorizeSec)
	}
	return nil
}

// ValidateRoundParams validates a full create-round request: type, length,
// and memorize seconds.
func (l Limits) ValidateRoundParams(typ Type, length, memSec int) error {
	if err := typ.Validate(); err != nil {
		return err
	}
	if err := l.ValidateLength(length); err != nil {
		return err
	}
	return l.ValidateMemorizeSec(memSec)
}

func (l Limits) paletteSet() map[string]bool {
	set := make(map[string]bool, len(l.Palette))
	for _, c := range l.Palette {
		set[c] = true
	}
	return set
}

// cardPattern matches rank+suit codes built from the configured deck;
// rank and suit literals are quoted so none reads as a regexp operator.
func (l Limits) cardPattern() *regexp.Regexp {
	ranks := make([]string, len(l.CardRanks))
	for i, r := range l.CardRanks {
		ranks[i] = regexp.QuoteMeta(r)
	}
	suits := make([]string, len(l.CardSuits))
	for i, s := range l.CardSuits {
		suits[i] = regexp.QuoteMeta(s)
	}
	return regexp.MustCompile(`^(` + strings.Join(ranks, "|") + `)(` + strings.Join(suits, "|") + `)$`)
}
