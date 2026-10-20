package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
)

type RoundRepo struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *RoundRepo { return &RoundRepo{pool: pool} }

func (repo *RoundRepo) Save(ctx context.Context, round game.Round) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	expected, err := json.Marshal(round.Expected)
	if err != nil {
		return err
	}
	_, err = repo.pool.Exec(ctx,
		`INSERT INTO rounds (id, user_id, type, length, memorize_sec, expected, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		round.ID, round.UserID, string(round.Type), round.Length, round.MemorizeSec, string(expected), round.CreatedAt)
	if err != nil {
		return MapStoreError(fmt.Errorf("insert round %q: %w", round.ID, err))
	}
	return nil
}

func (repo *RoundRepo) Get(ctx context.Context, id string) (game.Round, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	var round game.Round
	var typeName string
	var expectedRaw []byte
	var createdAt time.Time
	var checkedAt *time.Time
	err := repo.pool.QueryRow(ctx,
		`SELECT id, COALESCE(user_id::text, ''), type, length, memorize_sec, expected, created_at, checked_at
		 FROM rounds WHERE id = $1`, id).Scan(
		&round.ID, &round.UserID, &typeName, &round.Length, &round.MemorizeSec, &expectedRaw, &createdAt, &checkedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return game.Round{}, service.ErrNotFound
	}
	if err != nil {
		return game.Round{}, MapStoreError(fmt.Errorf("select round %q: %w", id, err))
	}
	round.Type = game.Type(typeName)
	round.CreatedAt = createdAt
	round.CheckedAt = checkedAt
	if err := json.Unmarshal(expectedRaw, &round.Expected); err != nil {
		return game.Round{}, fmt.Errorf("decode round %q: %w", id, err)
	}
	return round, nil
}

func (repo *RoundRepo) MarkChecked(ctx context.Context, id string) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	result, err := repo.pool.Exec(ctx,
		`UPDATE rounds SET checked_at = now() WHERE id = $1 AND checked_at IS NULL`, id)
	if err != nil {
		return MapStoreError(fmt.Errorf("mark round %q checked: %w", id, err))
	}
	if result.RowsAffected() == 0 {
		return service.ErrNotFound
	}
	return nil
}

func (repo *RoundRepo) Ping(ctx context.Context) error { return repo.pool.Ping(ctx) }
