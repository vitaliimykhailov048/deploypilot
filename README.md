# deploypilot

A small feature-flag service in Go. Define flags, toggle them per environment,
scrape Prometheus metrics, ship it in a container.

<!-- screenshot/diagram placeholder — replace with deploypilot-arch.png -->

## What it does

- CRUD for feature flags backed by Postgres
- Per-environment overrides (`dev`, `stage`, `prod`, whatever you name)
- Resolve endpoint: given a flag key + environment, returns the effective value
- Admin endpoint to reset an environment to a flag's default (bearer-token auth)
- `/metrics` (Prometheus), `/healthz` (liveness), `/readyz` (readiness with DB ping)
- Structured JSON logs via `log/slog`
- Graceful shutdown on SIGTERM/SIGINT with a configurable timeout

It's intentionally small — one binary, one database, ~1k LOC. Use it as a
reference or as the start of something bigger.

## Architecture

```
HTTP (chi) ──► handler ──► service ──► repository ──► pgx ──► Postgres
                  │
                  └──► prometheus middleware ──► /metrics
```

- `cmd/deploypilot` — `main.go`, wiring + shutdown
- `internal/config` — env-driven config (`DATABASE_URL`, `HTTP_ADDR`, ...)
- `internal/handler` — chi router, middlewares, JSON request/response
- `internal/service` — business rules: validation, key normalization, resolve
- `internal/repository` — pgx queries, error mapping
- `internal/model` — types + validation regex + sentinel errors
- `internal/metrics` — Prometheus counters and histograms
- `migrations/` — plain SQL, applied via psql or your migration tool of choice
- `deploy/k8s` + `deploy/helm` — manifests + Helm chart
- `terraform/` — RDS + ECR skeleton

## Stack

Go 1.24, chi, pgx/v5, Prometheus client, slog, Postgres 16, Docker, Kubernetes,
Helm, Terraform (AWS), GitHub Actions, golangci-lint.

## Run it

With docker-compose (DB + app):

```
docker compose up --build
curl localhost:8080/healthz
```

Locally against the compose DB:

```
docker compose up -d db
make migrate
make run
```

## API

```
GET    /healthz
GET    /readyz
GET    /metrics

GET    /api/v1/flags
POST   /api/v1/flags
GET    /api/v1/flags/{key}
PUT    /api/v1/flags/{key}
DELETE /api/v1/flags/{key}

GET    /api/v1/flags/{key}/environments/{env}    # resolve effective value
PUT    /api/v1/flags/{key}/environments/{env}    # set override

POST   /admin/flags/{key}/reset?env=prod         # bearer token required
```

Examples:

```
# create a flag
curl -X POST localhost:8080/api/v1/flags \
  -H 'content-type: application/json' \
  -d '{"key":"checkout-v2","description":"new checkout flow","default_enabled":false}'

# enable for staging only
curl -X PUT localhost:8080/api/v1/flags/checkout-v2/environments/stage \
  -H 'content-type: application/json' \
  -d '{"enabled":true}'

# resolve
curl localhost:8080/api/v1/flags/checkout-v2/environments/stage
# {"key":"checkout-v2","environment":"stage","enabled":true}

# admin reset (drops back to default)
curl -X POST 'localhost:8080/admin/flags/checkout-v2/reset?env=stage' \
  -H 'Authorization: Bearer dev-token'
```

## Tests

```
make test                 # unit tests
make test-integration     # repo tests against a real Postgres
                          # set TEST_DATABASE_URL=postgres://...
```

CI runs vet, golangci-lint, unit + integration tests, and a release build on
every push and PR (see `.github/workflows/ci.yml`).

## Config

| Env var                   | Default              | Notes                                |
|---------------------------|----------------------|--------------------------------------|
| `DATABASE_URL`            | _required_           | pgx-compatible Postgres URL          |
| `HTTP_ADDR`               | `:8080`              |                                      |
| `LOG_LEVEL`               | `info`               | debug / info / warn / error          |
| `APP_ENV`                 | `dev`                | tag for logs                         |
| `SHUTDOWN_TIMEOUT_SECONDS`| `15`                 |                                      |
| `ADMIN_TOKEN`             | _empty (disabled)_   | bearer token for `/admin/*`          |

## Deploy

Plain manifests:

```
kubectl apply -f deploy/k8s/
```

Helm:

```
helm install deploypilot deploy/helm/deploypilot \
  --set image.tag=v0.1.0 \
  --set-string secret.databaseUrl="postgres://..." \
  --set-string secret.adminToken="..."
```

Terraform module under `terraform/` provisions an RDS instance and an ECR repo
to point the chart at. See `terraform/README.md`.

## License

MIT.
