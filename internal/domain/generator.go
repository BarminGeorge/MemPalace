package domain

import (
	"fmt"
	"regexp"
	"strconv"
)

// Rand is the randomness source (stdlib-free seam for tests).
type Rand interface {
	Intn(n int) int
}

// Palette is the fixed colors set.
var Palette = []string{"red", "blue", "green", "yellow", "purple", "orange"}

var cardCodeRe = regexp.MustCompile(`^(10|[2-9JQKA])[SHDC]$`)

// Generate creates a display/expected sequence per type rules.
func Generate(t Type, length int, r Rand) ([]string, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if length <= 0 {
		return nil, fmt.Errorf("length must be 3..15")
	}
	switch t {
	case TypeNumbers:
		out := make([]string, length)
		for i := range out {
			out[i] = strconv.Itoa(r.Intn(100)) // 0..99, repeats allowed
		}
		return out, nil
	case TypeColors:
		out := make([]string, length)
		for i := range out {
			out[i] = Palette[r.Intn(len(Palette))]
		}
		return out, nil
	case TypeCards:
		deck := fullDeck()
		if length > len(deck) {
			return nil, fmt.Errorf("length exceeds 52-card deck")
		}
		// Fisher-Yates partial shuffle using r.
		for i := len(deck) - 1; i > 0; i-- {
			j := r.Intn(i + 1)
			deck[i], deck[j] = deck[j], deck[i]
		}
		return append([]string(nil), deck[:length]...), nil
	default:
		return nil, fmt.Errorf("type must be numbers|colors|cards")
	}
}

func fullDeck() []string {
	ranks := []string{"2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"}
	suits := []string{"S", "H", "D", "C"}
	deck := make([]string, 0, 52)
	for _, s := range suits {
		for _, r := range ranks {
			deck = append(deck, r+s)
		}
	}
	return deck
}

// Diff returns per-position mismatch flags (true = mismatch).
func Diff(expected, actual []string) []bool {
	n := len(expected)
	if len(actual) < n {
		n = len(actual)
	}
	diff := make([]bool, len(expected))
	for i := range expected {
		if i >= len(actual) || expected[i] != actual[i] {
			diff[i] = true
		} else {
			diff[i] = false
		}
		_ = n
	}
	return diff
}

// AllEqual reports strict 100% match (all diff flags false).
func AllEqual(diff []bool) bool {
	for _, d := range diff {
		if d {
			return false
		}
	}
	return true
}

// ValidateAnswer checks shape + per-type domains. Length must equal expected length.
func ValidateAnswer(t Type, answer []string, wantLen int) error {
	if err := t.Validate(); err != nil {
		return err
	}
	if len(answer) != wantLen {
		return fmt.Errorf("answer length must be %d", wantLen)
	}
	switch t {
	case TypeNumbers:
		for _, s := range answer {
			n, err := strconv.Atoi(s)
			if err != nil || n < 0 || n > 99 {
				return fmt.Errorf("numbers answer must be 0..99")
			}
		}
		return nil
	case TypeColors:
		allowed := map[string]bool{"red": true, "blue": true, "green": true, "yellow": true, "purple": true, "orange": true}
		for _, s := range answer {
			if !allowed[s] {
				return fmt.Errorf("colors answer must be from red,blue,green,yellow,purple,orange")
			}
		}
		return nil
	case TypeCards:
		seen := map[string]bool{}
		for _, s := range answer {
			if !cardCodeRe.MatchString(s) {
				return fmt.Errorf("cards answer must be rank 2..10,J,Q,K,A + suit S,H,D,C")
			}
			if seen[s] {
				return fmt.Errorf("cards answer must not contain duplicates")
			}
			seen[s] = true
		}
		return nil
	default:
		return fmt.Errorf("type must be numbers|colors|cards")
	}
}
