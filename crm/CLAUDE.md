# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Full-stack CRM with two independent sub-projects:

- `api/` — Go REST API (Gin, MySQL, JWT, Uber FX)
- `crm/` — React frontend (Create React App, Tailwind CSS, axios)

## Commands

### Backend (`api/`)

```bash
# Run with hot reload (development) — requires Docker
docker compose up

# Run directly
cd api && go run ./cmd/api/main.go

# Build
cd api && go build ./cmd/api/main.go

# Run tests
cd api && go test ./...

# Run a single test
cd api && go test ./internal/... -run TestName
```

### Frontend (`crm/`)

```bash
cd crm && npm start        # dev server on http://localhost:3000
cd crm && npm test         # run tests
cd crm && npm run build    # production build
```

## Environment

The API requires a `.env` file at `api/.env`:

```
APP_PORT=8080
DB_HOST=host.docker.internal
DB_PORT=3306
DB_USER=root
DB_PASS=password
DB_DATABASE=crm_go
JWT_SECRET=<required — app crashes on startup if missing>
```

`JWT_SECRET` is mandatory — `config.NewConfig()` calls `log.Fatalf` if it's empty.

## Architecture

### Backend — Dependency Injection via Uber FX

All wiring happens in `api/cmd/api/main.go` using `fx.Provide`. The dependency graph is:

```
Config → DB (MySQL) → UserRepository → UserController → Routes → Gin server
Config → AuthMiddleware → Routes
Config → UserController (JWT signing)
```

Adding a new feature requires: model → repository → handler → route registration in `main.go`.

### Request Flow

```
POST /login          → RouteVisitor (no auth) → UserController.Login → bcrypt verify → JWT issue
GET|POST /logado/*   → RouteUser (auth guard) → AuthMiddleware → UserController.*
```

The `/logado` group applies `AuthMiddleware.AuthMiddlewareLogin()`, which validates the `Bearer` token and sets `user_id` in the Gin context.

### Backend Layer Responsibilities

| Layer | Package | Purpose |
|---|---|---|
| Config | `internal/config` | Loads `.env`, exposes typed `Config` struct |
| Database | `internal/databases` | Opens MySQL connection, registers FX lifecycle hook to close it |
| Models | `internal/models` | Plain Go structs (no ORM) |
| Repository | `internal/repository` | Raw `database/sql` queries |
| Validations | `internal/middlewares/validations` | Request body structs with `binding:` tags |
| Handlers | `internal/handlers/user_handler` | Gin handlers — bind → call repo → respond |
| Middleware | `internal/middlewares` | JWT validation |
| Routes | `internal/routes` | Route registration grouped by auth requirement |

### Frontend Architecture

- `src/Service/api.js` — central axios instance (`baseURL: http://localhost:8080`). Automatically injects `Authorization: Bearer <token>` from `localStorage` for all non-`/login` requests. Redirects to `/` on 401.
- `src/Component/ProtectedRoute.js` — checks `localStorage.getItem('token')` before rendering protected pages.
- `src/App.js` — router root. `/dashboard` and its children (`/dashboard/cadastro`, `/dashboard/updated/:id`) are wrapped in `ProtectedRoute`.

### Authentication Flow

1. `POST /login` → API returns `{ token: "..." }`
2. Frontend stores token in `localStorage`
3. All subsequent API calls send `Authorization: Bearer <token>`
4. Backend middleware validates the HS256 JWT using `JWT_SECRET`; sets `user_id` in context
5. On 401, axios interceptor clears `localStorage` and redirects to `/`

### Logging

The API uses `go.uber.org/zap` with two sinks configured in `main.go`:
- File sink: JSON format, `INFO` level, written to `./logs` (relative to working dir)
- Console sink: formatted text, `DEBUG` level
