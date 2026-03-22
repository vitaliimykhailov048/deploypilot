package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/vitaliimykhailov048/deploypilot/internal/metrics"
)

type Deps struct {
	Logger     *slog.Logger
	Flags      *FlagHandler
	Health     *HealthHandler
	AdminToken string
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(requestLogger(d.Logger))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))
	r.Use(metrics.Middleware(routeOf))

	r.Get("/healthz", d.Health.Live)
	r.Get("/readyz", d.Health.Ready)
	r.Method(http.MethodGet, "/metrics", promhttp.Handler())

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/flags", func(r chi.Router) {
			r.Get("/", d.Flags.List)
			r.Post("/", d.Flags.Create)
			r.Get("/{key}", d.Flags.Get)
			r.Put("/{key}", d.Flags.Update)
			r.Delete("/{key}", d.Flags.Delete)
			r.Get("/{key}/environments/{env}", d.Flags.GetEnv)
			r.Put("/{key}/environments/{env}", d.Flags.SetEnv)
		})
	})

	r.Route("/admin", func(r chi.Router) {
		r.Use(adminAuth(d.AdminToken))
		r.Post("/flags/{key}/reset", d.Flags.AdminReset)
	})

	return r
}

func routeOf(r *http.Request) string {
	if rc := chi.RouteContext(r.Context()); rc != nil && rc.RoutePattern() != "" {
		return rc.RoutePattern()
	}
	return r.URL.Path
}
