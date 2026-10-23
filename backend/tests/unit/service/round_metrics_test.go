package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"mempalace/internal/domain/game"
	roundsvc "mempalace/internal/service/rounds"
)

type roundCheck struct {
	typ      game.Type
	success  bool
	seconds  float64
	accuracy float64
}

type fakeRoundMetrics struct {
	created []game.Type
	checked []roundCheck
}

func (f *fakeRoundMetrics) RoundCreated(typ game.Type) {
	f.created = append(f.created, typ)
}

func (f *fakeRoundMetrics) RoundChecked(typ game.Type, success bool, seconds, accuracy float64) {
	f.checked = append(f.checked, roundCheck{typ: typ, success: success, seconds: seconds, accuracy: accuracy})
}

func TestCreateRoundRecordsMetric(t *testing.T) {
	metrics := &fakeRoundMetrics{}
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits(), time.Hour, metrics)

	if _, err := svc.CreateRound(context.Background(), "user-1", game.TypeCards, 3, 10); err != nil {
		t.Fatalf("CreateRound: %v", err)
	}
	if len(metrics.created) != 1 || metrics.created[0] != game.TypeCards {
		t.Fatalf("want one created metric for cards, got %v", metrics.created)
	}
	if len(metrics.checked) != 0 {
		t.Errorf("create must not record a check, got %v", metrics.checked)
	}
}

func TestCreateRoundSkipsMetricWhenRoundIsNotStored(t *testing.T) {
	t.Run("validation", func(t *testing.T) {
		metrics := &fakeRoundMetrics{}
		svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits(), time.Hour, metrics)

		if _, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 2, 200); err == nil {
			t.Fatal("want validation error")
		}
		if len(metrics.created) != 0 {
			t.Errorf("rejected round must not be counted, got %v", metrics.created)
		}
	})

	t.Run("store", func(t *testing.T) {
		store := newFakeStore()
		store.saveErr = errors.New("db down")
		metrics := &fakeRoundMetrics{}
		svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits(), time.Hour, metrics)

		if _, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10); err == nil {
			t.Fatal("want store error")
		}
		if len(metrics.created) != 0 {
			t.Errorf("unsaved round must not be counted, got %v", metrics.created)
		}
	})
}

func TestCheckRoundRecordsSuccessMetric(t *testing.T) {
	store := newFakeStore()
	metrics := &fakeRoundMetrics{}
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits(), time.Hour, metrics)

	r, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10)
	if err != nil {
		t.Fatalf("CreateRound: %v", err)
	}
	stored := store.rounds[r.ID]
	stored.CreatedAt = time.Now().Add(-5 * time.Second)
	store.rounds[r.ID] = stored

	if _, err := svc.CheckRound(context.Background(), "user-1", r.ID, stored.Expected); err != nil {
		t.Fatalf("CheckRound: %v", err)
	}
	if len(metrics.checked) != 1 {
		t.Fatalf("want one check metric, got %v", metrics.checked)
	}
	got := metrics.checked[0]
	if got.typ != game.TypeNumbers || !got.success {
		t.Errorf("want numbers success, got %+v", got)
	}
	if got.seconds < 4.5 || got.seconds > 7 {
		t.Errorf("want about 5s check duration, got %v", got.seconds)
	}
	if got.accuracy != 1 {
		t.Errorf("want accuracy 1, got %v", got.accuracy)
	}
}

func TestCheckRoundRecordsFailureMetric(t *testing.T) {
	store := newFakeStore()
	metrics := &fakeRoundMetrics{}
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits(), time.Hour, metrics)

	r, _ := svc.CreateRound(context.Background(), "user-1", game.TypeColors, 3, 10)
	stored := store.rounds[r.ID]
	stored.Expected = []string{"red", "blue", "green"}
	stored.Length = 3
	stored.CreatedAt = time.Now()
	store.rounds[r.ID] = stored

	if _, err := svc.CheckRound(context.Background(), "user-1", r.ID, []string{"red", "green", "green"}); err != nil {
		t.Fatalf("CheckRound: %v", err)
	}
	if len(metrics.checked) != 1 {
		t.Fatalf("want one check metric, got %v", metrics.checked)
	}
	got := metrics.checked[0]
	if got.success {
		t.Error("want failure")
	}
	if got.accuracy < 0.66 || got.accuracy > 0.67 {
		t.Errorf("want accuracy 2/3, got %v", got.accuracy)
	}
}

func TestCheckRoundSkipsMetricWhenCheckIsRejected(t *testing.T) {
	store := newFakeStore()
	metrics := &fakeRoundMetrics{}
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits(), time.Hour, metrics)

	r, _ := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10)
	if _, err := svc.CheckRound(context.Background(), "user-2", r.ID, r.Expected); err == nil {
		t.Fatal("want foreign round rejection")
	}
	if len(metrics.checked) != 0 {
		t.Errorf("rejected check must not be counted, got %v", metrics.checked)
	}

	store.checkedErr = errors.New("db down")
	if _, err := svc.CheckRound(context.Background(), "user-1", r.ID, r.Expected); err == nil {
		t.Fatal("want mark checked error")
	}
	if len(metrics.checked) != 0 {
		t.Errorf("failed mark must not be counted, got %v", metrics.checked)
	}
}
