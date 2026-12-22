// Package ydbstore persists anonymous trainer rounds in YDB.
package ydbstore

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"

	"github.com/ydb-platform/ydb-go-sdk/v3"

	"mempalace/internal/domain/game"
	"mempalace/internal/service"
)

//go:embed schema.yql
var schema string

type Store struct {
	driver *ydb.Driver
	db     *sql.DB
}

func Open(ctx context.Context, dsn string, options ...ydb.Option) (*Store, error) {
	driver, err := ydb.Open(ctx, dsn, options...)
	if err != nil {
		return nil, err
	}
	connector, err := ydb.Connector(driver, ydb.WithQueryService(true))
	if err != nil {
		_ = driver.Close(ctx)
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(2)
	return &Store{driver: driver, db: db}, nil
}

func (s *Store) Close() {
	_ = s.db.Close()
	_ = s.driver.Close(context.Background())
}

func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, schema)
	return err
}

func (s *Store) Save(ctx context.Context, round game.Round) error {
	payload, err := json.Marshal(round)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		DECLARE $id AS Utf8;
		DECLARE $payload AS Utf8;
		INSERT INTO rounds (id, payload, created_at)
		VALUES ($id, $payload, CurrentUtcTimestamp());`,
		sql.Named("id", round.ID), sql.Named("payload", string(payload)))
	return err
}

func (s *Store) Get(ctx context.Context, id string) (game.Round, error) {
	var (
		payload string
		checked sql.NullTime
		round   game.Round
	)
	err := s.db.QueryRowContext(ctx, `
		DECLARE $id AS Utf8;
		SELECT payload, checked_at FROM rounds WHERE id = $id;`,
		sql.Named("id", id)).Scan(&payload, &checked)
	if errors.Is(err, sql.ErrNoRows) {
		return round, service.ErrNotFound
	}
	if err != nil {
		return round, err
	}
	if err := json.Unmarshal([]byte(payload), &round); err != nil {
		return game.Round{}, err
	}
	if checked.Valid {
		round.CheckedAt = &checked.Time
	}
	return round, nil
}

func (s *Store) MarkChecked(ctx context.Context, id string) error {
	var updatedID string
	err := s.db.QueryRowContext(ctx, `
		DECLARE $id AS Utf8;
		UPDATE rounds SET checked_at = CurrentUtcTimestamp()
		WHERE id = $id AND checked_at IS NULL
		RETURNING id;`, sql.Named("id", id)).Scan(&updatedID)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrNotFound
	}
	return err
}
