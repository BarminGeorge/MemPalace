package service

import (
	"errors"
	"testing"

	"mempalace/internal/domain"
)

type fakeStore struct {
	rounds  map[string]domain.Round
	getErr  error
	saveErr error
}

func newFakeStore() *fakeStore { return &fakeStore{rounds: map[string]domain.Round{}} }

func (f *fakeStore) Save(r domain.Round) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.rounds[r.ID] = r
	return nil
}

func (f *fakeStore) Get(id string) (domain.Round, error) {
	if f.getErr != nil {
		return domain.Round{}, f.getErr
	}
	r, ok := f.rounds[id]
	if !ok {
		return domain.Round{}, ErrNotFound
	}
	return r, nil
}

func (f *fakeStore) MarkChecked(id string) error {
	r, ok := f.rounds[id]
	if !ok {
		return ErrNotFound
	}
	now := r.CreatedAt
	r.CheckedAt = &now
	f.rounds[id] = r
	return nil
}

type seqRand struct {
	vals []int
	pos  int
}

func (r *seqRand) Intn(n int) int {
	v := r.vals[r.pos%len(r.vals)] % n
	r.pos++
	return v
}

type seqIDs struct {
	ids []string
	pos int
}

func (g *seqIDs) NewID() string {
	id := g.ids[g.pos%len(g.ids)]
	g.pos++
	return id
}

func TestCreateRound_OK(t *testing.T) {
	svc := New(newFakeStore(), &seqRand{vals: []int{7, 42, 3, 18, 0}}, &seqIDs{ids: []string{"id-1"}})
	r, err := svc.CreateRound(domain.TypeNumbers, 5, 10)
	if err != nil {
		t.Fatalf("CreateRound: %v", err)
	}
	if r.ID != "id-1" || len(r.Expected) != 5 {
		t.Errorf("want id-1 len 5, got %+v", r)
	}
}

func TestCreateRound_Validation(t *testing.T) {
	svc := New(newFakeStore(), &seqRand{vals: []int{1}}, &seqIDs{ids: []string{"x"}})
	if _, err := svc.CreateRound(domain.TypeNumbers, 2, 200); !errors.Is(err, ErrValidation) {
		t.Errorf("want ErrValidation, got %v", err)
	}
}

func TestCheckRound_SuccessAndDiff(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &seqRand{vals: []int{1}}, &seqIDs{ids: []string{"r1"}})
	r, _ := svc.CreateRound(domain.TypeColors, 3, 10)
	// overwrite expected with spec literal
	stored, _ := store.Get(r.ID)
	stored.Expected = []string{"red", "blue", "green"}
	stored.Length = 3
	store.rounds[r.ID] = stored

	res, err := svc.CheckRound(r.ID, []string{"red", "green", "green"})
	if err != nil {
		t.Fatalf("CheckRound: %v", err)
	}
	if res.Success {
		t.Error("want success=false")
	}
	if len(res.Diff) != 3 || res.Diff[0] || !res.Diff[1] || res.Diff[2] {
		t.Errorf("want diff [false true false], got %v", res.Diff)
	}

	// double check -> 404
	if _, err := svc.CheckRound(r.ID, []string{"red", "blue", "green"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("double check: want ErrNotFound, got %v", err)
	}
}

func TestCheckRound_NotFound(t *testing.T) {
	svc := New(newFakeStore(), &seqRand{vals: []int{1}}, &seqIDs{ids: []string{"x"}})
	if _, err := svc.CheckRound("missing", []string{"1", "2", "3"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestCheckRound_LengthMismatch(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &seqRand{vals: []int{1}}, &seqIDs{ids: []string{"r2"}})
	r, _ := svc.CreateRound(domain.TypeNumbers, 3, 10)
	if _, err := svc.CheckRound(r.ID, []string{"1", "2"}); !errors.Is(err, ErrValidation) {
		t.Errorf("want ErrValidation, got %v", err)
	}
}
