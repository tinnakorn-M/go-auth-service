# CLAUDE.md — go-auth-service

> **Role:** Authentication microservice — JWT issuance, verification, and session management.
> **Agent Owner:** Backend Agent + QA Agent · Orchestrator (write gating)

---

## 1. Role in System

`go-auth-service` is the sole backend service in Travel Together's current architecture. It handles user registration, login (issuing JWT access tokens + opaque refresh tokens), and logout (revoking refresh tokens). All protected API routes in the future will validate the JWT issued here via the `JWTMiddleware`. The Flutter app (`yod-presentation-travel-to-gether`) communicates exclusively with this service for authentication.

---

## 2. Tech Stack

| Layer | Library | Version |
|---|---|---|
| Language | Go | 1.25.0 |
| HTTP framework | gin-gonic/gin | v1.12.0 |
| ORM | gorm.io/gorm + driver/postgres | v1.31.1 / v1.6.0 |
| PostgreSQL driver | jackc/pgx/v5 | v5.6.0 |
| JWT | golang-jwt/jwt/v5 | v5.3.1 |
| Password hashing | golang.org/x/crypto (bcrypt) | v0.49.0 |
| Nano ID | matoous/go-nanoid/v2 | v2.1.0 |
| Env config | joho/godotenv | v1.5.1 |
| HTTP/3 | quic-go | v0.59.0 |
| Containerisation | Docker + nginx | see docker/ |

---

## 3. Folder Structure

```
go-auth-service/
├── cmd/
│   └── server/
│       └── main.go                    # Entry: loads config, DB, routes, runs on :8080
├── internal/
│   ├── config/
│   │   └── config.go                  # Reads env vars → Config struct
│   ├── database/
│   │   └── postgres.go                # GORM PostgreSQL connection
│   ├── handler/
│   │   └── auth_handler.go            # HTTP handlers: Register, Login, Logout
│   ├── middleware/
│   │   └── jwt_middleware.go          # Bearer token validation → sets "user_id" in ctx
│   ├── models/
│   │   ├── user.go                    # User GORM model (nanoid PK, soft-delete)
│   │   └── refresh_token.go           # RefreshToken GORM model (nanoid PK)
│   └── service/
│       └── auth_service.go            # Business logic: Register, Login, Logout
├── pkg/
│   ├── hash/
│   │   └── bcrypt.go                  # HashPassword / CheckPassword
│   └── token/
│       └── jwt.go                     # GenerateAccessToken (HS256, 15 min)
├── docker/
│   ├── Dockerfile
│   └── nginx.conf
├── .github/
│   └── workflows/ci.yml
├── docker-compose.yml
├── .env                               # Local env vars (never commit secrets)
├── go.mod
└── go.sum
```

---

## 4. API Endpoints

| Method | Path | Auth Required | Purpose |
|---|---|---|---|
| `POST` | `/register` | None | Create a new user account |
| `POST` | `/login` | None | Authenticate and receive tokens |
| `POST` | `/logout` | None (uses refresh token in body) | Revoke refresh token |
| `*` | `/api/*` | JWT Bearer | Protected routes group (no routes registered yet) |

### Request / Response contracts

#### `POST /register`
```json
// Request
{ "email": "user@example.com", "password": "secret" }

// Response 200
{ "ID": "abc12345678", "Email": "user@example.com", "Password": "<bcrypt>",
  "CreatedAt": "...", "UpdatedAt": "...", "DeletedAt": null }
```

#### `POST /login`
```json
// Request
{ "email": "user@example.com", "password": "secret" }

// Response 200
{ "user_id": "abc12345678",
  "access_token": "<JWT, 15 min, HS256>",
  "refresh_token": "<64-char hex, 7 days>" }

// Response 401 — invalid credentials
{ "error": "invalid credentials" }
```

#### `POST /logout`
```json
// Request
{ "refresh_token": "<64-char hex>" }

// Response 200
{ "message": "logout success" }
```

---

## 5. Auth Flow — JWT Issue → Verify → Refresh Cycle

```
1. REGISTER
   Client → POST /register { email, password }
   Service: bcrypt hash password → GORM Create(User) → return User

2. LOGIN
   Client → POST /login { email, password }
   Service:
     a. Find user by email (GORM)
     b. bcrypt.CheckPassword(password, user.Password)
     c. jwt.GenerateAccessToken(user.ID, JWTSecret)
        → HS256, claims: { user_id, exp: now+15min }
     d. generateRefreshToken() → crypto/rand 32 bytes → hex string
     e. GORM Create(RefreshToken{ UserID, Token, ExpiresAt: now+7d })
     f. Return { user_id, access_token, refresh_token }

3. AUTHENTICATED REQUEST
   Client → GET /api/... { Authorization: Bearer <access_token> }
   JWTMiddleware:
     a. Extract token from "Bearer " prefix
     b. jwt.Parse(token, secret) → validate signature + expiry
     c. Extract claims["user_id"] (string) → c.Set("user_id", userID)
     d. c.Next() → handler receives user_id from context

4. LOGOUT
   Client → POST /logout { refresh_token }
   Service: GORM Delete(RefreshToken where token = ?)

5. TOKEN REFRESH (not yet implemented)
   → Future: POST /refresh { refresh_token }
      Validate RefreshToken in DB (not expired, not deleted)
      Issue new access_token
```

