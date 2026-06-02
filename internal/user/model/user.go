package model

import (
	"time"

	"github.com/todoapp/internal/nullable"
)

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	Name  string  `json:"name"`
	Phone *string `json:"phone"`
}

// UserPatch uses Nullable for proper 3-state PATCH semantics:
// absent = don't change, null = set to null, value = update
type UserPatch struct {
	Name  nullable.Nullable[string] `json:"name"`
	Phone nullable.Nullable[string] `json:"phone"`
}

type GetUsersRequest struct {
	Limit  int
	Offset int
}
