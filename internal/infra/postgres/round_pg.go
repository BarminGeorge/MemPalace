package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

// RoundRepo implements service.RoundStore on PostgreSQL.
type RoundRepo struct {
	pool *pgxpool.Pool
	ttl  time.Duration
}

// New creates the repo. ttl is the expiry window (spec: 1h).
func New(pool *pgxpool.Pool, ttl time.Duration) *RoundRepo {
	return &RoundRepo{pool: pool, ttl: ttl}
}

func (r *RoundRepo) Save(rd domain.Round) error {
	exp, err := json.Marshal(rd.Expected)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(context.Background(),
		`INSERT INTO rounds (id, type, length, memorize_sec, expected, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		rd.ID, string(rd.Type), rd.Length, rd.MemorizeSec, string(exp), rd.CreatedAt)
	return err
}

func (r *RoundRepo) Get(id string) (domain.Round, error) {
	var rd domain.Round
	var typ string
	var expRaw []byte
	var created time.Time
	var checked *time.Time
	err := r.pool.QueryRow(context.Background(),
		`SELECT id, type, length, memorize_sec, expected, created_at, checked_at
		 FROM rounds WHERE id = $1`, id).Scan(
		&rd.ID, &typ, &rd.Length, &rd.MemorizeSec, &expRaw, &created, &checked)
	if err != nil {
		return domain.Round{}, service.ErrNotFound
	}
	rd.Type = domain.Type(typ)
	rd.CreatedAt = created
	rd.CheckedAt = checked
	if err := json.Unmarshal(expRaw, &rd.Expected); err != nil {
		return domain.Round{}, err
	}
	// TTL expiry: treat as not found (lazy expiry; janitor deletes async).
	if time.Since(created) > r.ttl {
		return domain.Round{}, service.ErrNotFound
	}
	if checked != nil {
		return domain.Round{}, service.ErrNotFound
	}
	return rd, nil
}

func (r *RoundRepo) MarkChecked(id string) error {
	ct, err := r.pool.Exec(context.Background(),
		`UPDATE rounds SET checked_at = now() WHERE id = $1 AND checked_at IS NULL`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return service.ErrNotFound
	}
	return nil
}

// Ping checks DB readiness (for /healthz).
func (r *RoundRepo) Ping(ctx context.Context) error { return r.pool.Ping(ctx) }
