package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

type SessionRepo struct{ pool *pgxpool.Pool }

func NewSession(pool *pgxpool.Pool) *SessionRepo { return &SessionRepo{pool: pool} }

func (r *SessionRepo) CreateSession(ctx context.Context, sess identity.Session) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, created_at, expires_at, absolute_expires_at)
		 VALUES ($1,$2,$3,$4,$5)`,
		sess.TokenHash, sess.UserID, sess.CreatedAt, sess.ExpiresAt, sess.AbsoluteExpiresAt)
	return MapStoreError(err)
}

func (r *SessionRepo) TouchSession(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	_, err := r.pool.Exec(ctx,
		`UPDATE sessions SET expires_at=$1 WHERE token_hash=$2`, expiresAt, tokenHash)
	return MapStoreError(err)
}

func (r *SessionRepo) GetSession(ctx context.Context, tokenHash string) (identity.Session, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	var sess identity.Session
	err := r.pool.QueryRow(ctx,
		`SELECT token_hash, user_id, created_at, expires_at, absolute_expires_at
		 FROM sessions WHERE token_hash=$1`, tokenHash).Scan(
		&sess.TokenHash, &sess.UserID, &sess.CreatedAt, &sess.ExpiresAt, &sess.AbsoluteExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.Session{}, service.ErrNotFound
	}
	if err != nil {
		return identity.Session{}, MapStoreError(fmt.Errorf("select session: %w", err))
	}
	return sess, nil
}

func (r *SessionRepo) DeleteSession(ctx context.Context, tokenHash string) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	_, err := r.pool.Exec(ctx,
		`DELETE FROM sessions WHERE token_hash=$1`, tokenHash)
	return MapStoreError(err)
}

func (r *SessionRepo) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	_, err := r.pool.Exec(ctx,
		`DELETE FROM sessions WHERE expires_at < $1 OR absolute_expires_at < $1`, now)
	return MapStoreError(err)
}
