package ydbstore

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ydb-platform/ydb-go-sdk/v3"
	yc "github.com/ydb-platform/ydb-go-yc-metadata"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
)

func TestRoundStore(t *testing.T) {
	dsn := os.Getenv("YDB_TEST_DSN")
	if dsn == "" {
		t.Skip("YDB_TEST_DSN required for live YDB test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	options := []ydb.Option{yc.WithInternalCA()}
	if token := os.Getenv("YDB_IAM_TOKEN"); token != "" {
		options = append(options, ydb.WithAccessTokenCredentials(token))
	}
	store, err := Open(ctx, dsn, options...)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	if _, err := store.Get(ctx, id); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("missing round: %v", err)
	}
	round := game.Round{ID: id, Type: game.TypeNumbers, Length: 3, MemorizeSec: 3,
		Expected: []string{"1", "2", "3"}, CreatedAt: time.Now()}
	if err := store.Save(ctx, round); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, id)
	if err != nil || got.Checked() || got.ID != id || len(got.Expected) != 3 {
		t.Fatalf("saved round = %+v, %v", got, err)
	}
	if err := store.MarkChecked(ctx, id); err != nil {
		t.Fatal(err)
	}
	got, err = store.Get(ctx, id)
	if err != nil || !got.Checked() {
		t.Fatalf("checked round = %+v, %v", got, err)
	}
	if err := store.MarkChecked(ctx, id); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("recheck: %v", err)
	}
}
