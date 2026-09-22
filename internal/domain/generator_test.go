package domain

import (
	"regexp"
	"strconv"
	"testing"
)

var cardRe = regexp.MustCompile(`^(10|[2-9JQKA])[SHDC]$`)

type seqRand struct {
	vals []int
	pos  int
}

func (r *seqRand) Intn(n int) int {
	if len(r.vals) == 0 {
		return 0
	}
	v := r.vals[r.pos%len(r.vals)] % n
	r.pos++
	return v
}

func TestGenerateNumbers_Domain(t *testing.T) {
	r := &seqRand{vals: []int{7, 42, 3, 18, 0, 99, 100, 5}}
	got, err := Generate(TypeNumbers, 5, r)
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
	// repeats allowed: force same value
	r2 := &seqRand{vals: []int{7}}
	got2, _ := Generate(TypeNumbers, 5, r2)
	for _, s := range got2 {
		if s != "7" {
			t.Errorf("repeats allowed: want all 7, got %v", got2)
			break
		}
	}
}

func TestGenerateColors_Domain(t *testing.T) {
	r := &seqRand{vals: []int{0, 1, 2, 3, 4, 5, 0}}
	got, err := Generate(TypeColors, 5, r)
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
	r := &seqRand{vals: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}
	got, err := Generate(TypeCards, 6, r)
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
	// length validation happens in service/domain Validate; Generate guards deck overflow
	if _, err := Generate(TypeCards, 53, &seqRand{vals: []int{1}}); err == nil {
		t.Error("cards length 53: want deck-overflow error, got nil")
	}
}

func TestGenerate_InvalidType(t *testing.T) {
	if _, err := Generate("pairs", 5, &seqRand{}); err == nil {
		t.Error("invalid type: want error, got nil")
	}
}

func TestDiff(t *testing.T) {
	expected := []string{"7", "42", "3", "18", "0"}
	actual := []string{"7", "42", "8", "18", "0"}
	diff := Diff(expected, actual)
	want := []bool{false, false, true, false, false}
	if len(diff) != len(want) {
		t.Fatalf("diff len: want %d got %d", len(want), len(diff))
	}
	for i := range want {
		if diff[i] != want[i] {
			t.Errorf("diff[%d]: want %v got %v (full %v)", i, want[i], diff[i], diff)
		}
	}
	if AllEqual(diff) {
		t.Error("AllEqual: want false for one mismatch")
	}
	if !AllEqual(Diff(expected, expected)) {
		t.Error("AllEqual: want true for identical")
	}
}

func TestValidateAnswer(t *testing.T) {
	// numbers: non-numeric / out of range
	if err := ValidateAnswer(TypeNumbers, []string{"7", "abc", "3"}, 3); err == nil {
		t.Error("numbers non-numeric: want 400 error")
	}
	if err := ValidateAnswer(TypeNumbers, []string{"7", "100", "3"}, 3); err == nil {
		t.Error("numbers 100: want 400 error")
	}
	// colors: out of palette
	if err := ValidateAnswer(TypeColors, []string{"red", "pink", "blue"}, 3); err == nil {
		t.Error("colors pink: want 400 error")
	}
	// cards: bad code + duplicates
	if err := ValidateAnswer(TypeCards, []string{"AS", "ZZ", "KD"}, 3); err == nil {
		t.Error("cards ZZ: want 400 error")
	}
	if err := ValidateAnswer(TypeCards, []string{"AS", "AS", "KD"}, 3); err == nil {
		t.Error("cards duplicate: want 400 error")
	}
	// length mismatch
	if err := ValidateAnswer(TypeNumbers, []string{"1", "2"}, 3); err == nil {
		t.Error("length mismatch: want 400 error")
	}
	// happy paths (spec literals)
	if err := ValidateAnswer(TypeNumbers, []string{"7", "42", "3", "18", "0"}, 5); err != nil {
		t.Errorf("numbers valid: %v", err)
	}
	if err := ValidateAnswer(TypeColors, []string{"red", "blue", "red", "green", "yellow"}, 5); err != nil {
		t.Errorf("colors valid: %v", err)
	}
	if err := ValidateAnswer(TypeCards, []string{"AS", "10H", "KD", "7S", "2C", "QH"}, 6); err != nil {
		t.Errorf("cards valid: %v", err)
	}
}
