package domain

import (
	"encoding/json"
	"time"
)

// Schedule merepresentasikan definisi job berulang (FR-11).
// TODO (M3): Lengkapi field sesuai kebutuhan cron/interval.
type Schedule struct {
	ID         string          `json:"id"`
	QueueName  string          `json:"queueName"`
	Payload    json.RawMessage `json:"payload"`
	CronExpr   *string         `json:"cronExpr,omitempty"`
	IntervalMs *int64          `json:"intervalMs,omitempty"`
	Timezone   string          `json:"timezone"`
	NextRunAt  time.Time       `json:"nextRunAt"`
	Enabled    bool            `json:"enabled"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}
