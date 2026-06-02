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
  ├── middleware/      — Logging, RequestID, Recover, Chain
  ├── server/         — HTTP server, routing, DI wiring, CORS
  ├── user/           — User feature (Transport → Service → Repository)
  ├── task/           — Task feature (Transport → Service → Repository)
  └── statistics/     — Statistics feature (Transport → Service → Repository)
migrations/           — SQL schema (users, tasks with CHECK constraints)
frontend/             — Vanilla JS SPA served from Go backend
```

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
- `GET /api/v1/statistics?user_id=...&from=...&to=...`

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

## Environment Variables

| Variable | Default |
|---|---|
| DATABASE_URL | postgres://todoapp:todoapp@localhost:5432/todoapp?sslmode=disable |
| SERVER_ADDR | :8080 |
