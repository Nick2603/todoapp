# 📋 ToDo List — Golang REST API

A full-featured REST API for task management with users and analytics, built in Go with PostgreSQL.

## Tech Stack

| Category | Technology |
|---|---|
| Language | Go 1.22+ (standard library HTTP) |
| Database | PostgreSQL 16 |
| Migrations | golang-migrate |
| Config | Environment variables |
| Logging | slog (structured JSON) |
| Build | Makefile |
| Containers | Docker + Docker Compose |

## Architecture

```
cmd/todoapp/          — Entry point, DB connection, env config
internal/
  ├── apperror/       — Sentinel errors (fmt.Errorf + errors.Is)
  ├── nullable/       — Generic Nullable[T] for 3-state PATCH JSON
  ├── middleware/      — Logging, RequestID, Recover, ConcurrencyLimit, MaxBodySize, Chain
  ├── server/         — HTTP server, routing, DI wiring, CORS, pprof
  ├── user/           — User feature (Transport → Service → Repository)
  ├── task/           — Task feature (Transport → Service → Repository)
  └── statistics/     — Statistics feature (Transport → Service → Repository + RWMutex cache)
migrations/           — SQL schema (users, tasks with CHECK constraints)
frontend/             — Vanilla JS SPA served from Go backend
```

## Concurrency & Performance

| Feature | Where | Detail |
|---|---|---|
| Connection pool | `cmd/main.go` | pgxpool: 50 max / 5 min conns, 1 h lifetime |
| Concurrency limit | `middleware.ConcurrencyLimit` | atomic.Int64 counter; 429 when > 200 in-flight |
| Body size limit | `middleware.MaxBodySize` | 1 MiB max; returns 413 on overflow |
| Response buffer pool | `transport.WriteJSON` | sync.Pool of bytes.Buffer; reduces GC pressure |
| Statistics cache | `statistics/service` | sync.RWMutex + 5 s TTL; readers never block each other |

## Features per Spec

### Users
- `POST   /api/v1/users`          — Create (name 3-100 chars, phone optional +digits 10-15)
- `GET    /api/v1/users`           — List with pagination (?limit&offset)
- `GET    /api/v1/users/{id}`      — Get by ID
- `PATCH  /api/v1/users/{id}`      — Update name/phone (Nullable + optimistic locking)
- `DELETE /api/v1/users/{id}`      — Delete (cascades to tasks)

### Tasks
- `POST   /api/v1/tasks`                — Create (title 1-100, description 1-1000 optional)
- `GET    /api/v1/tasks`                 — List with pagination
- `GET    /api/v1/tasks/{id}`            — Get by ID
- `GET    /api/v1/users/{user_id}/tasks` — Get tasks by user
- `PATCH  /api/v1/tasks/{id}`            — Update title/description/completed
- `DELETE /api/v1/tasks/{id}`            — Delete

**Business rules:**
- `completed = true`  → `completed_at` set automatically (preserves first completion time)
- `completed = false` → `completed_at` cleared to NULL

### Statistics
- `GET /api/v1/statistics?user_id=...&from=...&to=...` — results cached 5 s per unique filter combination

| Metric | Description |
|---|---|
| total_created | Total tasks created |
| total_completed | Tasks marked completed |
| completion_percent | completed / created × 100% |
| avg_completion_time | Average (completed_at - created_at) |

All filters optional: system-wide by default, filterable by user and/or date range [from, to).

## Quick Start

```bash
make env-up    # Start PostgreSQL + run migrations
make run       # Start server on :8080
# Open http://localhost:8080
```

## Production Deploy

```bash
make deploy       # Multi-stage Docker build + compose up
make deploy-down  # Tear down
```

## Profiling (pprof)

The server exposes Go's built-in profiler at `/debug/pprof/` with no extra dependencies.

| Endpoint | How to use |
|---|---|
| `GET /debug/pprof/` | HTML index of all available profiles |
| `GET /debug/pprof/goroutine?debug=1` | All goroutine stack traces |
| `GET /debug/pprof/heap` | Heap memory snapshot (download + open with `go tool pprof`) |
| `GET /debug/pprof/allocs` | Memory allocation sampling |
| `GET /debug/pprof/block` | Goroutine blocking events |
| `GET /debug/pprof/mutex` | Mutex contention |
| `GET /debug/pprof/profile?seconds=30` | 30 s CPU profile (blocks until done) |
| `GET /debug/pprof/trace?seconds=5` | 5 s execution trace |

**Quick CPU profile:**
```bash
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=15
```

**Quick heap snapshot:**
```bash
go tool pprof http://localhost:8080/debug/pprof/heap
```

> **Note:** These endpoints expose runtime internals. In production, restrict access to them via a firewall rule or a separate internal-only port.

## Environment Variables

| Variable | Default |
|---|---|
| DATABASE_URL | postgres://todoapp:todoapp@localhost:5432/todoapp?sslmode=disable |
| SERVER_ADDR | :8080 |
