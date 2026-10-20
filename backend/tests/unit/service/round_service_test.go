package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
	roundsvc "mempalace/internal/service/rounds"
)

type fakeStore struct {
	rounds     map[string]game.Round
	getErr     error
	saveErr    error
	checkedErr error
	lastCtx    context.Context
}

func newFakeStore() *fakeStore { return &fakeStore{rounds: map[string]game.Round{}} }

func (f *fakeStore) Save(ctx context.Context, round game.Round) error {
	f.lastCtx = ctx
	if f.saveErr != nil {
		return f.saveErr
	}
	f.rounds[round.ID] = round
	return nil
}

func (f *fakeStore) Get(ctx context.Context, id string) (game.Round, error) {
	f.lastCtx = ctx
	if f.getErr != nil {
		return game.Round{}, f.getErr
	}
	round, ok := f.rounds[id]
	if !ok {
		return game.Round{}, service.ErrNotFound
	}
	return round, nil
}

func (f *fakeStore) MarkChecked(ctx context.Context, id string) error {
	f.lastCtx = ctx
	if f.checkedErr != nil {
		return f.checkedErr
	}
	round, ok := f.rounds[id]
	if !ok {
		return service.ErrNotFound
	}
	now := round.CreatedAt
	round.CheckedAt = &now
	f.rounds[id] = round
	return nil
}

type fakeRand struct {
	vals []int
	pos  int
}

func (r *fakeRand) Intn(n int) int {
	value := r.vals[r.pos%len(r.vals)] % n
	r.pos++
	return value
}

type fakeIDs struct {
	ids []string
	pos int
}

func (g *fakeIDs) NewID() string {
	id := g.ids[g.pos%len(g.ids)]
	g.pos++
	return id
}

func TestCreateRound_OK(t *testing.T) {
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{7, 42, 3, 18, 0}}, &fakeIDs{ids: []string{"id-1"}}, game.DefaultLimits(), time.Hour)
	r, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 5, 10)
	if err != nil {
		t.Fatalf("CreateRound: %v", err)
	}
	if r.ID != "id-1" || len(r.Expected) != 5 {
		t.Errorf("want id-1 len 5, got %+v", r)
	}
}

type ctxKey struct{}

func TestCreateRound_PassesContextToStore(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{7}}, &fakeIDs{ids: []string{"id-1"}}, game.DefaultLimits(), time.Hour)
	ctx := context.WithValue(context.Background(), ctxKey{}, "request")

	if _, err := svc.CreateRound(ctx, "user-1", game.TypeNumbers, 5, 10); err != nil {
		t.Fatalf("CreateRound: %v", err)
	}
	if store.lastCtx == nil || store.lastCtx.Value(ctxKey{}) != "request" {
		t.Error("store did not receive the caller context")
	}
}

func TestCreateRound_Validation(t *testing.T) {
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits(), time.Hour)
	if _, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 2, 200); !errors.Is(err, service.ErrValidation) {
		t.Errorf("want ErrValidation, got %v", err)
	}
}

func TestCheckRound_SuccessAndDiff(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits(), time.Hour)
	r, _ := svc.CreateRound(context.Background(), "user-1", game.TypeColors, 3, 10)
	stored, _ := store.Get(context.Background(), r.ID)
	stored.Expected = []string{"red", "blue", "green"}
	stored.Length = 3
	store.rounds[r.ID] = stored

	res, err := svc.CheckRound(context.Background(), "user-1", r.ID, []string{"red", "green", "green"})
	if err != nil {
		t.Fatalf("CheckRound: %v", err)
	}
	if res.Success {
		t.Error("want success=false")
	}
	if len(res.Diff) != 3 || res.Diff[0] || !res.Diff[1] || res.Diff[2] {
		t.Errorf("want diff [false true false], got %v", res.Diff)
	}

	_, err = svc.CheckRound(context.Background(), "user-1", r.ID, []string{"red", "blue", "green"})
	wantUnavailable(t, err, service.ReasonChecked)
}

