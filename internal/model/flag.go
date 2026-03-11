package model

import (
	"errors"
	"regexp"
	"time"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrInvalidKey    = errors.New("invalid flag key")
	ErrInvalidEnv    = errors.New("invalid environment")
)

var (
	keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_\-\.]{0,63}$`)
	envPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_\-]{0,31}$`)
)

type Flag struct {
	ID             int64     `json:"id"`
	Key            string    `json:"key"`
	Description    string    `json:"description"`
	DefaultEnabled bool      `json:"default_enabled"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type FlagEnv struct {
	Environment string    `json:"environment"`
	Enabled     bool      `json:"enabled"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FlagWithEnvs struct {
	Flag
	Environments []FlagEnv `json:"environments"`
}

func ValidateKey(k string) error {
	if !keyPattern.MatchString(k) {
		return ErrInvalidKey
	}
	return nil
}

func ValidateEnv(e string) error {
	if !envPattern.MatchString(e) {
		return ErrInvalidEnv
	}
	return nil
}
