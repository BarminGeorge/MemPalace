package infra

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// StartJanitor launches the TTL cleanup goroutine:
// DELETE FROM rounds WHERE created_at < now() - $1 every CleanupInterval.
func StartJanitor(ctx context.Context, pool *pgxpool.Pool, ttl time.Duration, log *slog.Logger) {
	if pool == nil {
		return
	}
	go func() {
		t := time.NewTicker(CleanupInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				ct, err := pool.Exec(ctx, `DELETE FROM rounds WHERE created_at < now() - $1::interval`, ttl.String())
				if err != nil {
					log.Error("janitor cleanup failed", "err", err)
					continue
				}
				log.Info("janitor cleanup", "deleted", ct.RowsAffected())
			}
		}
	}()
}
