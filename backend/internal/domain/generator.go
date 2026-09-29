package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// Rand abstracts sequence randomness so generation stays pure and testable.
type Rand interface {
	Intn(n int) int
}

// Generate builds a random sequence for the exercise type within the limits.
func (l Limits) Generate(typ Type, length int, rand Rand) ([]string, error) {
	if err := typ.Validate(); err != nil {
		return nil, err
	}
	if err := l.ValidateLength(length); err != nil {
		return nil, err
	}
	switch typ {
	case TypeNumbers:
		return l.generateNumbers(length, rand), nil
	case TypeColors:
		return l.generateColors(length, rand), nil
	case TypeCards:
		return l.generateCards(length, rand)
	default:
		return nil, fmt.Errorf("type must be %s", typeNames())
	}
}

// generateNumbers builds length values in 0..NumbersDomain-1; repeats ok.
func (l Limits) generateNumbers(length int, rand Rand) []string {
	out := make([]string, length)
	for i := range out {
		out[i] = strconv.Itoa(rand.Intn(l.NumbersDomain))
	}
	return out
}

// generateColors picks length entries from the palette; repeats ok.
func (l Limits) generateColors(length int, rand Rand) []string {
	out := make([]string, length)
	for i := range out {
		out[i] = l.Palette[rand.Intn(len(l.Palette))]
	}
	return out
}

// generateCards shuffles a full deck (Fisher-Yates) and deals length cards.
func (l Limits) generateCards(length int, rand Rand) ([]string, error) {
	if length > l.DeckSize() {
		return nil, fmt.Errorf("length exceeds %d-card deck", l.DeckSize())
	}
	deck := l.FullDeck()
	for i := len(deck) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
	return deck[:length], nil
}

// FullDeck returns every rank+suit combination in a stable order.
func (l Limits) FullDeck() []string {
	deck := make([]string, 0, l.DeckSize())
	for _, suit := range l.CardSuits {
		for _, rank := range l.CardRanks {
			deck = append(deck, rank+suit)
		}
	}
	return deck
}

// Diff compares expected against actual position by position; true marks a
// mismatch. A short actual counts its missing tail positions as mismatches.
func Diff(expected, actual []string) []bool {
	diff := make([]bool, len(expected))
	for i := range expected {
		diff[i] = i >= len(actual) || expected[i] != actual[i]
	}
	return diff
}

// AllEqual reports whether diff contains no mismatches.
func AllEqual(diff []bool) bool {
	for _, mismatch := range diff {
		if mismatch {
			return false
		}
	}
	return true
}

// ValidateAnswer checks that answer holds wantLen items valid for typ:
// numbers in range, colors from the palette, cards well-formed and unique.
func (l Limits) ValidateAnswer(typ Type, answer []string, wantLen int) error {
	if err := typ.Validate(); err != nil {
		return err
	}
	if len(answer) != wantLen {
		return fmt.Errorf("answer length must be %d", wantLen)
	}
	switch typ {
	case TypeNumbers:
		return l.validateNumbersAnswer(answer)
	case TypeColors:
		return l.validateColorsAnswer(answer)
	case TypeCards:
		return l.validateCardsAnswer(answer)
	default:
		return fmt.Errorf("type must be %s", typeNames())
	}
}

// validateNumbersAnswer reports whether every item is in 0..NumbersDomain-1.
func (l Limits) validateNumbersAnswer(answer []string) error {
	for _, item := range answer {
		n, err := strconv.Atoi(item)
		if err != nil || n < 0 || n >= l.NumbersDomain {
			return fmt.Errorf("numbers answer must be 0..%d", l.NumbersMax())
		}
	}
	return nil
}

// validateColorsAnswer reports whether every item comes from the palette.
func (l Limits) validateColorsAnswer(answer []string) error {
	set := l.paletteSet()
	for _, item := range answer {
		if !set[item] {
			return fmt.Errorf("colors answer must be from %s", joinList(l.Palette))
		}
	}
	return nil
}

// validateCardsAnswer reports whether every item is a well-formed deck code
// with no duplicates.
func (l Limits) validateCardsAnswer(answer []string) error {
	pattern := l.cardPattern()
	seen := make(map[string]bool, len(answer))
	for _, item := range answer {
		if !pattern.MatchString(item) {
			return fmt.Errorf("cards answer must be rank %s + suit %s",
				joinList(l.CardRanks), joinList(l.CardSuits))
		}
		if seen[item] {
			return fmt.Errorf("cards answer must not contain duplicates")
		}
		seen[item] = true
	}
	return nil
}

func joinList(items []string) string {
	var out strings.Builder
	for i, item := range items {
		if i > 0 {
			out.WriteString(",")
		}
		out.WriteString(item)
	}
	return out.String()
}
