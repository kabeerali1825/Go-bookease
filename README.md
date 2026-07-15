# BookEase

A booking platform backend in Go — Phase 1: foundation, auth, RBAC.

## Stack

Go + Gin, PostgreSQL (pgx), Redis, JWT (access + rotating refresh tokens), golang-migrate, Docker Compose, structured logging with `slog`.

## Layout

```
cmd/api/                  entry point: config, DI wiring, graceful shutdown
internal/domain/          entities + repository interfaces (no dependencies)
internal/service/         business logic (auth, token issuing)
internal/repository/      PostgreSQL implementations of domain interfaces
internal/transport/http/  Gin router, handlers, middleware (auth, RBAC, logging)
migrations/               SQL migrations (run automatically on startup)
```

## Run

```sh
docker compose up --build
```

Or locally (needs Postgres + Redis running, e.g. `docker compose up postgres redis`):

```sh
go run ./cmd/api
```

## API (Phase 1)

| Method | Path                  | Auth   | Description |
|--------|-----------------------|--------|-------------|
| POST   | /api/v1/auth/register | —      | Create account (email, password, name) |
| POST   | /api/v1/auth/login    | —      | Returns user + access/refresh tokens |
| POST   | /api/v1/auth/refresh  | —      | Rotate refresh token, new pair |
| POST   | /api/v1/auth/logout   | —      | Revoke refresh token |
| GET    | /api/v1/users/me      | Bearer | Current user profile |
| GET    | /api/v1/admin/ping    | admin  | RBAC demo route |
| GET    | /healthz              | —      | Liveness + DB check |

Access tokens are HS256 JWTs valid 15 minutes; refresh tokens are opaque 256-bit
values stored hashed (SHA-256) in Postgres, valid 30 days, and rotated on every
refresh.
