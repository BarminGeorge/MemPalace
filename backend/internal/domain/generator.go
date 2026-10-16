package domain

import (
	"fmt"
	"strconv"
	"strings"
)

type Rand interface {
	Intn(n int) int
}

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

func (l Limits) generateNumbers(length int, rand Rand) []string {
	out := make([]string, length)
	for i := range out {
		out[i] = strconv.Itoa(rand.Intn(l.NumbersDomain))
	}
	return out
}

func (l Limits) generateColors(length int, rand Rand) []string {
	out := make([]string, length)
	for i := range out {
		out[i] = l.Palette[rand.Intn(len(l.Palette))]
	}
	return out
}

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

func (l Limits) FullDeck() []string {
	deck := make([]string, 0, l.DeckSize())
	for _, suit := range l.CardSuits {
		for _, rank := range l.CardRanks {
			deck = append(deck, rank+suit)
		}
	}
	return deck
}

func Diff(expected, actual []string) []bool {
	diff := make([]bool, len(expected))
	for i := range expected {
		diff[i] = i >= len(actual) || expected[i] != actual[i]
	}
	return diff
}

func AllEqual(diff []bool) bool {
	for _, mismatch := range diff {
		if mismatch {
			return false
		}
	}
	return true
}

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

func (l Limits) validateNumbersAnswer(answer []string) error {
	for _, item := range answer {
		n, err := strconv.Atoi(item)
		if err != nil || n < 0 || n >= l.NumbersDomain {
			return fmt.Errorf("numbers answer must be 0..%d", l.NumbersMax())
		}
	}
	return nil
}

func (l Limits) validateColorsAnswer(answer []string) error {
	set := l.paletteSet()
	for _, item := range answer {
		if !set[item] {
			return fmt.Errorf("colors answer must be from %s", joinList(l.Palette))
		}
	}
	return nil
}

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
