package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/todoapp/internal/statistics/model"
)

type StatisticsRepository struct {
	pool *pgxpool.Pool
}

func NewStatisticsRepository(pool *pgxpool.Pool) *StatisticsRepository {
	return &StatisticsRepository{pool: pool}
}

// GetStatistics fetches aggregate task metrics with optional filters.
// Uses half-open interval [from, to) for date range.
func (r *StatisticsRepository) GetStatistics(ctx context.Context, req model.GetStatisticsRequest) (model.Statistics, error) {
	// Build WHERE clause dynamically
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if req.UserID != "" {
		where += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, req.UserID)
		argIdx++
	}

	if req.From != "" {
		where += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, req.From)
		argIdx++
	}

	if req.To != "" {
		where += fmt.Sprintf(" AND created_at < $%d", argIdx)
		args = append(args, req.To)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			COUNT(*) AS total_created,
			COUNT(*) FILTER (WHERE completed = true) AS total_completed,
			CASE
				WHEN COUNT(*) = 0 THEN 0
				ELSE ROUND(
					COUNT(*) FILTER (WHERE completed = true)::numeric / COUNT(*)::numeric * 100,
					2
				)
			END AS completion_percent,
			AVG(completed_at - created_at) FILTER (WHERE completed = true)::text AS avg_completion_time
		FROM tasks
		%s
	`, where)

	var stats model.Statistics
	var avgInterval *string

	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&stats.TotalCreated,
		&stats.TotalCompleted,
		&stats.CompletionPercent,
		&avgInterval,
	)
	if err != nil {
		return model.Statistics{}, fmt.Errorf("get statistics: %w", err)
	}

	stats.AvgCompletionTime = avgInterval

	return stats, nil
}
