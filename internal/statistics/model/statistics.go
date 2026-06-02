package model

type Statistics struct {
	TotalCreated      int     `json:"total_created"`
	TotalCompleted    int     `json:"total_completed"`
	CompletionPercent float64 `json:"completion_percent"`
	AvgCompletionTime *string `json:"avg_completion_time"` // human-readable duration, null if no completed tasks
}

type GetStatisticsRequest struct {
	UserID string // optional: filter by user
	From   string // optional: YYYY-MM-DD start of period (inclusive)
	To     string // optional: YYYY-MM-DD end of period (exclusive, half-open interval)
}
