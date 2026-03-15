package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vitaliimykhailov048/deploypilot/internal/model"
)

type fakeRepo struct {
	flags map[string]model.FlagWithEnvs
	envs  map[string]map[string]model.FlagEnv

	createErr error
	getErr    error
	updateErr error
	deleteErr error
	setEnvErr error
	getEnvErr error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		flags: map[string]model.FlagWithEnvs{},
		envs:  map[string]map[string]model.FlagEnv{},
	}
}

func (r *fakeRepo) Create(_ context.Context, f model.Flag) (model.Flag, error) {
	if r.createErr != nil {
		return model.Flag{}, r.createErr
	}
	if _, ok := r.flags[f.Key]; ok {
		return model.Flag{}, model.ErrAlreadyExists
	}
	f.ID = int64(len(r.flags) + 1)
	f.CreatedAt = time.Now()
	f.UpdatedAt = f.CreatedAt
	r.flags[f.Key] = model.FlagWithEnvs{Flag: f}
	return f, nil
}

func (r *fakeRepo) Get(_ context.Context, key string) (model.FlagWithEnvs, error) {
	if r.getErr != nil {
		return model.FlagWithEnvs{}, r.getErr
	}
	f, ok := r.flags[key]
	if !ok {
		return model.FlagWithEnvs{}, model.ErrNotFound
	}
	return f, nil
}

func (r *fakeRepo) List(_ context.Context) ([]model.Flag, error) {
	out := make([]model.Flag, 0, len(r.flags))
	for _, f := range r.flags {
		out = append(out, f.Flag)
	}
	return out, nil
}

func (r *fakeRepo) Update(_ context.Context, key, description string, defaultEnabled bool) (model.Flag, error) {
	if r.updateErr != nil {
		return model.Flag{}, r.updateErr
	}
	f, ok := r.flags[key]
	if !ok {
		return model.Flag{}, model.ErrNotFound
	}
	f.Description = description
	f.DefaultEnabled = defaultEnabled
	f.UpdatedAt = time.Now()
	r.flags[key] = f
	return f.Flag, nil
}

func (r *fakeRepo) Delete(_ context.Context, key string) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	if _, ok := r.flags[key]; !ok {
		return model.ErrNotFound
	}
	delete(r.flags, key)
	delete(r.envs, key)
	return nil
}

func (r *fakeRepo) SetEnv(_ context.Context, key, env string, enabled bool) (model.FlagEnv, error) {
	if r.setEnvErr != nil {
		return model.FlagEnv{}, r.setEnvErr
	}
	if _, ok := r.flags[key]; !ok {
		return model.FlagEnv{}, model.ErrNotFound
	}
	if r.envs[key] == nil {
		r.envs[key] = map[string]model.FlagEnv{}
	}
	e := model.FlagEnv{Environment: env, Enabled: enabled, UpdatedAt: time.Now()}
	r.envs[key][env] = e
	return e, nil
}

func (r *fakeRepo) GetEnv(_ context.Context, key, env string) (model.FlagEnv, bool, error) {
	if r.getEnvErr != nil {
		return model.FlagEnv{}, false, r.getEnvErr
	}
	if m, ok := r.envs[key]; ok {
		if e, ok := m[env]; ok {
			return e, true, nil
		}
	}
	return model.FlagEnv{}, false, nil
}

func TestCreate_NormalizesAndValidatesKey(t *testing.T) {
	repo := newFakeRepo()
	s := New(repo)

	f, err := s.Create(context.Background(), "  My-Flag  ", " hello ", true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if f.Key != "my-flag" {
		t.Errorf("key not normalized, got %q", f.Key)
	}
	if f.Description != "hello" {
		t.Errorf("description not trimmed, got %q", f.Description)
	}
	if !f.DefaultEnabled {
		t.Errorf("default_enabled lost")
	}
}

func TestCreate_RejectsInvalidKey(t *testing.T) {
	s := New(newFakeRepo())
	_, err := s.Create(context.Background(), "Bad Key!", "", false)
	if !errors.Is(err, model.ErrInvalidKey) {
		t.Fatalf("want ErrInvalidKey, got %v", err)
	}
}

func TestCreate_DuplicateBubblesUp(t *testing.T) {
	s := New(newFakeRepo())
	ctx := context.Background()
	if _, err := s.Create(ctx, "dup", "", false); err != nil {
		t.Fatalf("first: %v", err)
	}
	_, err := s.Create(ctx, "dup", "", false)
	if !errors.Is(err, model.ErrAlreadyExists) {
		t.Fatalf("want ErrAlreadyExists, got %v", err)
	}
}

func TestResolve_UsesEnvOverride(t *testing.T) {
	repo := newFakeRepo()
	s := New(repo)
	ctx := context.Background()

	if _, err := s.Create(ctx, "feature-x", "", false); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.SetEnv(ctx, "feature-x", "prod", true); err != nil {
		t.Fatalf("set env: %v", err)
	}

	got, err := s.Resolve(ctx, "feature-x", "prod")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if !got {
		t.Errorf("expected enabled=true from prod override")
	}
}

func TestResolve_FallsBackToDefault(t *testing.T) {
	repo := newFakeRepo()
	s := New(repo)
	ctx := context.Background()

	if _, err := s.Create(ctx, "feature-y", "", true); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := s.Resolve(ctx, "feature-y", "stage")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if !got {
		t.Errorf("expected fallback to default=true")
	}
}

func TestResolve_UnknownFlagIsNotFound(t *testing.T) {
	s := New(newFakeRepo())
	_, err := s.Resolve(context.Background(), "nope", "dev")
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestSetEnv_RejectsInvalidEnv(t *testing.T) {
	repo := newFakeRepo()
	s := New(repo)
	ctx := context.Background()
	if _, err := s.Create(ctx, "ok", "", false); err != nil {
		t.Fatal(err)
	}
	_, err := s.SetEnv(ctx, "ok", "BAD ENV", true)
	if !errors.Is(err, model.ErrInvalidEnv) {
		t.Fatalf("want ErrInvalidEnv, got %v", err)
	}
}

func TestDelete_PropagatesNotFound(t *testing.T) {
	s := New(newFakeRepo())
	err := s.Delete(context.Background(), "missing")
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