func TestCheckRound_NotFound(t *testing.T) {
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits(), time.Hour)
	_, err := svc.CheckRound(context.Background(), "user-1", "missing", []string{"1", "2", "3"})
	wantUnavailable(t, err, service.ReasonMissing)
}

func TestCheckRound_Expired(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r5"}}, game.DefaultLimits(), time.Hour)
	r, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10)
	if err != nil {
		t.Fatalf("CreateRound: %v", err)
	}
	stored := store.rounds[r.ID]
	stored.CreatedAt = time.Now().Add(-2 * time.Hour)
	store.rounds[r.ID] = stored

	_, err = svc.CheckRound(context.Background(), "user-1", r.ID, r.Expected)
	wantUnavailable(t, err, service.ReasonExpired)
}

func TestCheckRound_LengthMismatch(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r2"}}, game.DefaultLimits(), time.Hour)
	r, _ := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10)
	if _, err := svc.CheckRound(context.Background(), "user-1", r.ID, []string{"1", "2"}); !errors.Is(err, service.ErrValidation) {
		t.Errorf("want ErrValidation, got %v", err)
	}
}

func TestCheckRound_ForeignOwner404(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r3"}}, game.DefaultLimits(), time.Hour)
	r, _ := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10)
	_, err := svc.CheckRound(context.Background(), "user-2", r.ID, r.Expected)
	wantUnavailable(t, err, service.ReasonForeign)
}

func TestCreateRound_StoreErrorIsNotMasked(t *testing.T) {
	store := newFakeStore()
	cause := errors.New("db down")
	store.saveErr = cause
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits(), time.Hour)
	if _, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10); !errors.Is(err, cause) {
		t.Errorf("want cause %v, got %v", cause, err)
	}
}

func TestCheckRound_StoreErrorsAreNotMaskedAsNotFound(t *testing.T) {
	cause := errors.New("db down")

	t.Run("get", func(t *testing.T) {
		store := newFakeStore()
		store.getErr = cause
		svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits(), time.Hour)
		_, err := svc.CheckRound(context.Background(), "user-1", "r1", []string{"1", "2", "3"})
		if !errors.Is(err, cause) {
			t.Errorf("want cause %v, got %v", cause, err)
		}
		if errors.Is(err, service.ErrNotFound) {
			t.Errorf("infra error must not surface as ErrNotFound: %v", err)
		}
	})

	t.Run("mark checked", func(t *testing.T) {
		store := newFakeStore()
		svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r4"}}, game.DefaultLimits(), time.Hour)
		r, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 3, 10)
		if err != nil {
			t.Fatalf("CreateRound: %v", err)
		}
		store.checkedErr = cause
		_, err = svc.CheckRound(context.Background(), "user-1", r.ID, r.Expected)
		if !errors.Is(err, cause) {
			t.Errorf("want cause %v, got %v", cause, err)
		}
		if errors.Is(err, service.ErrNotFound) {
			t.Errorf("infra error must not surface as ErrNotFound: %v", err)
		}
	})
}

func TestValidationErrorExposesDetail(t *testing.T) {
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits(), time.Hour)
	_, err := svc.CreateRound(context.Background(), "user-1", game.TypeNumbers, 2, 200)
	if !errors.Is(err, service.ErrValidation) {
		t.Fatalf("want ErrValidation, got %v", err)
	}
	var validation *service.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("want *service.ValidationError, got %T", err)
	}
	if validation.Detail() == nil || validation.Detail().Error() == "" {
		t.Error("want non-empty validation detail")
	}
}

func wantUnavailable(t *testing.T, err error, reason service.UnavailableReason) {
	t.Helper()
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	var unavailable *service.UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("want *service.UnavailableError, got %T", err)
	}
	if unavailable.Reason() != reason {
		t.Errorf("want reason %q, got %q", reason, unavailable.Reason())
	}
}
