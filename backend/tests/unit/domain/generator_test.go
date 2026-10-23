package domain_test

import (
	"regexp"
	"strconv"
	"testing"

	"mempalace/internal/domain/game"
)

var cardRe = regexp.MustCompile(`^(10|[2-9JQKA])[SHDC]$`)

type fakeRand struct {
	vals []int
	pos  int
}

func (r *fakeRand) Intn(n int) int {
	if len(r.vals) == 0 {
		return 0
	}
	v := r.vals[r.pos%len(r.vals)] % n
	r.pos++
	return v
}

func TestGenerateNumbers_Domain(t *testing.T) {
	lim := game.DefaultLimits()
	r := &fakeRand{vals: []int{7, 42, 3, 18, 0, 99, 100, 5}}
	got, err := lim.Generate(game.TypeNumbers, 5, r)
	if err != nil {
		t.Fatalf("Generate numbers: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("want len 5, got %d", len(got))
	}
	for _, s := range got {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > 99 {
			t.Errorf("numbers item %q not in 0..99", s)
		}
	}

	r2 := &fakeRand{vals: []int{7}}
	got2, _ := lim.Generate(game.TypeNumbers, 5, r2)
	for _, s := range got2 {
		if s != "7" {
			t.Errorf("repeats allowed: want all 7, got %v", got2)
			break
		}
	}
}

func TestGenerateColors_Domain(t *testing.T) {
	lim := game.DefaultLimits()
	r := &fakeRand{vals: []int{0, 1, 2, 3, 4, 5, 0}}
	got, err := lim.Generate(game.TypeColors, 5, r)
	if err != nil {
		t.Fatalf("Generate colors: %v", err)
	}
	allowed := map[string]bool{"red": true, "blue": true, "green": true, "yellow": true, "purple": true, "orange": true}
	if len(got) != 5 {
		t.Fatalf("want len 5, got %d", len(got))
	}
	for _, s := range got {
		if !allowed[s] {
			t.Errorf("colors item %q not in palette", s)
		}
	}
}

func TestGenerateCards_Unique52(t *testing.T) {
	lim := game.DefaultLimits()
	r := &fakeRand{vals: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}
	got, err := lim.Generate(game.TypeCards, 6, r)
	if err != nil {
		t.Fatalf("Generate cards: %v", err)
	}
	if len(got) != 6 {
		t.Fatalf("want len 6, got %d", len(got))
	}
	seen := map[string]bool{}
	for _, s := range got {
		if !cardRe.MatchString(s) {
			t.Errorf("card %q does not match rank+suit", s)
		}
		if seen[s] {
			t.Errorf("cards must be unique, dup %q in %v", s, got)
		}
		seen[s] = true
	}
}

func TestGenerateCards_TooLong(t *testing.T) {

	if _, err := game.DefaultLimits().Generate(game.TypeCards, 53, &fakeRand{vals: []int{1}}); err == nil {
		t.Error("cards length 53: want deck-overflow error, got nil")
	}
}

func TestValidateRoundParams_CardDeckTooSmall(t *testing.T) {
	lim := game.Limits{CardRanks: []string{"2", "3"}, CardSuits: []string{"S"}}.Sanitized()
	err := lim.ValidateRoundParams(game.TypeCards, 3, 10)
	if err == nil {
		t.Fatal("want deck-capacity validation error, got nil")
	}
	if got := err.Error(); got != "length must be at most 2 for cards" {
		t.Errorf("unexpected detail %q", got)
	}
}

func TestGenerate_InvalidType(t *testing.T) {
	if _, err := game.DefaultLimits().Generate("pairs", 5, &fakeRand{}); err == nil {
		t.Error("invalid type: want error, got nil")
	}
}

func TestDiff(t *testing.T) {
	expected := []string{"7", "42", "3", "18", "0"}
	actual := []string{"7", "42", "8", "18", "0"}
	diff := game.Diff(expected, actual)
	want := []bool{false, false, true, false, false}
	if len(diff) != len(want) {
		t.Fatalf("diff len: want %d got %d", len(want), len(diff))
	}
	for i := range want {
		if diff[i] != want[i] {
			t.Errorf("diff[%d]: want %v got %v (full %v)", i, want[i], diff[i], diff)
		}
	}
	if game.AllEqual(diff) {
		t.Error("AllEqual: want false for one mismatch")
	}
	if !game.AllEqual(game.Diff(expected, expected)) {
		t.Error("AllEqual: want true for identical")
	}
}

func TestValidateAnswer(t *testing.T) {
	lim := game.DefaultLimits()

	if err := lim.ValidateAnswer(game.TypeNumbers, []string{"7", "abc", "3"}, 3); err == nil {
		t.Error("numbers non-numeric: want 400 error")
	}
	if err := lim.ValidateAnswer(game.TypeNumbers, []string{"7", "100", "3"}, 3); err == nil {
		t.Error("numbers 100: want 400 error")
	}

	if err := lim.ValidateAnswer(game.TypeColors, []string{"red", "pink", "blue"}, 3); err == nil {
		t.Error("colors pink: want 400 error")
	}

	if err := lim.ValidateAnswer(game.TypeCards, []string{"AS", "ZZ", "KD"}, 3); err == nil {
		t.Error("cards ZZ: want 400 error")
	}
	if err := lim.ValidateAnswer(game.TypeCards, []string{"AS", "AS", "KD"}, 3); err == nil {
		t.Error("cards duplicate: want 400 error")
	}

	if err := lim.ValidateAnswer(game.TypeNumbers, []string{"1", "2"}, 3); err == nil {
		t.Error("length mismatch: want 400 error")
	}

	if err := lim.ValidateAnswer(game.TypeNumbers, []string{"7", "42", "3", "18", "0"}, 5); err != nil {
		t.Errorf("numbers valid: %v", err)
	}
	if err := lim.ValidateAnswer(game.TypeColors, []string{"red", "blue", "red", "green", "yellow"}, 5); err != nil {
		t.Errorf("colors valid: %v", err)
	}
	if err := lim.ValidateAnswer(game.TypeCards, []string{"AS", "10H", "KD", "7S", "2C", "QH"}, 6); err != nil {
		t.Errorf("cards valid: %v", err)
	}
}

func TestCustomLimits(t *testing.T) {
	lim := game.Limits{
		MinLength: 3, MaxLength: 4,
		MinMemorizeSec: 5, MaxMemorizeSec: 60,
		NumbersDomain: 10,
		Palette:       []string{"pink", "cyan"},
		CardRanks:     []string{"A", "K"},
		CardSuits:     []string{"S", "H"},
	}.Sanitized()

	if err := lim.ValidateLength(5); err == nil {
		t.Error("custom max 4: length 5 must fail")
	}
	if err := lim.ValidateMemorizeSec(120); err == nil {
		t.Error("custom max 60: memSec 120 must fail")
	}
	got, err := lim.Generate(game.TypeNumbers, 3, &fakeRand{vals: []int{9}})
	if err != nil {
		t.Fatalf("custom numbers: %v", err)
	}
	if got[0] != "9" {
		t.Errorf("custom domain 10: want 9, got %v", got)
	}
	if err := lim.ValidateAnswer(game.TypeNumbers, []string{"10", "1"}, 2); err == nil {
		t.Error("custom domain 10: answer 10 must fail")
	}
	if err := lim.ValidateAnswer(game.TypeColors, []string{"pink", "cyan"}, 2); err != nil {
		t.Errorf("custom palette: %v", err)
	}
	if err := lim.ValidateAnswer(game.TypeColors, []string{"red", "cyan"}, 2); err == nil {
		t.Error("custom palette: red must fail")
	}
	cards, err := lim.Generate(game.TypeCards, 4, &fakeRand{vals: []int{3, 2, 1, 0}})
	if err != nil {
		t.Fatalf("custom deck: %v", err)
	}
	if len(cards) != 4 {
		t.Fatalf("custom 2x2 deck: want 4 cards, got %v", cards)
	}
	if _, err := lim.Generate(game.TypeCards, 5, &fakeRand{vals: []int{1}}); err == nil {
		t.Error("custom 2x2 deck: length 5 must overflow")
	}
}
