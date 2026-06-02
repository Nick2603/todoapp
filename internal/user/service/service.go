package service

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/todoapp/internal/apperror"
	"github.com/todoapp/internal/user/model"
)

var phoneRegex = regexp.MustCompile(`^\+\d+$`)

type Repository interface {
	Create(ctx context.Context, req model.CreateUserRequest) (model.User, error)
	GetAll(ctx context.Context, limit, offset int) ([]model.User, error)
	GetByID(ctx context.Context, id string) (model.User, error)
	Delete(ctx context.Context, id string) error
	Patch(ctx context.Context, id string, patch model.UserPatch, version int) (model.User, error)
}

type UserService struct {
	repo Repository
}

func NewUserService(repo Repository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, req model.CreateUserRequest) (model.User, error) {
	if err := validateCreateUser(req); err != nil {
		return model.User{}, err
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Phone != nil {
		trimmed := strings.TrimSpace(*req.Phone)
		if trimmed == "" {
			req.Phone = nil // empty phone treated as absent
		} else {
			req.Phone = &trimmed
		}
	}

	return s.repo.Create(ctx, req)
}

func (s *UserService) GetUsers(ctx context.Context, limit, offset int) ([]model.User, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.GetAll(ctx, limit, offset)
}

func (s *UserService) GetUser(ctx context.Context, id string) (model.User, error) {
	if id == "" {
		return model.User{}, apperror.NewInvalidInputError("user id is required")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	if id == "" {
		return apperror.NewInvalidInputError("user id is required")
	}
	return s.repo.Delete(ctx, id)
}

func (s *UserService) PatchUser(ctx context.Context, id string, patch model.UserPatch, version int) (model.User, error) {
	if id == "" {
		return model.User{}, apperror.NewInvalidInputError("user id is required")
	}
	if err := validateUserPatch(patch); err != nil {
		return model.User{}, err
	}

	if patch.Name.Present && !patch.Name.Null {
		patch.Name.Value = strings.TrimSpace(patch.Name.Value)
	}
	if patch.Phone.Present && !patch.Phone.Null {
		patch.Phone.Value = strings.TrimSpace(patch.Phone.Value)
		if patch.Phone.Value == "" {
			patch.Phone.Null = true // empty string → clear phone (set NULL)
		}
	}

	return s.repo.Patch(ctx, id, patch, version)
}

func validateCreateUser(req model.CreateUserRequest) error {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return apperror.NewInvalidInputError("name is required")
	}
	nameLen := utf8.RuneCountInString(name)
	if nameLen < 3 {
		return apperror.NewInvalidInputError("name must be at least 3 characters")
	}
	if nameLen > 100 {
		return apperror.NewInvalidInputError("name must be at most 100 characters")
	}

	if req.Phone != nil {
		if err := validatePhone(*req.Phone); err != nil {
			return err
		}
	}

	return nil
}

func validateUserPatch(patch model.UserPatch) error {
	if patch.Name.Present && !patch.Name.Null {
		name := strings.TrimSpace(patch.Name.Value)
		if name == "" {
			return apperror.NewInvalidInputError("name cannot be empty")
		}
		nameLen := utf8.RuneCountInString(name)
		if nameLen < 3 {
			return apperror.NewInvalidInputError("name must be at least 3 characters")
		}
		if nameLen > 100 {
			return apperror.NewInvalidInputError("name must be at most 100 characters")
		}
	}

	if patch.Phone.Present && !patch.Phone.Null {
		if err := validatePhone(patch.Phone.Value); err != nil {
			return err
		}
	}

	return nil
}

func validatePhone(phone string) error {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return nil // phone is optional
	}
	phoneLen := utf8.RuneCountInString(phone)
	if phoneLen < 10 {
		return apperror.NewInvalidInputError("phone must be at least 10 characters")
	}
	if phoneLen > 15 {
		return apperror.NewInvalidInputError("phone must be at most 15 characters")
	}
	if !phoneRegex.MatchString(phone) {
		return apperror.NewInvalidInputError("phone must start with '+' and contain only digits")
	}
	return nil
}
