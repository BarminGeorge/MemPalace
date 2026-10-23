package domain_test

import (
	"reflect"
	"testing"

	"mempalace/internal/domain/game"
)

func TestValidateType(t *testing.T) {
	for _, tc := range []struct {
		typ     game.Type
		wantErr bool
	}{
		{game.TypeNumbers, false},
		{game.TypeColors, false},
		{game.TypeCards, false},
		{"pairs", true},
		{"", true},
		{"NUMBERS", true},
	} {
		err := tc.typ.Validate()
		if tc.wantErr && err == nil {
			t.Errorf("type %q: want error, got nil", tc.typ)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("type %q: want nil, got %v", tc.typ, err)
		}
	}
}

func TestValidateLength(t *testing.T) {
	lim := game.DefaultLimits()
	for _, tc := range []struct {
		length  int
		wantErr bool
	}{
		{3, false}, {5, false}, {15, false},
		{2, true}, {16, true}, {0, true}, {-1, true},
	} {
		if err := lim.ValidateLength(tc.length); (err != nil) != tc.wantErr {
			t.Errorf("length %d: wantErr=%v got err=%v", tc.length, tc.wantErr, err)
		}
	}
}

func TestValidateMemorizeSec(t *testing.T) {
	lim := game.DefaultLimits()
	for _, tc := range []struct {
		sec     int
		wantErr bool
	}{
		{3, false}, {10, false}, {120, false},
		{2, true}, {121, true}, {0, true}, {200, true},
	} {
		if err := lim.ValidateMemorizeSec(tc.sec); (err != nil) != tc.wantErr {
			t.Errorf("memorize_sec %d: wantErr=%v got err=%v", tc.sec, tc.wantErr, err)
		}
	}
}

func TestValidateRoundParams(t *testing.T) {
	lim := game.DefaultLimits()
	if err := lim.ValidateRoundParams(game.TypeNumbers, 2, 200); err == nil {
		t.Error("length 2 + memSec 200: want error, got nil (spec: 400 with ranges)")
	}
	if err := lim.ValidateRoundParams(game.TypeNumbers, 5, 10); err != nil {
		t.Errorf("valid params: want nil, got %v", err)
	}
}

func TestLimitsSanitized(t *testing.T) {
	lim := game.Limits{MinLength: 10, MaxLength: 5}.Sanitized()
	if lim.MaxLength < lim.MinLength {
		t.Errorf("sanitized max must be >= min, got %+v", lim)
	}
	lim = game.Limits{}.Sanitized()
	def := game.DefaultLimits()
	if !reflect.DeepEqual(lim, def) {
		t.Errorf("zero limits must sanitize to defaults, got %+v", lim)
	}
}

func TestLimitsSanitizedClampsToStorage(t *testing.T) {
	cases := []struct {
		name string
		in   game.Limits
		want game.Limits
	}{
		{
			name: "below floor",
			in: game.Limits{
				MinLength: 1, MaxLength: 10,
				MinMemorizeSec: 1, MaxMemorizeSec: 60,
			},
			want: game.Limits{
				MinLength: 3, MaxLength: 10,
				MinMemorizeSec: 3, MaxMemorizeSec: 60,
			},
		},
		{
			name: "above ceiling",
			in: game.Limits{
				MinLength: 4, MaxLength: 20,
				MinMemorizeSec: 10, MaxMemorizeSec: 200,
			},
			want: game.Limits{
				MinLength: 4, MaxLength: 15,
				MinMemorizeSec: 10, MaxMemorizeSec: 120,
			},
		},
		{
			name: "inverted range falls back to defaults",
			in:   game.Limits{MinLength: 10, MaxLength: 5},
			want: game.DefaultLimits(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in.Sanitized()
			if got.MinLength != tc.want.MinLength || got.MaxLength != tc.want.MaxLength {
				t.Errorf("length: want %d..%d, got %d..%d",
					tc.want.MinLength, tc.want.MaxLength, got.MinLength, got.MaxLength)
			}
			if got.MinMemorizeSec != tc.want.MinMemorizeSec || got.MaxMemorizeSec != tc.want.MaxMemorizeSec {
				t.Errorf("memorize: want %d..%d, got %d..%d",
					tc.want.MinMemorizeSec, tc.want.MaxMemorizeSec,
					got.MinMemorizeSec, got.MaxMemorizeSec)
			}
		})
	}
}
