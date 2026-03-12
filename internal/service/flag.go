package service

import (
	"context"
	"strings"

	"github.com/vitaliimykhailov048/deploypilot/internal/model"
)

type Repo interface {
	Create(ctx context.Context, f model.Flag) (model.Flag, error)
	Get(ctx context.Context, key string) (model.FlagWithEnvs, error)
	List(ctx context.Context) ([]model.Flag, error)
	Update(ctx context.Context, key, description string, defaultEnabled bool) (model.Flag, error)
	Delete(ctx context.Context, key string) error
	SetEnv(ctx context.Context, key, environment string, enabled bool) (model.FlagEnv, error)
	GetEnv(ctx context.Context, key, environment string) (model.FlagEnv, bool, error)
}

type FlagService struct {
	repo Repo
}

func New(r Repo) *FlagService {
	return &FlagService{repo: r}
}

func (s *FlagService) Create(ctx context.Context, key, description string, defaultEnabled bool) (model.Flag, error) {
	key = strings.TrimSpace(strings.ToLower(key))
	if err := model.ValidateKey(key); err != nil {
		return model.Flag{}, err
	}
	return s.repo.Create(ctx, model.Flag{
		Key:            key,
		Description:    strings.TrimSpace(description),
		DefaultEnabled: defaultEnabled,
	})
}

func (s *FlagService) Get(ctx context.Context, key string) (model.FlagWithEnvs, error) {
	if err := model.ValidateKey(key); err != nil {
		return model.FlagWithEnvs{}, err
	}
	return s.repo.Get(ctx, key)
}

func (s *FlagService) List(ctx context.Context) ([]model.Flag, error) {
	return s.repo.List(ctx)
}

func (s *FlagService) Update(ctx context.Context, key, description string, defaultEnabled bool) (model.Flag, error) {
	if err := model.ValidateKey(key); err != nil {
		return model.Flag{}, err
	}
	return s.repo.Update(ctx, key, strings.TrimSpace(description), defaultEnabled)
}

func (s *FlagService) Delete(ctx context.Context, key string) error {
	if err := model.ValidateKey(key); err != nil {
		return err
	}
	return s.repo.Delete(ctx, key)
}

func (s *FlagService) SetEnv(ctx context.Context, key, environment string, enabled bool) (model.FlagEnv, error) {
	if err := model.ValidateKey(key); err != nil {
		return model.FlagEnv{}, err
	}
	if err := model.ValidateEnv(environment); err != nil {
		return model.FlagEnv{}, err
	}
	return s.repo.SetEnv(ctx, key, environment, enabled)
}

// Resolve returns whether a flag is enabled for the given environment.
// Falls back to the flag's default when no per-env override exists.
func (s *FlagService) Resolve(ctx context.Context, key, environment string) (bool, error) {
	if err := model.ValidateKey(key); err != nil {
		return false, err
	}
	if err := model.ValidateEnv(environment); err != nil {
		return false, err
	}
	env, ok, err := s.repo.GetEnv(ctx, key, environment)
	if err != nil {
		return false, err
	}
	if ok {
		return env.Enabled, nil
	}
	f, err := s.repo.Get(ctx, key)
	if err != nil {
		return false, err
	}
	return f.DefaultEnabled, nil
}
