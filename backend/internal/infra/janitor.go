package infra

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// StartJanitor deletes expired rounds and sessions every interval until ctx
// ends. A nil pool or a disabled flag runs nothing.
func StartJanitor(ctx context.Context, pool *pgxpool.Pool, ttl, interval time.Duration, logger *slog.Logger, enabled bool) {
	if pool == nil || !enabled {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				result, err := pool.Exec(ctx, `DELETE FROM rounds WHERE created_at < now() - $1::interval`, ttl.String())
				if err != nil {
					logger.Error("janitor cleanup failed", "err", err)
					continue
				}
				sessResult, err := pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now() OR absolute_expires_at < now()`)
				if err != nil {
					logger.Error("janitor sessions cleanup failed", "err", err)
					continue
				}
				logger.Info("janitor cleanup", "deleted", result.RowsAffected(), "sessions", sessResult.RowsAffected())
			}
		}
	}()
}
