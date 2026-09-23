package domain_test

import (
	"reflect"
	"testing"

	"mempalace/internal/domain"
)

func TestValidateType(t *testing.T) {
	for _, tc := range []struct {
		typ     domain.Type
		wantErr bool
	}{
		{domain.TypeNumbers, false},
		{domain.TypeColors, false},
		{domain.TypeCards, false},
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
	lim := domain.DefaultLimits()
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
	lim := domain.DefaultLimits()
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
	lim := domain.DefaultLimits()
	if err := lim.ValidateRoundParams(domain.TypeNumbers, 2, 200); err == nil {
		t.Error("length 2 + memSec 200: want error, got nil (spec: 400 with ranges)")
	}
	if err := lim.ValidateRoundParams(domain.TypeNumbers, 5, 10); err != nil {
		t.Errorf("valid params: want nil, got %v", err)
	}
}

func TestLimitsSanitized(t *testing.T) {
	lim := domain.Limits{MinLength: 10, MaxLength: 5}.Sanitized()
	if lim.MaxLength < lim.MinLength {
		t.Errorf("sanitized max must be >= min, got %+v", lim)
	}
	lim = domain.Limits{}.Sanitized()
	def := domain.DefaultLimits()
	if !reflect.DeepEqual(lim, def) {
		t.Errorf("zero limits must sanitize to defaults, got %+v", lim)
	}
}
