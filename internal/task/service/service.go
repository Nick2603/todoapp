package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/todoapp/internal/apperror"
	"github.com/todoapp/internal/task/model"
)

type Repository interface {
	Create(ctx context.Context, req model.CreateTaskRequest) (model.Task, error)
	GetAll(ctx context.Context, req model.GetTasksRequest) ([]model.Task, error)
	GetByUserID(ctx context.Context, userID string, limit, offset int) ([]model.Task, error)
	GetByID(ctx context.Context, id string) (model.Task, error)
	Delete(ctx context.Context, id string) error
	Patch(ctx context.Context, id string, patch model.TaskPatch, version int) (model.Task, error)
}

type TaskService struct {
	repo Repository
}

func NewTaskService(repo Repository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(ctx context.Context, req model.CreateTaskRequest) (model.Task, error) {
	if err := validateCreateTask(req); err != nil {
		return model.Task{}, err
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		req.Description = &trimmed
	}

	return s.repo.Create(ctx, req)
}

func (s *TaskService) GetTasks(ctx context.Context, req model.GetTasksRequest) ([]model.Task, error) {
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Offset < 0 {
		req.Offset = 0
	}
	return s.repo.GetAll(ctx, req)
}

func (s *TaskService) GetTasksByUser(ctx context.Context, userID string, limit, offset int) ([]model.Task, error) {
	if userID == "" {
		return nil, apperror.NewInvalidInputError("user_id is required")
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.GetByUserID(ctx, userID, limit, offset)
}

func (s *TaskService) GetTask(ctx context.Context, id string) (model.Task, error) {
	if id == "" {
		return model.Task{}, apperror.NewInvalidInputError("task id is required")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	if id == "" {
		return apperror.NewInvalidInputError("task id is required")
	}
	return s.repo.Delete(ctx, id)
}

func (s *TaskService) PatchTask(ctx context.Context, id string, patch model.TaskPatch, version int) (model.Task, error) {
	if id == "" {
		return model.Task{}, apperror.NewInvalidInputError("task id is required")
	}
	if err := validateTaskPatch(patch); err != nil {
		return model.Task{}, err
	}

	if patch.Title.Present && !patch.Title.Null {
		patch.Title.Value = strings.TrimSpace(patch.Title.Value)
	}
	if patch.Description.Present && !patch.Description.Null {
		patch.Description.Value = strings.TrimSpace(patch.Description.Value)
	}

	// The completed -> completed_at business logic is handled in the repository SQL:
	//   completed = true  -> completed_at = NOW()  (if currently null)
	//   completed = false -> completed_at = NULL
	return s.repo.Patch(ctx, id, patch, version)
}

func validateCreateTask(req model.CreateTaskRequest) error {
	if strings.TrimSpace(req.UserID) == "" {
		return apperror.NewInvalidInputError("user_id is required")
	}

	title := strings.TrimSpace(req.Title)
	titleLen := utf8.RuneCountInString(title)
	if titleLen < 1 {
		return apperror.NewInvalidInputError("title is required (min 1 character)")
	}
	if titleLen > 100 {
		return apperror.NewInvalidInputError("title must be at most 100 characters")
	}

	if req.Description != nil {
		desc := strings.TrimSpace(*req.Description)
		descLen := utf8.RuneCountInString(desc)
		if descLen < 1 {
			return apperror.NewInvalidInputError("description must be at least 1 character if provided")
		}
		if descLen > 1000 {
			return apperror.NewInvalidInputError("description must be at most 1000 characters")
		}
	}

	return nil
}

func validateTaskPatch(patch model.TaskPatch) error {
	if patch.Title.Present {
		if patch.Title.Null {
			return apperror.NewInvalidInputError("title cannot be null")
		}
		title := strings.TrimSpace(patch.Title.Value)
		titleLen := utf8.RuneCountInString(title)
		if titleLen < 1 {
			return apperror.NewInvalidInputError("title must be at least 1 character")
		}
		if titleLen > 100 {
			return apperror.NewInvalidInputError("title must be at most 100 characters")
		}
	}

	if patch.Description.Present && !patch.Description.Null {
		desc := strings.TrimSpace(patch.Description.Value)
		descLen := utf8.RuneCountInString(desc)
		if descLen < 1 {
			return apperror.NewInvalidInputError("description must be at least 1 character")
		}
		if descLen > 1000 {
			return apperror.NewInvalidInputError("description must be at most 1000 characters")
		}
	}

	if patch.Completed.Present && patch.Completed.Null {
		return apperror.NewInvalidInputError("completed cannot be null")
	}

	return nil
}
