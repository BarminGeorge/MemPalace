// Package postgres implements the service stores on PostgreSQL via pgx:
// rounds, users, and opaque sessions. Missing, expired, and checked rows
// surface as service.ErrNotFound, never as driver errors.
package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

// RoundRepo implements service.RoundStore on PostgreSQL. Get hides missing,
// expired, and checked rounds behind service.ErrNotFound.
type RoundRepo struct {
	pool *pgxpool.Pool
	ttl  time.Duration
}

// New wires a RoundRepo with the round TTL used for expiry.
func New(pool *pgxpool.Pool, ttl time.Duration) *RoundRepo {
	return &RoundRepo{pool: pool, ttl: ttl}
}

// Save persists a new round with its expected sequence.
func (repo *RoundRepo) Save(round domain.Round) error {
	expected, err := json.Marshal(round.Expected)
	if err != nil {
		return err
	}
	_, err = repo.pool.Exec(context.Background(),
		`INSERT INTO rounds (id, user_id, type, length, memorize_sec, expected, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		round.ID, round.UserID, string(round.Type), round.Length, round.MemorizeSec, string(expected), round.CreatedAt)
	return err
}

// Get loads a round unless it is missing, expired, or already checked.
func (repo *RoundRepo) Get(id string) (domain.Round, error) {
	var round domain.Round
	var typeName string
	var expectedRaw []byte
	var createdAt time.Time
	var checkedAt *time.Time
	err := repo.pool.QueryRow(context.Background(),
		`SELECT id, user_id, type, length, memorize_sec, expected, created_at, checked_at
		 FROM rounds WHERE id = $1`, id).Scan(
		&round.ID, &round.UserID, &typeName, &round.Length, &round.MemorizeSec, &expectedRaw, &createdAt, &checkedAt)
	if err != nil {
		return domain.Round{}, service.ErrNotFound
	}
	round.Type = domain.Type(typeName)
	round.CreatedAt = createdAt
	round.CheckedAt = checkedAt
	if err := json.Unmarshal(expectedRaw, &round.Expected); err != nil {
		return domain.Round{}, err
	}
	if time.Since(createdAt) > repo.ttl || checkedAt != nil {
		return domain.Round{}, service.ErrNotFound
	}
	return round, nil
}

// MarkChecked marks a round checked exactly once; missing or
// already-checked ids are service.ErrNotFound.
func (repo *RoundRepo) MarkChecked(id string) error {
	result, err := repo.pool.Exec(context.Background(),
		`UPDATE rounds SET checked_at = now() WHERE id = $1 AND checked_at IS NULL`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return service.ErrNotFound
	}
	return nil
}

// Ping checks DB connectivity.
func (repo *RoundRepo) Ping(ctx context.Context) error { return repo.pool.Ping(ctx) }