---

## 6. Database Schema

### Table: `users`

| Column | Type | Constraints |
|---|---|---|
| `id` | varchar(11) | PRIMARY KEY (nanoid) |
| `email` | varchar | UNIQUE NOT NULL |
| `password` | varchar | NOT NULL (bcrypt hash) |
| `created_at` | timestamp | Auto |
| `updated_at` | timestamp | Auto |
| `deleted_at` | timestamp | INDEX (soft-delete via GORM) |

### Table: `refresh_tokens`

| Column | Type | Constraints |
|---|---|---|
| `id` | varchar(11) | PRIMARY KEY (nanoid) |
| `user_id` | varchar | NOT NULL (FK → users.id) |
| `token` | varchar | UNIQUE INDEX (64-char hex) |
| `expires_at` | timestamp | 7 days from creation |
| `created_at` | timestamp | Auto |

> **AutoMigrate** is called on startup in `main.go` for both models. Schema changes require coordinating with the Backend Agent.

---

## 7. Coding Conventions

- **Package layout:** `cmd/` (entry), `internal/` (private business logic), `pkg/` (reusable utilities).
- **Config via env:** All secrets loaded from `.env` via `godotenv` / `os.Getenv`. Never hardcode values.
- **Handler → Service → Model pattern:** Handlers bind JSON, call Service methods, return JSON. No business logic in handlers.
- **GORM conventions:** Models use `BeforeCreate` hook with `go-nanoid` to set `ID` (11 chars) before insert. Soft-delete via `gorm.DeletedAt`.
- **Error responses:** `c.JSON(statusCode, gin.H{"error": "message"})` — always snake_case key `"error"`.
- **JWT algorithm:** HS256 only. Secret from `JWT_SECRET` env var. Access token TTL = 15 minutes. Do not change algorithm without updating JWTMiddleware.
- **Refresh token:** Opaque 64-char hex (32 random bytes). Stored as plain text in DB. Invalidated by deletion (logout).
- **No token refresh endpoint** yet — add as `POST /refresh` in the `/api` group when needed.

---

## 8. Agent Rules

| Rule | Scope |
|---|---|
| **READ allowed** | All files under `internal/`, `pkg/`, `cmd/`, `go.mod`, `.github/`, `docker/` |
| **WRITE allowed** | Orchestrator only — `internal/handler/`, `internal/service/`, `internal/models/`, `pkg/` |
| **NEVER touch** | `.env` (secrets), `go.sum` (regenerated by `go mod tidy`), `.git/` |

---

## 9. Sub-agent Assignments

| Agent | Trigger | Scope | Output Format |
|---|---|---|---|
| **Backend Agent** | New endpoint, model change, service logic | `internal/handler/`, `internal/service/`, `internal/models/` | Go source files |
| **QA Agent** | Test coverage, security review of auth flow | `internal/`, `pkg/` | Go test files + JSON `{ issues[], severity }` |
| **DevOps Agent** | CI pipeline, Docker, nginx config | `.github/workflows/`, `docker/`, `docker-compose.yml` | YAML + Dockerfile |
| **Data Agent** | DB schema changes, mock data generation | `internal/models/`, `internal/database/` | SQL migration files + seed scripts |

---

## 10. Common Orchestrator Prompts

```
# Add a token refresh endpoint
Spawn: Backend Agent
Input: "Add POST /refresh endpoint to go-auth-service.
        Validate refresh_token in DB (not expired, not soft-deleted).
        Issue new access_token (15 min). 
        Handler: internal/handler/auth_handler.go
        Service: internal/service/auth_service.go
        Route: register in cmd/server/main.go"
Output: Updated Go files

# Security audit of JWT flow
Spawn: QA Agent
Input: "Review pkg/token/jwt.go and internal/middleware/jwt_middleware.go.
        Check: algorithm pinning, expiry validation, claims extraction safety."
Output: JSON { issues[], severity: 'low'|'medium'|'high'|'critical' }

# Add user profile table
Spawn: Backend Agent + Data Agent
Input: "Create internal/models/profile.go with Profile model 
        (user_id FK, display_name, avatar_url, bio).
        Add AutoMigrate in main.go. Generate seed data."
Output: profile.go + migration note + seed SQL
```
