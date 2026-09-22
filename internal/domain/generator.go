package domain

import (
	"fmt"
	"regexp"
	"strconv"
)

type Rand interface {
	Intn(n int) int
}

const numbersDomain = 100

const deckSize = 52

var Palette = []string{"red", "blue", "green", "yellow", "purple", "orange"}

var paletteSet = map[string]bool{
	"red": true, "blue": true, "green": true,
	"yellow": true, "purple": true, "orange": true,
}

var cardCodePattern = regexp.MustCompile(`^(10|[2-9JQKA])[SHDC]$`)

var cardRanks = []string{"2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"}

var cardSuits = []string{"S", "H", "D", "C"}

func Generate(typ Type, length int, rand Rand) ([]string, error) {
	if err := typ.Validate(); err != nil {
		return nil, err
	}
	if err := ValidateLength(length); err != nil {
		return nil, err
	}
	switch typ {
	case TypeNumbers:
		out := make([]string, length)
		for i := range out {
			out[i] = strconv.Itoa(rand.Intn(numbersDomain))
		}
		return out, nil
	case TypeColors:
		out := make([]string, length)
		for i := range out {
			out[i] = Palette[rand.Intn(len(Palette))]
		}
		return out, nil
	case TypeCards:
		if length > deckSize {
			return nil, fmt.Errorf("length exceeds 52-card deck")
		}
		deck := fullDeck()
		for i := len(deck) - 1; i > 0; i-- {
			j := rand.Intn(i + 1)
			deck[i], deck[j] = deck[j], deck[i]
		}
		return deck[:length], nil
	default:
		return nil, fmt.Errorf("type must be numbers|colors|cards")
	}
}

func fullDeck() []string {
	deck := make([]string, 0, deckSize)
	for _, suit := range cardSuits {
		for _, rank := range cardRanks {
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

func ValidateAnswer(typ Type, answer []string, wantLen int) error {
	if err := typ.Validate(); err != nil {
		return err
	}
	if len(answer) != wantLen {
		return fmt.Errorf("answer length must be %d", wantLen)
	}
	switch typ {
	case TypeNumbers:
		for _, item := range answer {
			n, err := strconv.Atoi(item)
			if err != nil || n < 0 || n >= numbersDomain {
				return fmt.Errorf("numbers answer must be 0..99")
			}
		}
		return nil
	case TypeColors:
		for _, item := range answer {
			if !paletteSet[item] {
				return fmt.Errorf("colors answer must be from red,blue,green,yellow,purple,orange")
			}
		}
		return nil
	case TypeCards:
		seen := make(map[string]bool, len(answer))
		for _, item := range answer {
			if !cardCodePattern.MatchString(item) {
				return fmt.Errorf("cards answer must be rank 2..10,J,Q,K,A + suit S,H,D,C")
			}
			if seen[item] {
				return fmt.Errorf("cards answer must not contain duplicates")
			}
			seen[item] = true
		}
		return nil
	default:
		return fmt.Errorf("type must be numbers|colors|cards")
	}
}
