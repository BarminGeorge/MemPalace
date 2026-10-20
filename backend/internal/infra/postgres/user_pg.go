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

type UserRepo struct{ pool *pgxpool.Pool }

func NewUser(pool *pgxpool.Pool) *UserRepo { return &UserRepo{pool: pool} }

func (r *UserRepo) Upsert(ctx context.Context, user identity.User) (identity.User, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	// One statement keeps first logins safe under concurrency: two replicas
	// racing on the same (provider, provider_sub) update the winner instead
	// of failing the loser with a unique-violation 500.
	row := r.pool.QueryRow(ctx,
		`INSERT INTO users (id, provider, provider_sub, email, name, avatar_url, created_at, last_login_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		 ON CONFLICT (provider, provider_sub) DO UPDATE SET
		   email = EXCLUDED.email,
		   name = EXCLUDED.name,
		   avatar_url = EXCLUDED.avatar_url,
		   last_login_at = EXCLUDED.last_login_at
		 RETURNING id, provider, provider_sub, email, name, avatar_url, created_at, last_login_at`,
		user.ID, string(user.Provider), user.ProviderSub, user.Email,
		user.Name, user.AvatarURL, user.CreatedAt, user.LastLoginAt)

	var stored identity.User
	var provider string
	var createdAt, lastLogin time.Time
	if err := row.Scan(&stored.ID, &provider, &stored.ProviderSub, &stored.Email,
		&stored.Name, &stored.AvatarURL, &createdAt, &lastLogin); err != nil {
		return identity.User{}, MapStoreError(fmt.Errorf("upsert user %q: %w", user.ProviderSub, err))
	}
	stored.Provider = identity.Provider(provider)
	stored.CreatedAt = createdAt
	stored.LastLoginAt = lastLogin
	return stored, nil
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (identity.User, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	var user identity.User
	var provider string
	var createdAt, lastLogin time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT id, provider, provider_sub, email, name, avatar_url, created_at, last_login_at
		 FROM users WHERE id=$1`, id).Scan(
		&user.ID, &provider, &user.ProviderSub, &user.Email,
		&user.Name, &user.AvatarURL, &createdAt, &lastLogin)
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.User{}, service.ErrNotFound
	}
	if err != nil {
		return identity.User{}, MapStoreError(fmt.Errorf("select user %q: %w", id, err))
	}
	user.Provider = identity.Provider(provider)
	user.CreatedAt = createdAt
	user.LastLoginAt = lastLogin
	return user, nil
}
