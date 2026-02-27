# Backend (Go + Sponge-ready)

This folder contains the Go backend scaffold and a layout compatible with a Sponge-first workflow.

## Structure
- `cmd/server`: app entrypoint.
- `internal/server`: app bootstrap and dependency wiring.
- `internal/routers`: HTTP route registration and middleware chain.
- `internal/handler`: HTTP handlers (request/response layer).
- `internal/config`: config models + environment loader.
- `internal/auth`: auth domain, Postgres repository, JWT, password hashing.
- `configs`: sample config values.
- `api/openapi`: API contract source.

## Run locally
Prerequisite: Go 1.22+ and a running PostgreSQL instance.

```bash
export HTTP_ADDR=:8080
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/ecoloop?sslmode=disable'
export JWT_SECRET='replace-with-strong-secret'
export JWT_TTL='24h'

go run ./cmd/server
```

Or with Make:

```bash
make docs
make run
```

Health endpoint:

```bash
curl http://localhost:8080/healthz
```

Swagger docs:

```bash
open http://localhost:8080/swagger/index.html
```

## Auth endpoints (US-1)
- `POST /auth/register`
- `POST /auth/login`
- `GET /api/me` (protected)
- `GET /api/protected/ping` (protected)

## Sponge integration
Prerequisite: Sponge CLI installed.

After installing Sponge, you can generate modules/services in this folder and keep OpenAPI specs under `api/openapi`.
