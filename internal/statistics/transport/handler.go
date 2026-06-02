package transport

import (
	"context"
	"net/http"

	"github.com/todoapp/internal/statistics/model"
	transport "github.com/todoapp/internal/transport"
)

type Service interface {
	GetStatistics(ctx context.Context, req model.GetStatisticsRequest) (model.Statistics, error)
}

type StatisticsHandler struct {
	service Service
}

func NewStatisticsHandler(service Service) *StatisticsHandler {
	return &StatisticsHandler{service: service}
}

// GetStatistics: GET /api/v1/statistics?user_id=...&from=...&to=...
// All query params are optional: system-wide by default.
func (h *StatisticsHandler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	req := model.GetStatisticsRequest{
		UserID: r.URL.Query().Get("user_id"),
		From:   r.URL.Query().Get("from"),
		To:     r.URL.Query().Get("to"),
	}

	stats, err := h.service.GetStatistics(r.Context(), req)
	if err != nil {
		transport.HandleServiceError(w, err)
		return
	}

	transport.WriteJSON(w, http.StatusOK, stats)
}
