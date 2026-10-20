package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

type SessionRepo struct{ pool *pgxpool.Pool }

func NewSession(pool *pgxpool.Pool) *SessionRepo { return &SessionRepo{pool: pool} }

func (r *SessionRepo) CreateSession(sess identity.Session) error {
	_, err := r.pool.Exec(context.Background(),
		`INSERT INTO sessions (token_hash, user_id, created_at, expires_at, absolute_expires_at)
		 VALUES ($1,$2,$3,$4,$5)`,
		sess.TokenHash, sess.UserID, sess.CreatedAt, sess.ExpiresAt, sess.AbsoluteExpiresAt)
	return err
}

func (r *SessionRepo) TouchSession(tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(context.Background(),
		`UPDATE sessions SET expires_at=$1 WHERE token_hash=$2`, expiresAt, tokenHash)
	return err
}

func (r *SessionRepo) GetSession(tokenHash string) (identity.Session, error) {
	var sess identity.Session
	err := r.pool.QueryRow(context.Background(),
		`SELECT token_hash, user_id, created_at, expires_at, absolute_expires_at
		 FROM sessions WHERE token_hash=$1`, tokenHash).Scan(
		&sess.TokenHash, &sess.UserID, &sess.CreatedAt, &sess.ExpiresAt, &sess.AbsoluteExpiresAt)
	if err != nil {
		return identity.Session{}, service.ErrNotFound
	}
	return sess, nil
}

func (r *SessionRepo) DeleteSession(tokenHash string) error {
	_, err := r.pool.Exec(context.Background(),
		`DELETE FROM sessions WHERE token_hash=$1`, tokenHash)
	return err
}

func (r *SessionRepo) DeleteExpiredSessions(now time.Time) error {
	_, err := r.pool.Exec(context.Background(),
		`DELETE FROM sessions WHERE expires_at < $1 OR absolute_expires_at < $1`, now)
	return err
}
