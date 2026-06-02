package apperror

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrInvalidInput  = errors.New("invalid input")
	ErrConflict      = errors.New("conflict")
	ErrInternal      = errors.New("internal server error")
)

type AppError struct {
	Err     error
	Message string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Err.Error(), e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewNotFoundError(msg string) *AppError {
	return &AppError{Err: ErrNotFound, Message: msg}
}

func NewAlreadyExistsError(msg string) *AppError {
	return &AppError{Err: ErrAlreadyExists, Message: msg}
}

func NewInvalidInputError(msg string) *AppError {
	return &AppError{Err: ErrInvalidInput, Message: msg}
}

func NewConflictError(msg string) *AppError {
	return &AppError{Err: ErrConflict, Message: msg}
}

func NewInternalError(msg string) *AppError {
	return &AppError{Err: ErrInternal, Message: msg}
}
