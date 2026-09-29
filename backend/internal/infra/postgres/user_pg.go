package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

// UserRepo implements service.UserStore.
type UserRepo struct{ pool *pgxpool.Pool }

// NewUser wires a UserRepo.
func NewUser(pool *pgxpool.Pool) *UserRepo { return &UserRepo{pool: pool} }

// Upsert inserts the user or refreshes profile fields when the
// (provider, provider_sub) pair already exists.
func (r *UserRepo) Upsert(user domain.User) (domain.User, error) {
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
			return domain.User{}, err
		}
		return r.GetByID(existingID)
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO users (id, provider, provider_sub, email, name, avatar_url, created_at, last_login_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		user.ID, string(user.Provider), user.ProviderSub, user.Email,
		user.Name, user.AvatarURL, user.CreatedAt, user.LastLoginAt)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

// GetByID loads a user or returns service.ErrNotFound.
func (r *UserRepo) GetByID(id string) (domain.User, error) {
	var user domain.User
	var provider string
	var createdAt, lastLogin time.Time
	err := r.pool.QueryRow(context.Background(),
		`SELECT id, provider, provider_sub, email, name, avatar_url, created_at, last_login_at
		 FROM users WHERE id=$1`, id).Scan(
		&user.ID, &provider, &user.ProviderSub, &user.Email,
		&user.Name, &user.AvatarURL, &createdAt, &lastLogin)
	if err != nil {
		return domain.User{}, service.ErrNotFound
	}
	user.Provider = domain.Provider(provider)
	user.CreatedAt = createdAt
	user.LastLoginAt = lastLogin
	return user, nil
}
