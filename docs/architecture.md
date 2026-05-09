# Travel Together API Architecture

## Purpose

This document explains how the service is organized, where responsibilities live, and what rules should be preserved when extending the codebase.

The current backend is a modular Go service for a Travel Together application. It uses Gin for HTTP transport, GORM for persistence, PostgreSQL as the primary database, optional Redis for caching, and Prometheus for metrics.

## High-Level Runtime Flow

1. The process starts in `cmd/server/main.go`.
2. Configuration is loaded from environment variables through `internal/config`.
3. `cmd/migrate` applies SQL migrations before the API starts.
4. `internal/bootstrap/app.go` wires logger, database, repositories, services, handlers, middleware, routes, cache, and observability.
5. The Gin router receives requests and passes them through middleware.
6. Feature handlers validate and map HTTP payloads into service inputs.
7. Services execute business rules and call repositories.
8. Repositories read or write domain entities through GORM.
9. Shared response and error helpers convert internal results into stable HTTP responses.

## Layering Rules

The project follows this dependency direction:

- `handler` depends on `service`
- `service` depends on `repository`, `domain`, and `shared`
- `repository` depends on `domain` and GORM
- `bootstrap` is the only place that should construct concrete implementations and wire dependencies together

What this means in practice:

- Do not put business rules in handlers.
- Do not put HTTP-specific logic in services.
- Do not let repositories know about Gin or transport payloads.
- Prefer keeping cross-cutting concerns in `internal/shared`.

## Current Project Layout

```text
cmd/server
  main entrypoint and graceful shutdown

internal/bootstrap
  dependency injection and route registration

internal/config
  environment config and runtime defaults

internal/database
  postgres connection, health check, SQL migration runner, and test-oriented GORM migration helper

internal/domain
  core entities shared across modules

internal/modules/auth
  register, login, refresh, logout

internal/modules/profile
  profile read/update and avatar upload

internal/modules/trip
  trip creation, membership, itinerary

internal/modules/expense
  expenses, balances, settlements

internal/modules/chat
  trip messages

internal/repository
  GORM-backed repository implementations

internal/shared
  auth, cache, middleware, pagination, responses, app errors

migrations
  SQL schema for PostgreSQL deployment

test
  integration tests
```

## Composition Root

The composition root is `internal/bootstrap/app.go`.

It is responsible for:

- creating the logger
- opening PostgreSQL
- selecting cache implementation: Redis or no-op
- creating repository instances
- creating service instances
- creating handler instances
- registering middleware
- registering public and protected routes
- exposing `/healthz`, `/metrics`, and `/uploads`

When a new feature is added, the expected path is:

1. add domain model if needed
2. add repository interface and implementation
3. add service
4. add handler
5. wire the feature in `internal/bootstrap/app.go`

## Domain Model

The main entity definitions live in `internal/domain/models.go`.

Current entities:

- `User`
- `RefreshToken`
- `Trip`
- `TripMember`
- `ItineraryItem`
- `Expense`
- `ExpenseSplit`
- `Settlement`
- `ChatMessage`

Important domain constants already exist for:

- trip visibility: `public`, `private`
- trip roles: `owner`, `member`
- split modes: `equal`, `custom`
- settlement status: `completed`
- chat message type: `text`

Guideline:

- keep domain structs persistence-friendly and reusable
- keep validation rules that are purely transport-specific out of domain structs

## Feature Modules

### Auth Module

Location: `internal/modules/auth`

Responsibilities:

- register account
- login with email and password
- issue access and refresh tokens
- rotate refresh token
- revoke refresh token on logout

Important implementation details:

- passwords are hashed with bcrypt
- refresh tokens are stored as hashes, not plain values
- token generation is centralized in `internal/shared/authn`
- refresh token persistence keeps user agent and IP metadata

### Profile Module

Location: `internal/modules/profile`

Responsibilities:

- get current user profile
- update current user profile
- upload avatar to local filesystem

Important implementation details:

- avatar files are served from `/uploads`
- current implementation stores avatars on local disk
- profile reads are cacheable

Operational note:

- local filesystem storage is acceptable for development and simple deployments, but object storage is the safer long-term direction if the service scales horizontally

### Trip Module

Location: `internal/modules/trip`

Responsibilities:

- create trip
- list trips with pagination and filtering
- get trip detail
- join trip
- leave trip
- list trip members
- add, list, update, delete itinerary items

Important business rules:

- owner is added automatically when trip is created
- private trips require a valid invite code for joining
- owner cannot leave the trip without ownership transfer support
- itinerary items require membership
- itinerary end time must not be before start time

### Expense Module

Location: `internal/modules/expense`

Responsibilities:

- create expense
- list expenses
- calculate balances
- suggest settlements
- record settlements
- list settlements

Important business rules:

- only trip members can create or view expenses
- `equal` split auto-distributes the remainder across participants
- `custom` split must exactly match the expense total
- balances are derived from expenses, splits, and completed settlements

Current balance algorithm:

- payer gets credited with full expense amount
- each participant is debited by their share amount
- completed settlements offset balances
- settlement suggestions are created by matching creditors with debtors greedily

