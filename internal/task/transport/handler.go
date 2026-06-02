package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/todoapp/internal/task/model"
	transport "github.com/todoapp/internal/transport"
)

type Service interface {
	CreateTask(ctx context.Context, req model.CreateTaskRequest) (model.Task, error)
	GetTasks(ctx context.Context, req model.GetTasksRequest) ([]model.Task, error)
	GetTasksByUser(ctx context.Context, userID string, limit, offset int) ([]model.Task, error)
	GetTask(ctx context.Context, id string) (model.Task, error)
	DeleteTask(ctx context.Context, id string) error
	PatchTask(ctx context.Context, id string, patch model.TaskPatch, version int) (model.Task, error)
}

type TaskHandler struct {
	service Service
}

func NewTaskHandler(service Service) *TaskHandler {
	return &TaskHandler{service: service}
}

type patchTaskRequest struct {
	model.TaskPatch
	Version int `json:"version"`
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		transport.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	task, err := h.service.CreateTask(r.Context(), req)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	req := model.GetTasksRequest{
		Limit:  limit,
		Offset: offset,
	}

	tasks, err := h.service.GetTasks(r.Context(), req)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, tasks)
}

// GetTasksByUser returns tasks for a specific user: GET /api/v1/users/{user_id}/tasks
func (h *TaskHandler) GetTasksByUser(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("user_id")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	tasks, err := h.service.GetTasksByUser(r.Context(), userID, limit, offset)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	task, err := h.service.GetTask(r.Context(), id)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.DeleteTask(r.Context(), id); err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) PatchTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req patchTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		transport.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	task, err := h.service.PatchTask(r.Context(), id, req.TaskPatch, req.Version)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, task)
}
