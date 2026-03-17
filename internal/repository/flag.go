package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vitaliimykhailov048/deploypilot/internal/model"
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

type FlagRepo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *FlagRepo {
	return &FlagRepo{pool: pool}
}

func (r *FlagRepo) Create(ctx context.Context, f model.Flag) (model.Flag, error) {
	const q = `
		INSERT INTO flags (key, description, default_enabled)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, q, f.Key, f.Description, f.DefaultEnabled).
		Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return model.Flag{}, model.ErrAlreadyExists
		}
		return model.Flag{}, fmt.Errorf("insert flag: %w", err)
	}
	return f, nil
}

func (r *FlagRepo) Get(ctx context.Context, key string) (model.FlagWithEnvs, error) {
	const flagQ = `
		SELECT id, key, description, default_enabled, created_at, updated_at
		FROM flags WHERE key = $1`

	var f model.FlagWithEnvs
	err := r.pool.QueryRow(ctx, flagQ, key).Scan(
		&f.ID, &f.Key, &f.Description, &f.DefaultEnabled, &f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.FlagWithEnvs{}, model.ErrNotFound
		}
		return model.FlagWithEnvs{}, fmt.Errorf("select flag: %w", err)
	}

	const envQ = `
		SELECT environment, enabled, updated_at
		FROM flag_environments
		WHERE flag_id = $1
		ORDER BY environment`
	rows, err := r.pool.Query(ctx, envQ, f.ID)
	if err != nil {
		return model.FlagWithEnvs{}, fmt.Errorf("select envs: %w", err)
	}
	defer rows.Close()

	envs := make([]model.FlagEnv, 0)
	for rows.Next() {
		var e model.FlagEnv
		if err := rows.Scan(&e.Environment, &e.Enabled, &e.UpdatedAt); err != nil {
			return model.FlagWithEnvs{}, fmt.Errorf("scan env: %w", err)
		}
		envs = append(envs, e)
	}
	if err := rows.Err(); err != nil {
		return model.FlagWithEnvs{}, fmt.Errorf("rows: %w", err)
	}
	f.Environments = envs
	return f, nil
}

func (r *FlagRepo) List(ctx context.Context) ([]model.Flag, error) {
	const q = `
		SELECT id, key, description, default_enabled, created_at, updated_at
		FROM flags ORDER BY key`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select flags: %w", err)
	}
	defer rows.Close()

	out := make([]model.Flag, 0)
	for rows.Next() {
		var f model.Flag
		if err := rows.Scan(&f.ID, &f.Key, &f.Description, &f.DefaultEnabled, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan flag: %w", err)
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return out, nil
}

func (r *FlagRepo) Update(ctx context.Context, key, description string, defaultEnabled bool) (model.Flag, error) {
	const q = `
		UPDATE flags
		SET description = $2, default_enabled = $3, updated_at = NOW()
		WHERE key = $1
		RETURNING id, key, description, default_enabled, created_at, updated_at`
	var f model.Flag
	err := r.pool.QueryRow(ctx, q, key, description, defaultEnabled).Scan(
		&f.ID, &f.Key, &f.Description, &f.DefaultEnabled, &f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Flag{}, model.ErrNotFound
		}
		return model.Flag{}, fmt.Errorf("update flag: %w", err)
	}
	return f, nil
}

func (r *FlagRepo) Delete(ctx context.Context, key string) error {
	const q = `DELETE FROM flags WHERE key = $1`
	tag, err := r.pool.Exec(ctx, q, key)
	if err != nil {
		return fmt.Errorf("delete flag: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *FlagRepo) SetEnv(ctx context.Context, key, environment string, enabled bool) (model.FlagEnv, error) {
	const q = `
		INSERT INTO flag_environments (flag_id, environment, enabled, updated_at)
		SELECT f.id, $2, $3, NOW() FROM flags f WHERE f.key = $1
		ON CONFLICT (flag_id, environment) DO UPDATE
		SET enabled = EXCLUDED.enabled, updated_at = NOW()
		RETURNING environment, enabled, updated_at`

	var e model.FlagEnv
	err := r.pool.QueryRow(ctx, q, key, environment, enabled).Scan(&e.Environment, &e.Enabled, &e.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.FlagEnv{}, model.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
			return model.FlagEnv{}, model.ErrNotFound
		}
		return model.FlagEnv{}, fmt.Errorf("upsert env: %w", err)
	}
	return e, nil
}

func (r *FlagRepo) GetEnv(ctx context.Context, key, environment string) (model.FlagEnv, bool, error) {
	const q = `
		SELECT fe.environment, fe.enabled, fe.updated_at
		FROM flag_environments fe
		JOIN flags f ON f.id = fe.flag_id
		WHERE f.key = $1 AND fe.environment = $2`

	var e model.FlagEnv
	err := r.pool.QueryRow(ctx, q, key, environment).Scan(&e.Environment, &e.Enabled, &e.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.FlagEnv{}, false, nil
		}
		return model.FlagEnv{}, false, fmt.Errorf("select env: %w", err)
	}
	return e, true, nil
}

func (r *FlagRepo) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return r.pool.Ping(ctx)
}
