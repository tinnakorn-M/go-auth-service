# Travel Together API Developer Onboarding

## Goal

This guide is for the next developer who opens the repository and needs to run, understand, debug, and extend the backend safely.

If you only have 15 minutes, read these in order:

1. `README.md`
2. `docs/architecture.md`
3. `internal/bootstrap/app.go`
4. the module you plan to change

## Prerequisites

Install these first:

- Go 1.25+
- Docker and Docker Compose
- PostgreSQL if you want to run without Docker
- Redis only if you want to test cache-backed behavior locally

## First-Time Setup

1. Copy env values.

```bash
cp .env.example .env
```

2. Download Go dependencies.

```bash
go mod download
go run ./cmd/migrate
```

3. Start the stack.

Option A: run everything with Docker.

```bash
docker compose up --build
```

Option B: run infra separately, then run the API locally.

```bash
docker compose up db redis prometheus
```

Then in another terminal:

```bash
go run ./cmd/server
```

## What Starts Where

- API entrypoint: `cmd/server/main.go`
- production migration entrypoint: `cmd/migrate/main.go`
- Dependency wiring: `internal/bootstrap/app.go`
- PostgreSQL schema: `migrations/001_initial_schema.sql`
- GORM automigrate: `internal/database/migrate.go`
- Integration test: `test/api_integration_test.go`

## Default URLs

- API: `http://localhost:8080`
- Nginx: `http://localhost`
- Prometheus: `http://localhost:9090`
- Health: `http://localhost:8080/healthz`
- Metrics: `http://localhost:8080/metrics`

## Fast Repository Tour

### `cmd/server`

Contains the process entrypoint, HTTP server startup, and graceful shutdown.

### `internal/bootstrap`

Best place to understand the whole app quickly. This file shows:

- what dependencies exist
- which middleware runs
- which routes are public or protected
- which concrete repositories and services are in use

### `internal/modules`

This is where most business work happens. Each module is organized around a feature.

Use this rule of thumb:

- change request or response behavior: start in handler
- change business rules: start in service
- change query behavior or persistence: start in repository

### `internal/shared`

Use shared components before adding new utility code elsewhere.

Look here for:

- auth and JWT
- cache integration
- middleware
- pagination helpers
- response shapes
- app-level errors

## Recommended Reading Order By Task

If you need to change auth:

1. `internal/modules/auth/handler.go`
2. `internal/modules/auth/service.go`
3. `internal/shared/authn/jwt.go`
4. `internal/repository/user_repository.go`

If you need to change trips or itinerary:

1. `internal/modules/trip/handler.go`
2. `internal/modules/trip/service.go`
3. `internal/repository/trip_repository.go`
4. `internal/domain/models.go`

If you need to change expenses or balances:

1. `internal/modules/expense/handler.go`
2. `internal/modules/expense/service.go`
3. `internal/repository/expense_repository.go`
4. `internal/modules/expense/service_test.go`

If you need to change profile or uploads:

1. `internal/modules/profile/handler.go`
2. `internal/modules/profile/service.go`
3. `internal/repository/user_repository.go`

If you need to change chat:

1. `internal/modules/chat/handler.go`
2. `internal/modules/chat/service.go`
3. `internal/repository/chat_repository.go`

## Standard Change Workflow

Use this flow for almost every backend change:

1. Identify the module that owns the behavior.
2. Start from the service if the change is business logic.
3. Update repository methods only if data access needs to change.
4. Update handler validation if request or response shape changes.
5. Add or update tests.
6. Run formatting and tests.
7. Update docs if the API contract or developer workflow changed.

## Validation Command

Run this before opening a PR or handing off the branch:

```bash
go mod tidy
gofmt -w $(find . -name '*.go' -not -path './build/*')
go test ./...
```

## Current Middleware Stack

The API currently runs these cross-cutting concerns:

- recovery
- request ID generation
- structured logging
- centralized error handling
- in-memory rate limiting
- Prometheus metrics
- JWT auth on protected routes

When debugging, check middleware interactions before assuming the handler is wrong.

## Environment Variables You Will Touch Most Often

- `APP_PORT`
- `BASE_URL`
- `DB_HOST`
- `DB_PORT`
- `DB_USER`
- `DB_PASSWORD`
- `DB_NAME`
- `ACCESS_TOKEN_SECRET`
- `REFRESH_TOKEN_SECRET`
- `UPLOAD_DIR`
- `REDIS_ADDR`
- `PROMETHEUS_ENABLED`
- `LOG_LEVEL`

When adding new env vars:

1. add them to `internal/config/config.go`
2. add them to `.env.example`
3. mention them in `README.md` if they affect local setup or deployment

## How To Add A New Endpoint

Example checklist:

1. Add request binding and response mapping in the module handler.
2. Add or extend the service method.
3. Add repository methods if persistence changes.
4. Register the route in `internal/bootstrap/app.go`.
5. Add tests.
6. Update `README.md` if it is public-facing.

## How To Add A New Module

If the feature is large enough to deserve a new module:

1. Create `internal/modules/<feature>/handler.go`
2. Create `internal/modules/<feature>/service.go`
3. Add repository methods or a new repository file under `internal/repository`
4. Add domain models only if the data concept is shared across modules
5. Wire repositories, service, and handler in `internal/bootstrap/app.go`
6. Add tests under module unit tests and `test/` integration flow if it has an HTTP endpoint

## How To Debug Common Problems

### API does not start

Check:

- `.env` values
- PostgreSQL connectivity
- whether the selected port is already in use
- logs from `cmd/server/main.go` startup path

### Auth always returns unauthorized

Check:

- `Authorization: Bearer <token>` header format
- access token secret and refresh token secret values
- whether the route is under the protected group
- token parsing logic in `internal/shared/authn/jwt.go`

### Balance result looks wrong

Check:

- member list for the trip
- equal vs custom split mode
- expense split rows persisted in the database
- completed settlements already applied to the trip
- unit tests in `internal/modules/expense/service_test.go`

### Trip cache looks stale

Check mutation paths in:

- trip join
- trip leave
- itinerary create/update/delete

If a new write path is added, make sure related cache keys are invalidated.

### Avatar upload works locally but not in container deployment

Check:

- `UPLOAD_DIR`
- Docker volume mapping for uploads
- Nginx proxy or static path exposure
- file permissions inside the container

## What To Preserve

These are current design decisions that should not be broken accidentally:

1. Handlers stay thin and transport-focused.
2. Services own business rules.
3. Repositories do persistence only.
4. Refresh tokens are hashed before storage.
5. Protected routes must rely on shared auth middleware.
6. Public docs and env template must stay aligned with runtime behavior.

## Known Improvement Areas

These are reasonable next tasks if you keep developing the service:

1. Move avatar storage to object storage.
2. Replace in-memory rate limiting with Redis-backed or gateway-level limiting.
3. Add ownership transfer for trips.
4. Add formal DB migration tooling instead of relying only on auto-migrate.
5. Add realtime chat via WebSocket or pub/sub.
6. Expand tests for failure cases and permission boundaries.

## Handoff Checklist

Before handing work to the next developer:

1. Run `go run ./cmd/migrate` when bootstrapping a fresh local database or after schema changes.
2. Make sure `go test ./...` passes.
3. Update `README.md` if public setup or API usage changed.
4. Update `docs/architecture.md` if architectural boundaries changed.
5. Update this onboarding guide if the development workflow changed.
6. Mention any new env vars, migrations, or operational dependencies in the PR or release notes.
