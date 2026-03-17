package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vitaliimykhailov048/deploypilot/internal/model"
)

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func resetSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	_, err := pool.Exec(ctx, `TRUNCATE flag_environments, flags RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func TestFlagRepo_CreateGetUpdateDelete(t *testing.T) {
	pool := newPool(t)
	resetSchema(t, pool)
	repo := New(pool)
	ctx := context.Background()

	created, err := repo.Create(ctx, model.Flag{Key: "checkout-v2", Description: "new checkout", DefaultEnabled: false})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Errorf("expected id to be set")
	}

	if _, err := repo.Create(ctx, model.Flag{Key: "checkout-v2"}); !errors.Is(err, model.ErrAlreadyExists) {
		t.Errorf("expected ErrAlreadyExists on dup, got %v", err)
	}

	fetched, err := repo.Get(ctx, "checkout-v2")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if fetched.Key != created.Key {
		t.Errorf("key mismatch: %q vs %q", fetched.Key, created.Key)
	}
	if len(fetched.Environments) != 0 {
		t.Errorf("expected empty envs, got %d", len(fetched.Environments))
	}

	updated, err := repo.Update(ctx, "checkout-v2", "rolled out", true)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if !updated.DefaultEnabled || updated.Description != "rolled out" {
		t.Errorf("update did not persist fields: %+v", updated)
	}

	if err := repo.Delete(ctx, "checkout-v2"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(ctx, "checkout-v2"); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestFlagRepo_SetEnvUpsert(t *testing.T) {
	pool := newPool(t)
	resetSchema(t, pool)
	repo := New(pool)
	ctx := context.Background()

	if _, err := repo.Create(ctx, model.Flag{Key: "ab-test", DefaultEnabled: false}); err != nil {
		t.Fatalf("create: %v", err)
	}

	first, err := repo.SetEnv(ctx, "ab-test", "prod", true)
	if err != nil {
		t.Fatalf("set env (insert): %v", err)
	}
	if !first.Enabled {
		t.Errorf("expected enabled=true on insert")
	}

	second, err := repo.SetEnv(ctx, "ab-test", "prod", false)
	if err != nil {
		t.Fatalf("set env (update): %v", err)
	}
	if second.Enabled {
		t.Errorf("expected enabled=false after update")
	}

	got, ok, err := repo.GetEnv(ctx, "ab-test", "prod")
	if err != nil {
		t.Fatalf("get env: %v", err)
	}
	if !ok || got.Enabled {
		t.Errorf("expected enabled=false, ok=true; got ok=%v enabled=%v", ok, got.Enabled)
	}

	if _, _, err := repo.GetEnv(ctx, "ab-test", "stage"); err != nil {
		t.Errorf("get missing env should not error, got %v", err)
	}

	if _, err := repo.SetEnv(ctx, "missing-flag", "prod", true); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("expected ErrNotFound for unknown flag, got %v", err)
	}
}

func TestFlagRepo_GetIncludesEnvs(t *testing.T) {
	pool := newPool(t)
	resetSchema(t, pool)
	repo := New(pool)
	ctx := context.Background()

	if _, err := repo.Create(ctx, model.Flag{Key: "multi", DefaultEnabled: false}); err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, env := range []string{"dev", "stage", "prod"} {
		if _, err := repo.SetEnv(ctx, "multi", env, env == "prod"); err != nil {
			t.Fatalf("set env %s: %v", env, err)
		}
	}

	got, err := repo.Get(ctx, "multi")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.Environments) != 3 {
		t.Fatalf("expected 3 envs, got %d", len(got.Environments))
	}
	for _, e := range got.Environments {
		if e.Environment == "prod" && !e.Enabled {
			t.Errorf("prod expected enabled")
		}
	}
}
