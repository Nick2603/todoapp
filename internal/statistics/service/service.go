package service

import (
	"context"
	"sync"
	"time"

	"github.com/todoapp/internal/apperror"
	"github.com/todoapp/internal/statistics/model"
)

const statsCacheTTL = 5 * time.Second

type Repository interface {
	GetStatistics(ctx context.Context, req model.GetStatisticsRequest) (model.Statistics, error)
}

type cachedEntry struct {
	stats     model.Statistics
	expiresAt time.Time
}

type StatisticsService struct {
	repo  Repository
	mu    sync.RWMutex
	cache map[string]cachedEntry
}

func NewStatisticsService(repo Repository) *StatisticsService {
	return &StatisticsService{
		repo:  repo,
		cache: make(map[string]cachedEntry),
	}
}

func (s *StatisticsService) GetStatistics(ctx context.Context, req model.GetStatisticsRequest) (model.Statistics, error) {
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

	key := req.UserID + "|" + req.From + "|" + req.To

	// Fast path: try the cache under a read lock (non-blocking for other readers).
	s.mu.RLock()
	if entry, ok := s.cache[key]; ok && time.Now().Before(entry.expiresAt) {
		s.mu.RUnlock()
		return entry.stats, nil
	}
	s.mu.RUnlock()

	// Slow path: hit the DB, then store the result.
	stats, err := s.repo.GetStatistics(ctx, req)
	if err != nil {
		return model.Statistics{}, err
	}

	s.mu.Lock()
	s.cache[key] = cachedEntry{
		stats:     stats,
		expiresAt: time.Now().Add(statsCacheTTL),
	}
	s.mu.Unlock()

	return stats, nil
}
