package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	transport "github.com/todoapp/internal/transport"
	"github.com/todoapp/internal/user/model"
)

type Service interface {
	CreateUser(ctx context.Context, req model.CreateUserRequest) (model.User, error)
	GetUsers(ctx context.Context, limit, offset int) ([]model.User, error)
	GetUser(ctx context.Context, id string) (model.User, error)
	DeleteUser(ctx context.Context, id string) error
	PatchUser(ctx context.Context, id string, patch model.UserPatch, version int) (model.User, error)
}

type UserHandler struct {
	service Service
}

func NewUserHandler(service Service) *UserHandler {
	return &UserHandler{service: service}
}

type patchUserRequest struct {
	model.UserPatch
	Version int `json:"version"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req model.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		transport.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	users, err := h.service.GetUsers(r.Context(), limit, offset)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, users)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	user, err := h.service.GetUser(r.Context(), id)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.DeleteUser(r.Context(), id); err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req patchUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		transport.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.service.PatchUser(r.Context(), id, req.UserPatch, req.Version)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, user)
}
