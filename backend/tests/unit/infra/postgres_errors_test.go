package infra_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mempalace/internal/infra/postgres"
	"mempalace/internal/service"
)

func TestMapStoreError_CheckViolationIsValidation(t *testing.T) {
	err := postgres.MapStoreError(&pgconn.PgError{Code: "23514", ConstraintName: "rounds_length_check"})
	if !errors.Is(err, service.ErrValidation) {
		t.Fatalf("want ErrValidation, got %v", err)
	}
	if err.Error() == "" || strings.Contains(err.Error(), "rounds_length_check") {
		t.Errorf("detail must be public and must not leak the constraint: %q", err.Error())
	}
}

func TestMapStoreError_InvalidUUIDIsNotFound(t *testing.T) {
	err := postgres.MapStoreError(&pgconn.PgError{Code: "22P02"})
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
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
