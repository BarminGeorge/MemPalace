package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
)

type UserRepo struct{ pool *pgxpool.Pool }

func NewUser(pool *pgxpool.Pool) *UserRepo { return &UserRepo{pool: pool} }

func (r *UserRepo) Upsert(user identity.User) (identity.User, error) {
	ctx := context.Background()
	var existingID string
	err := r.pool.QueryRow(ctx,
		`SELECT id FROM users WHERE provider=$1 AND provider_sub=$2`,
		string(user.Provider), user.ProviderSub).Scan(&existingID)
	if err == nil {
		_, err = r.pool.Exec(ctx,
			`UPDATE users SET email=$1, name=$2, avatar_url=$3, last_login_at=$4 WHERE id=$5`,
			user.Email, user.Name, user.AvatarURL, user.LastLoginAt, existingID)
		if err != nil {
			return identity.User{}, err
		}
		return r.GetByID(existingID)
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO users (id, provider, provider_sub, email, name, avatar_url, created_at, last_login_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		user.ID, string(user.Provider), user.ProviderSub, user.Email,
		user.Name, user.AvatarURL, user.CreatedAt, user.LastLoginAt)
	if err != nil {
		return identity.User{}, err
	}
	return user, nil
}

func (r *UserRepo) GetByID(id string) (identity.User, error) {
	var user identity.User
	var provider string
	var createdAt, lastLogin time.Time
	err := r.pool.QueryRow(context.Background(),
		`SELECT id, provider, provider_sub, email, name, avatar_url, created_at, last_login_at
		 FROM users WHERE id=$1`, id).Scan(
		&user.ID, &provider, &user.ProviderSub, &user.Email,
		&user.Name, &user.AvatarURL, &createdAt, &lastLogin)
	if err != nil {
		return identity.User{}, service.ErrNotFound
	}
	user.Provider = identity.Provider(provider)
	user.CreatedAt = createdAt
	user.LastLoginAt = lastLogin
	return user, nil
}
