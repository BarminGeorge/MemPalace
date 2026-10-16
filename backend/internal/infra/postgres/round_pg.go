package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

type RoundRepo struct {
	pool *pgxpool.Pool
	ttl  time.Duration
}

func New(pool *pgxpool.Pool, ttl time.Duration) *RoundRepo {
	return &RoundRepo{pool: pool, ttl: ttl}
}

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

func (repo *RoundRepo) Ping(ctx context.Context) error { return repo.pool.Ping(ctx) }
