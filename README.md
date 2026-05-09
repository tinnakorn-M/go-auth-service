# Travel Together API

Production-oriented REST API for a travel collaboration application built with Go, Gin, GORM, PostgreSQL, JWT auth, Redis caching, Prometheus metrics, and Docker.

## Maintainer Docs

- English
- [Architecture Guide](docs/architecture.md)
- [Developer Onboarding Guide](docs/onboarding.md)
- ภาษาไทย
- [คู่มือสถาปัตยกรรม](docs/architecture.th.md)
- [คู่มือเริ่มต้นสำหรับนักพัฒนา](docs/onboarding.th.md)

## Architecture

The code follows a clean layered flow:

- `handler` accepts HTTP requests, validates payloads, and returns transport responses.
- `service` contains business rules for auth, profile, trips, itinerary, expenses, balances, settlements, and chat.
- `repository` encapsulates persistence with GORM.
- `bootstrap` wires dependencies and middleware.
- `shared` provides cross-cutting components such as JWT, cache, pagination, rate limiting, logging, metrics, and error mapping.

## Project Structure

```text
go-auth-service/
├── cmd/server                 # application entrypoint
├── internal/bootstrap         # dependency injection and router wiring
├── internal/config            # environment configuration
├── internal/database          # database connection and automigration
├── internal/domain            # core entities
├── internal/modules
│   ├── auth                   # register/login/refresh/logout
│   ├── profile                # profile read/update/avatar upload
│   ├── trip                   # trip membership and itinerary
│   ├── expense                # expense sharing and settlements
│   └── chat                   # trip chat endpoints
├── internal/repository        # GORM repositories
├── internal/shared            # middleware, cache, auth, responses
├── migrations                 # SQL schema for PostgreSQL
├── docker                     # Docker and Prometheus config
└── test                       # integration tests
```

## Features

- JWT access and refresh token auth with refresh token rotation and revocation.
- Profile management with avatar upload to local storage.
- Trip creation, join, leave, member listing, and owner/member roles.
- Itinerary CRUD inside each trip.
- Expense creation with equal or custom split modes.
- Balance aggregation and settlement recording.
- Trip chat via REST endpoints.
- Structured logging, rate limiting, Prometheus metrics, optional Redis cache, and graceful shutdown.

## Environment

Copy `.env.example` to `.env` and adjust the values if needed.

Important variables:

- `APP_PORT`, `BASE_URL`
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`
- `ACCESS_TOKEN_SECRET`, `REFRESH_TOKEN_SECRET`
- `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL`
- `RATE_LIMIT_REQUESTS`, `RATE_LIMIT_WINDOW`
- `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB`
- `PROMETHEUS_ENABLED`, `UPLOAD_DIR`, `LOG_LEVEL`

## Run Locally

```bash
cp .env.example .env
go mod download
go run ./cmd/migrate
go run ./cmd/server
```

The API listens on `http://localhost:8080` by default.

## Run With Docker

```bash
docker compose up --build
```

The `migrate` service runs SQL migrations before the API starts. The API process does not run schema auto-migrations on startup.

Services:

- API: `http://localhost:8080`
- Nginx: `http://localhost`
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`
- Prometheus: `http://localhost:9090`

## Database Schema

The normalized PostgreSQL schema is defined in [migrations/001_initial_schema.sql](migrations/001_initial_schema.sql).

Migration flow:

- [cmd/migrate/main.go](/Users/tinnakorn/Documents/yod_project/go-auth-service/cmd/migrate/main.go) applies SQL files and records them in `schema_migrations`
- [cmd/server/main.go](/Users/tinnakorn/Documents/yod_project/go-auth-service/cmd/server/main.go) starts only the API runtime

Tables:

- `users`
- `refresh_tokens`
- `trips`
- `trip_members`
- `itinerary_items`
- `expenses`
- `expense_splits`
- `settlements`
- `chat_messages`

## API Endpoints

