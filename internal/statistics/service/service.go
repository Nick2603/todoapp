package service

import (
	"context"
	"time"

	"github.com/todoapp/internal/apperror"
	"github.com/todoapp/internal/statistics/model"
)

type Repository interface {
	GetStatistics(ctx context.Context, req model.GetStatisticsRequest) (model.Statistics, error)
}

type StatisticsService struct {
	repo Repository
}

func NewStatisticsService(repo Repository) *StatisticsService {
	return &StatisticsService{repo: repo}
}

func (s *StatisticsService) GetStatistics(ctx context.Context, req model.GetStatisticsRequest) (model.Statistics, error) {
	// Validate date formats if provided
	if req.From != "" {
		if _, err := time.Parse("2006-01-02", req.From); err != nil {
			return model.Statistics{}, apperror.NewInvalidInputError("invalid 'from' date format, expected YYYY-MM-DD")
		}
	}

	if req.To != "" {
		if _, err := time.Parse("2006-01-02", req.To); err != nil {
			return model.Statistics{}, apperror.NewInvalidInputError("invalid 'to' date format, expected YYYY-MM-DD")
		}
	}

	if req.From != "" && req.To != "" {
		from, _ := time.Parse("2006-01-02", req.From)
		to, _ := time.Parse("2006-01-02", req.To)
		if !from.Before(to) {
			return model.Statistics{}, apperror.NewInvalidInputError("'from' must be before 'to'")
		}
	}

	return s.repo.GetStatistics(ctx, req)
}
