# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

**Development (hot reload via Air):**
```bash
air -c .air.api.toml
```

**Run directly:**
```bash
go run cmd/api/main.go
```

**Build:**
```bash
go build -o ./tmp/api cmd/api/main.go
```

**Tests:**
```bash
go test ./...
go test ./internal/... -v -run TestName
```

**Docker:**
```bash
docker build -t crm-api .
docker run -p 8080:8080 --env-file .env crm-api
```

## Environment Variables

Copy `.env.example` to `.env` (if it exists) or set these variables:

| Variable | Default | Notes |
|---|---|---|
| `APP_PORT` | `8080` | HTTP server port |
| `DB_HOST` | `host.docker.internal` | MySQL host |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `root` | MySQL user |
| `DB_PASS` | `password` | MySQL password |
| `DB_DATABASE` | `crm_go` | MySQL database name |
| `JWT_SECRET` | — | **Required** — app panics if missing |

> **Known bug:** `internal/config/config.go:31` reads `DB_USER` env var instead of `DB_DATABASE`. If the database name is wrong, fix that line.

## Architecture

**Entry point:** `cmd/api/main.go` — wires everything together using **Uber FX** for dependency injection. The FX `App` provides: logger → DB connection → Gin engine → routes → HTTP server with graceful shutdown (5 s timeout on SIGINT/SIGTERM).

**Layered structure inside `internal/`:**

```
handlers/user_handler/   → HTTP controllers (parse request, call repository, write response)
repository/              → Raw SQL against MySQL (no ORM)
models/                  → Plain Go structs
middlewares/auth.go      → JWT Bearer token validation
middlewares/validations/ → Binding/validation structs (go-playground/validator tags)
routes/visitor.go        → Public routes (GET /, POST /login)
routes/user.go           → Authenticated routes under /logado/user/...
config/                  → Env-based config loaded once at startup via godotenv
databases/               → MySQL connection pool (max 10 open / 5 idle / 5 min lifetime)
helper/                  → Small string/number utilities
```

## API Routes

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/` | No | Health check |
| POST | `/login` | No | Returns JWT token |
| POST | `/logado/user/created` | JWT | Create user |
| POST | `/logado/user/list` | JWT | List users (paginated) |
| GET | `/logado/user/get/:id` | JWT | Get user by ID |
| POST | `/logado/user/updated/:id` | JWT | Update nick / activation |

Authenticated routes pass through `middlewares/auth.go`, which validates the `Authorization: Bearer <token>` header. Tokens are valid for 24 h and carry the user ID in the claims.

## Key Conventions

- **No ORM** — write plain SQL in repository functions. The DB handle is `*sql.DB`.
- **Dependency injection via Uber FX** — new services/repositories must be registered as `fx.Provide` entries in `main.go`.
- **Logging with Zap** — dual output: JSON to `./logs/` file (INFO+) and human-readable to console (DEBUG+). Pass `*zap.Logger` as an FX dependency, not via globals.
- **Passwords** hashed with bcrypt cost 14 (`golang.org/x/crypto/bcrypt`).
- **No migrations tool** — database schema must be created manually. Add new DDL as commented SQL in the relevant repository file or a `/migrations` directory.
