package queue

import (
	"database/sql"
	"strconv"
	"time"

	"veo3-manager/internal/database"
)

// QueueConfig holds runtime configuration read from the settings table.
type QueueConfig struct {
	Threads    int
	Delay      time.Duration
	MaxRetry   int
	Timeout    time.Duration
	ClearCache bool
}

// DefaultConfig returns sensible defaults when settings are missing.
func DefaultConfig() QueueConfig {
	return QueueConfig{
		Threads:    1,
		Delay:      2 * time.Second,
		MaxRetry:   3,
		Timeout:    5 * time.Minute,
		ClearCache: false,
	}
}

// pickNextTask atomically claims the next pending task from the database.
// Returns nil, nil if no tasks are available.
func (q *Queue) pickNextTask() (*database.Task, error) {
	task, err := q.db.ClaimNextPendingTask()
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// getConfig reads queue configuration from the database settings table.
func (q *Queue) getConfig() QueueConfig {
	cfg := DefaultConfig()

	if v, err := q.db.GetSetting("queue_threads"); err == nil && v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Threads = n
		}
	}

	if v, err := q.db.GetSetting("queue_delay"); err == nil && v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.Delay = time.Duration(n) * time.Second
		}
	}

	if v, err := q.db.GetSetting("queue_max_retry"); err == nil && v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.MaxRetry = n
		}
	}

	if v, err := q.db.GetSetting("queue_timeout"); err == nil && v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Timeout = time.Duration(n) * time.Second
		}
	}

	if v, err := q.db.GetSetting("queue_clear_cache"); err == nil {
		cfg.ClearCache = v == "true" || v == "1"
	}

	return cfg
}
