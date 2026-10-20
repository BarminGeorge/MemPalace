package game

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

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

func (l Limits) paletteSet() map[string]bool {
	set := make(map[string]bool, len(l.Palette))
	for _, c := range l.Palette {
		set[c] = true
	}
	return set
}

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
