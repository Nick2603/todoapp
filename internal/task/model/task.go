package model

import (
	"time"

	"github.com/todoapp/internal/nullable"
)

type Task struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at"`
	Version     int        `json:"version"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateTaskRequest struct {
	UserID      string  `json:"user_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
}

// TaskPatch — PATCH fields with Nullable semantics.
// completed is a plain Nullable[bool] — absent means "don't change",
// true/false triggers the completed_at business logic in the service layer.
type TaskPatch struct {
	Title       nullable.Nullable[string] `json:"title"`
	Description nullable.Nullable[string] `json:"description"`
	Completed   nullable.Nullable[bool]   `json:"completed"`
}

type GetTasksRequest struct {
	UserID string
	Limit  int
	Offset int
}
