package infra_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mempalace/internal/infra/postgres"
	"mempalace/internal/service"
)

func TestMapStoreError_KeepsSQLStateErrorsInternal(t *testing.T) {
	for _, code := range []string{"22P02", "23514"} {
		pgErr := &pgconn.PgError{Code: code, ConstraintName: "rounds_length_check"}
		err := postgres.MapStoreError(pgErr)
		if !errors.Is(err, pgErr) {
			t.Errorf("%s: want original error, got %v", code, err)
		}
		if errors.Is(err, service.ErrNotFound) || errors.Is(err, service.ErrValidation) {
			t.Errorf("%s: storage error must stay internal, got %v", code, err)
		}
	}
}

func TestMapStoreError_ConnectErrorIsUnavailable(t *testing.T) {
	err := postgres.MapStoreError(&pgconn.ConnectError{})
	if !errors.Is(err, service.ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
}

func TestMapStoreError_CanceledContextIsUnavailable(t *testing.T) {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		err := postgres.MapStoreError(cause)
		if !errors.Is(err, service.ErrUnavailable) {
			t.Errorf("%v: want ErrUnavailable, got %v", cause, err)
		}
	}
}

func TestMapStoreError_KeepsUnknownError(t *testing.T) {
	cause := errors.New("syntax error")
	err := postgres.MapStoreError(cause)
	if !errors.Is(err, cause) {
		t.Fatalf("want cause %v, got %v", cause, err)
	}
	if errors.Is(err, service.ErrNotFound) || errors.Is(err, service.ErrValidation) {
		t.Errorf("unknown error must not be classified: %v", err)
	}
}
