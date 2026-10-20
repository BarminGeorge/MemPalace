package service_test

import (
	"errors"
	"testing"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
	roundsvc "mempalace/internal/service/rounds"
)

type fakeStore struct {
	rounds  map[string]game.Round
	getErr  error
	saveErr error
}

func newFakeStore() *fakeStore { return &fakeStore{rounds: map[string]game.Round{}} }

func (f *fakeStore) Save(round game.Round) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.rounds[round.ID] = round
	return nil
}

func (f *fakeStore) Get(id string) (game.Round, error) {
	if f.getErr != nil {
		return game.Round{}, f.getErr
	}
	round, ok := f.rounds[id]
	if !ok {
		return game.Round{}, service.ErrNotFound
	}
	return round, nil
}

func (f *fakeStore) MarkChecked(id string) error {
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
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{7, 42, 3, 18, 0}}, &fakeIDs{ids: []string{"id-1"}}, game.DefaultLimits())
	r, err := svc.CreateRound("user-1", game.TypeNumbers, 5, 10)
	if err != nil {
		t.Fatalf("CreateRound: %v", err)
	}
	if r.ID != "id-1" || len(r.Expected) != 5 {
		t.Errorf("want id-1 len 5, got %+v", r)
	}
}

func TestCreateRound_Validation(t *testing.T) {
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits())
	if _, err := svc.CreateRound("user-1", game.TypeNumbers, 2, 200); !errors.Is(err, service.ErrValidation) {
		t.Errorf("want ErrValidation, got %v", err)
	}
}

func TestCheckRound_SuccessAndDiff(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r1"}}, game.DefaultLimits())
	r, _ := svc.CreateRound("user-1", game.TypeColors, 3, 10)
	stored, _ := store.Get(r.ID)
	stored.Expected = []string{"red", "blue", "green"}
	stored.Length = 3
	store.rounds[r.ID] = stored

	res, err := svc.CheckRound("user-1", r.ID, []string{"red", "green", "green"})
	if err != nil {
		t.Fatalf("CheckRound: %v", err)
	}
	if res.Success {
		t.Error("want success=false")
	}
	if len(res.Diff) != 3 || res.Diff[0] || !res.Diff[1] || res.Diff[2] {
		t.Errorf("want diff [false true false], got %v", res.Diff)
	}

	if _, err := svc.CheckRound("user-1", r.ID, []string{"red", "blue", "green"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("double check: want ErrNotFound, got %v", err)
	}
}

func TestCheckRound_NotFound(t *testing.T) {
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits())
	if _, err := svc.CheckRound("user-1", "missing", []string{"1", "2", "3"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestCheckRound_LengthMismatch(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r2"}}, game.DefaultLimits())
	r, _ := svc.CreateRound("user-1", game.TypeNumbers, 3, 10)
	if _, err := svc.CheckRound("user-1", r.ID, []string{"1", "2"}); !errors.Is(err, service.ErrValidation) {
		t.Errorf("want ErrValidation, got %v", err)
	}
}

func TestCheckRound_ForeignOwner404(t *testing.T) {
	store := newFakeStore()
	svc := roundsvc.New(store, &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"r3"}}, game.DefaultLimits())
	r, _ := svc.CreateRound("user-1", game.TypeNumbers, 3, 10)
	if _, err := svc.CheckRound("user-2", r.ID, r.Expected); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("foreign owner: want ErrNotFound, got %v", err)
	}
}

func TestCreateRound_NoUser404(t *testing.T) {
	svc := roundsvc.New(newFakeStore(), &fakeRand{vals: []int{1}}, &fakeIDs{ids: []string{"x"}}, game.DefaultLimits())
	if _, err := svc.CreateRound("", game.TypeNumbers, 5, 10); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("empty user: want ErrNotFound, got %v", err)
	}
}
