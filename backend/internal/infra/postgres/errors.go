package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mempalace/internal/service"
)

const (
	pgInvalidTextRepresentation = "22P02"
	pgCheckViolation            = "23514"

	queryTimeout = 5 * time.Second
)

// queryContext bounds every store call. Callers still pass the request
// context, so a client disconnect cancels the query immediately; the timeout
// only caps a dependency that is slow while the client is still waiting.
func queryContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, queryTimeout)
}

// MapStoreError translates driver failures into service outcomes the API can
// answer correctly:
//   - malformed UUID (22P02) is an absent identifier, not a server crash;
//   - a CHECK (23514) means the request contradicts the storage range, so the
//     caller gets a safe 400 while the constraint name stays in the log;
//   - a connection failure is a dependency outage (503), not a generic 500.
//
// Everything else is returned untouched so the API logs the real cause as 500.
func MapStoreError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgInvalidTextRepresentation:
			return service.ErrNotFound
		case pgCheckViolation:
			slog.Error("storage constraint violation", "err", err, "constraint", pgErr.ConstraintName)
			return service.Invalid(errors.New("requested values are outside storage limits"))
		}
	}
	var connectErr *pgconn.ConnectError
	if errors.As(err, &connectErr) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return fmt.Errorf("%w: %w", service.ErrUnavailable, err)
	}
	return err
}
