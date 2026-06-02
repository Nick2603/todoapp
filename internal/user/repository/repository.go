package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/todoapp/internal/apperror"
	"github.com/todoapp/internal/user/model"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, req model.CreateUserRequest) (model.User, error) {
	var user model.User

	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (name, phone)
		 VALUES ($1, $2)
		 RETURNING id, name, phone, version, created_at, updated_at`,
		req.Name, req.Phone,
	).Scan(&user.ID, &user.Name, &user.Phone, &user.Version, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return model.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetAll(ctx context.Context, limit, offset int) ([]model.User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, phone, version, created_at, updated_at
		 FROM users
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get users: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Phone, &u.Version, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	if users == nil {
		users = []model.User{}
	}

	return users, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (model.User, error) {
	var user model.User

	err := r.pool.QueryRow(ctx,
		`SELECT id, name, phone, version, created_at, updated_at
		 FROM users WHERE id = $1`,
		id,
	).Scan(&user.ID, &user.Name, &user.Phone, &user.Version, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, apperror.NewNotFoundError(fmt.Sprintf("user with id %s not found", id))
		}
		return model.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFoundError(fmt.Sprintf("user with id %s not found", id))
	}
	return nil
}

// Patch uses optimistic locking via version column
func (r *UserRepository) Patch(ctx context.Context, id string, patch model.UserPatch, version int) (model.User, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if patch.Name.Present {
		if patch.Name.Null {
			return model.User{}, apperror.NewInvalidInputError("name cannot be null")
		}
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, patch.Name.Value)
		argIdx++
	}

	if patch.Phone.Present {
		if patch.Phone.Null {
			// Setting phone to null is allowed (phone is optional)
			setClauses = append(setClauses, fmt.Sprintf("phone = $%d", argIdx))
			args = append(args, nil)
		} else {
			setClauses = append(setClauses, fmt.Sprintf("phone = $%d", argIdx))
			args = append(args, patch.Phone.Value)
		}
		argIdx++
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	setClauses = append(setClauses, "version = version + 1")

	query := fmt.Sprintf(
		`UPDATE users SET %s
		 WHERE id = $%d AND version = $%d
		 RETURNING id, name, phone, version, created_at, updated_at`,
		strings.Join(setClauses, ", "),
		argIdx,
		argIdx+1,
	)
	args = append(args, id, version)

	var user model.User
	err := r.pool.QueryRow(ctx, query, args...).
		Scan(&user.ID, &user.Name, &user.Phone, &user.Version, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Distinguish "not found" from "version mismatch"
			var exists bool
			_ = r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, id).Scan(&exists)
			if !exists {
				return model.User{}, apperror.NewNotFoundError(fmt.Sprintf("user with id %s not found", id))
			}
			return model.User{}, apperror.NewConflictError("user was modified by another request, please retry")
		}
		return model.User{}, fmt.Errorf("patch user: %w", err)
	}

	return user, nil
}
