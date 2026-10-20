package game

import (
	"fmt"
	"strconv"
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