### Chat Module

Location: `internal/modules/chat`

Responsibilities:

- create trip-scoped text message
- list trip messages with pagination

Important business rules:

- only trip members can create or read chat messages
- current implementation is REST-based, not WebSocket-based

## Shared Components

### App Error

Location: `internal/shared/apperror`

Purpose:

- provide typed application errors with HTTP status code and stable error code
- keep handler code small and consistent

### Response Helpers

Location: `internal/shared/response`

Purpose:

- standardize JSON response shape for success, metadata, and error cases

### Pagination

Location: `internal/shared/pagination`

Purpose:

- parse `page` and `limit`
- clamp invalid values
- build standard pagination metadata

### JWT

Location: `internal/shared/authn`

Purpose:

- generate access and refresh token pairs
- parse and validate token claims
- hash refresh tokens before database persistence

### Cache

Location: `internal/shared/cache`

Purpose:

- define a small cache abstraction
- allow Redis in runtime without coupling feature code directly to the Redis client
- provide `NoopCache` fallback for local or test usage

### Middleware

Location: `internal/shared/middleware`

Current middleware:

- request ID
- structured request logging
- centralized error handling
- auth middleware using access tokens
- rate limiting by client IP
- Prometheus HTTP metrics

Middleware order matters. Current bootstrap order is:

1. recovery
2. request ID
3. logging
4. error handler
5. rate limit
6. metrics
7. protected auth group on `/api/v1`

If this order changes, check side effects on logging, status reporting, and error handling.

## Persistence Strategy

Two persistence definitions exist and serve different purposes:

- `internal/database/migrate.go` is kept for test-oriented GORM setup and lightweight in-memory validation
- `internal/database/sql_migrations.go` plus `cmd/migrate` is the production migration path
- `migrations/001_initial_schema.sql` is the explicit SQL schema for PostgreSQL deployment and operational visibility

Guideline:

- if a schema change is introduced, update both the domain model and the SQL migration strategy consistently
- the API process should not mutate schema at startup

## Configuration Model

Location: `internal/config/config.go`

The config currently supports:

- app identity and environment
- listen port and base URL
- PostgreSQL connection settings
- JWT secrets and TTLs
- rate limit settings
- upload path
- Redis settings
- Prometheus toggle
- log level
- graceful shutdown timeout
- trusted proxies

Guideline:

- add new config values in one place only: `internal/config/config.go` and `.env.example`
- avoid hardcoding environment-specific values in feature modules

## Routing Model

Public routes:

- `/api/v1/auth/*`
- `/healthz`
- `/metrics` if enabled
- `/uploads/*`

Protected routes:

- profile routes
- trip routes
- expense routes
- chat routes

Guideline:

- if a route needs the authenticated user, put it under the protected group in bootstrap
- use the shared auth middleware user ID accessor instead of reparsing claims in handlers

## Testing Strategy

Current tests are split into:

- unit test: `internal/modules/expense/service_test.go`
- integration test: `test/api_integration_test.go`

What is covered now:

- split logic validation
- settlement suggestion logic
- end-to-end happy path across auth, profile, trips, itinerary, expenses, balances, and chat

Suggested next test areas:

- auth refresh and logout edge cases
- private trip invite-code failures
- avatar upload validation failures
- settlement permission and invalid amount cases
- pagination and filtering behavior

## Operational Notes

### Logging

- structured logs use `log/slog`
- output format is JSON in runtime
- request logs include request ID, method, path, status, client IP, and duration

### Metrics

- metrics are exposed at `/metrics`
- request count and latency are instrumented at middleware level

### Rate Limiting

- current limiter is in-memory and keyed by client IP
- this is acceptable for a single instance but not strong enough for a distributed deployment
- if the API is horizontally scaled, move rate limiting to Redis or gateway level

### Caching

Current cache targets include:

- profile reads
- trip details
- balance calculations

Invalidation exists on key mutation paths, but if new write paths are added they must also clear related cache entries.

### File Uploads

- avatars are persisted under the configured upload directory
- reverse proxy and container deployment must expose the uploads path consistently

## Extension Rules

When adding a new feature:

1. decide whether it belongs in an existing module or a new module
2. define or extend domain models only if the concept is truly shared
3. add repository methods for persistence concerns
4. implement service-level business rules
5. keep handler validation transport-focused
6. register the feature in bootstrap
7. add unit tests for business logic and integration tests for the HTTP flow
8. update `README.md` and onboarding docs if the developer workflow changes

## Known Tradeoffs

1. Local avatar storage is simple but not ideal for multi-instance deployments.
2. In-memory rate limiting is not cluster-safe.
3. Runtime auto-migrate is convenient for development but should eventually be replaced or complemented by formal migrations in deployment pipelines.
4. Chat is REST-based only; there is no realtime delivery layer yet.
5. Expense balance computation is done on demand and may need optimization if data volume grows significantly.

## Validation Command

Use this command after backend changes:

```bash
go mod tidy
gofmt -w $(find . -name '*.go' -not -path './build/*')
go test ./...
```