Auth:

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`

Profile:

- `GET /api/v1/me`
- `PUT /api/v1/me`
- `POST /api/v1/me/avatar`

Trips:

- `POST /api/v1/trips`
- `GET /api/v1/trips?page=1&limit=20&q=tokyo&role=owner&visibility=public`
- `GET /api/v1/trips/:tripID`
- `POST /api/v1/trips/:tripID/join`
- `POST /api/v1/trips/:tripID/leave`
- `GET /api/v1/trips/:tripID/members`

Itinerary:

- `POST /api/v1/trips/:tripID/itinerary`
- `GET /api/v1/trips/:tripID/itinerary`
- `PUT /api/v1/trips/:tripID/itinerary/:itemID`
- `DELETE /api/v1/trips/:tripID/itinerary/:itemID`

Expenses:

- `POST /api/v1/trips/:tripID/expenses`
- `GET /api/v1/trips/:tripID/expenses?page=1&limit=20`
- `GET /api/v1/trips/:tripID/balances`
- `POST /api/v1/trips/:tripID/settlements`
- `GET /api/v1/trips/:tripID/settlements`

Chat:

- `POST /api/v1/trips/:tripID/messages`
- `GET /api/v1/trips/:tripID/messages?page=1&limit=20`

Observability:

- `GET /healthz`
- `GET /metrics`

## Example cURL Requests

Register:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "alice@example.com",
    "password": "supersecret1",
    "fullName": "Alice Example"
  }'
```

Login:

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "alice@example.com",
    "password": "supersecret1"
  }'
```

Create trip:

```bash
curl -X POST http://localhost:8080/api/v1/trips \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Bangkok Escape",
    "description": "Weekend city break",
    "destination": "Bangkok",
    "visibility": "public",
    "startDate": "2026-06-15T09:00:00Z",
    "endDate": "2026-06-18T18:00:00Z"
  }'
```

Join trip:

```bash
curl -X POST http://localhost:8080/api/v1/trips/$TRIP_ID/join \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{}'
```

Add itinerary item:

```bash
curl -X POST http://localhost:8080/api/v1/trips/$TRIP_ID/itinerary \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "Temple Visit",
    "description": "Morning stop",
    "placeName": "Wat Arun",
    "address": "Bangkok",
    "startTime": "2026-06-16T09:00:00Z",
    "endTime": "2026-06-16T11:00:00Z",
    "sortOrder": 1
  }'
```

Add expense:

```bash
curl -X POST http://localhost:8080/api/v1/trips/$TRIP_ID/expenses \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "Dinner",
    "description": "Shared meal",
    "amountCents": 2400,
    "currency": "THB",
    "splitMode": "equal",
    "incurredAt": "2026-06-16T18:30:00Z"
  }'
```

Record settlement:

```bash
curl -X POST http://localhost:8080/api/v1/trips/$TRIP_ID/settlements \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "toUserId": "USER_ID",
    "amountCents": 1200,
    "currency": "THB"
  }'
```

Send trip chat message:

```bash
curl -X POST http://localhost:8080/api/v1/trips/$TRIP_ID/messages \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "content": "I booked the van for tomorrow morning."
  }'
```

Upload avatar:

```bash
curl -X POST http://localhost:8080/api/v1/me/avatar \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -F avatar=@./avatar.jpg
```

## Testing

```bash
go test ./...
```

The suite includes unit tests for expense splitting logic and an integration flow covering auth, profile, trips, itinerary, expenses, balances, and chat using an in-memory database.

## Production Considerations

- Rate limiting is enforced in middleware per client IP.
- Structured JSON logs are emitted with request metadata.
- Prometheus metrics are exposed at `/metrics`.
- Redis cache is optional and used for profile, trip, and balance reads.
- Docker composition supports horizontal API scaling behind Nginx.
- Access and refresh secrets are separated.
- Refresh tokens are hashed before persistence.
- Passwords are stored with bcrypt.
- The CI workflow checks formatting, vet, build, and tests.
