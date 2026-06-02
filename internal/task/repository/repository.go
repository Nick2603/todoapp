package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/todoapp/internal/apperror"
	"github.com/todoapp/internal/task/model"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

const taskColumns = `id, user_id, title, description, completed, completed_at, version, created_at, updated_at`

func scanTask(row pgx.Row) (model.Task, error) {
	var t model.Task
	err := row.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Completed,
		&t.CompletedAt, &t.Version, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func scanTasks(rows pgx.Rows) ([]model.Task, error) {
	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Completed,
			&t.CompletedAt, &t.Version, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}
	if tasks == nil {
		tasks = []model.Task{}
	}
	return tasks, nil
}

func (r *TaskRepository) Create(ctx context.Context, req model.CreateTaskRequest) (model.Task, error) {
	row := r.pool.QueryRow(ctx,
		fmt.Sprintf(`INSERT INTO tasks (user_id, title, description, completed)
		 VALUES ($1, $2, $3, false)
		 RETURNING %s`, taskColumns),
		req.UserID, req.Title, req.Description,
	)

	t, err := scanTask(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return model.Task{}, apperror.NewNotFoundError(fmt.Sprintf("user with id %s not found", req.UserID))
		}
		return model.Task{}, fmt.Errorf("create task: %w", err)
	}
	return t, nil
}

func (r *TaskRepository) GetAll(ctx context.Context, req model.GetTasksRequest) ([]model.Task, error) {
	rows, err := r.pool.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM tasks ORDER BY created_at DESC LIMIT $1 OFFSET $2`, taskColumns),
		req.Limit, req.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

func (r *TaskRepository) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]model.Task, error) {
	rows, err := r.pool.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM tasks WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, taskColumns),
		userID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("get tasks by user: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

func (r *TaskRepository) GetByID(ctx context.Context, id string) (model.Task, error) {
	row := r.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT %s FROM tasks WHERE id = $1`, taskColumns),
		id,
	)
	t, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Task{}, apperror.NewNotFoundError(fmt.Sprintf("task with id %s not found", id))
		}
		return model.Task{}, fmt.Errorf("get task by id: %w", err)
	}
	return t, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFoundError(fmt.Sprintf("task with id %s not found", id))
	}
	return nil
}

// Patch applies partial updates with optimistic locking.
// Business rules for completed/completed_at:
//
//	completed = true  -> completed_at = NOW() (only if currently NULL, preserves original completion time)
//	completed = false -> completed_at = NULL
func (r *TaskRepository) Patch(ctx context.Context, id string, patch model.TaskPatch, version int) (model.Task, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if patch.Title.Present {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, patch.Title.Value)
		argIdx++
	}

	if patch.Description.Present {
		if patch.Description.Null {
			setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
			args = append(args, nil)
		} else {
			setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
			args = append(args, patch.Description.Value)
		}
		argIdx++
	}

	if patch.Completed.Present {
		setClauses = append(setClauses, fmt.Sprintf("completed = $%d", argIdx))
		args = append(args, patch.Completed.Value)
		argIdx++

		// Business rule: auto-manage completed_at
		if patch.Completed.Value {
			// Set completed_at = NOW() only if it's currently NULL (COALESCE preserves first completion time)
			setClauses = append(setClauses, "completed_at = COALESCE(completed_at, NOW())")
		} else {
			// Clear completed_at when uncompleting
			setClauses = append(setClauses, "completed_at = NULL")
		}
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	setClauses = append(setClauses, "version = version + 1")

	query := fmt.Sprintf(
		`UPDATE tasks SET %s
		 WHERE id = $%d AND version = $%d
		 RETURNING %s`,
		strings.Join(setClauses, ", "),
		argIdx,
		argIdx+1,
		taskColumns,
	)
	args = append(args, id, version)

	row := r.pool.QueryRow(ctx, query, args...)
	t, err := scanTask(row)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Distinguish "not found" from "version mismatch"
			var exists bool
			_ = r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tasks WHERE id = $1)`, id).Scan(&exists)
			if !exists {
				return model.Task{}, apperror.NewNotFoundError(fmt.Sprintf("task with id %s not found", id))
			}
			return model.Task{}, apperror.NewConflictError("task was modified by another request, please retry")
		}
		return model.Task{}, fmt.Errorf("patch task: %w", err)
	}
	return t, nil
}
