package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/vitaliimykhailov048/deploypilot/internal/metrics"
	"github.com/vitaliimykhailov048/deploypilot/internal/model"
)

type FlagService interface {
	Create(ctx context.Context, key, description string, defaultEnabled bool) (model.Flag, error)
	Get(ctx context.Context, key string) (model.FlagWithEnvs, error)
	List(ctx context.Context) ([]model.Flag, error)
	Update(ctx context.Context, key, description string, defaultEnabled bool) (model.Flag, error)
	Delete(ctx context.Context, key string) error
	SetEnv(ctx context.Context, key, environment string, enabled bool) (model.FlagEnv, error)
	Resolve(ctx context.Context, key, environment string) (bool, error)
}

type FlagHandler struct {
	Service FlagService
	Logger  *slog.Logger
}

type flagBody struct {
	Key            string `json:"key"`
	Description    string `json:"description"`
	DefaultEnabled bool   `json:"default_enabled"`
}

type envBody struct {
	Enabled bool `json:"enabled"`
}

type resolveResponse struct {
	Key         string `json:"key"`
	Environment string `json:"environment"`
	Enabled     bool   `json:"enabled"`
}

func (h *FlagHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body flagBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	f, err := h.Service.Create(r.Context(), body.Key, body.Description, body.DefaultEnabled)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (h *FlagHandler) Get(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	f, err := h.Service.Get(r.Context(), key)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (h *FlagHandler) List(w http.ResponseWriter, r *http.Request) {
	flags, err := h.Service.List(r.Context())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"flags": flags})
}

func (h *FlagHandler) Update(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	var body flagBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	f, err := h.Service.Update(r.Context(), key, body.Description, body.DefaultEnabled)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (h *FlagHandler) Delete(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if err := h.Service.Delete(r.Context(), key); err != nil {
		h.writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *FlagHandler) SetEnv(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	env := chi.URLParam(r, "env")
	var body envBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	e, err := h.Service.SetEnv(r.Context(), key, env, body.Enabled)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *FlagHandler) GetEnv(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	env := chi.URLParam(r, "env")
	enabled, err := h.Service.Resolve(r.Context(), key, env)
	if err != nil {
		metrics.FlagResolutions.WithLabelValues(env, "error").Inc()
		h.writeServiceError(w, err)
		return
	}
	if enabled {
		metrics.FlagResolutions.WithLabelValues(env, "enabled").Inc()
	} else {
		metrics.FlagResolutions.WithLabelValues(env, "disabled").Inc()
	}
	writeJSON(w, http.StatusOK, resolveResponse{Key: key, Environment: env, Enabled: enabled})
}

// AdminReset clears any per-env override for a flag, falling back to default.
func (h *FlagHandler) AdminReset(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	env := r.URL.Query().Get("env")
	if env == "" {
		writeError(w, http.StatusBadRequest, "env query param required")
		return
	}
	f, err := h.Service.Get(r.Context(), key)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	if _, err := h.Service.SetEnv(r.Context(), key, env, f.DefaultEnabled); err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"key":         key,
		"environment": env,
		"enabled":     f.DefaultEnabled,
		"reset":       true,
	})
}

func (h *FlagHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, model.ErrAlreadyExists):
		writeError(w, http.StatusConflict, "already exists")
	case errors.Is(err, model.ErrInvalidKey):
		writeError(w, http.StatusBadRequest, "invalid flag key")
	case errors.Is(err, model.ErrInvalidEnv):
		writeError(w, http.StatusBadRequest, "invalid environment")
	default:
		if h.Logger != nil {
			h.Logger.Error("service", slog.Any("err", err))
		}
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
