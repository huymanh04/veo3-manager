package queue

import (
	"context"
	"fmt"
	"sync"

	"veo3-manager/internal/browser"
	"veo3-manager/internal/database"
)

// QueueStatus represents the current state of the task queue.
type QueueStatus string

const (
	QueueIdle    QueueStatus = "idle"
	QueueRunning QueueStatus = "running"
	QueuePaused  QueueStatus = "paused"
)

// Queue manages task execution backed by SQLite.
type Queue struct {
	db        *database.DB
	browser   *browser.BrowserManager
	status    QueueStatus
	workers   int
	cancel    context.CancelFunc
	pauseCh   chan struct{}
	resumeCh  chan struct{}
	mu        sync.Mutex
	wg        sync.WaitGroup
	outputDir string

	onTaskUpdate  func(taskID int64, status string)
	onProgress    func(taskID int64, step string, message string)
	onLog         func(taskID *int64, level string, message string)
	onQueueStatus func(status QueueStatus)
}

// NewQueue creates a new Queue instance.
func NewQueue(db *database.DB, bm *browser.BrowserManager, outputDir string) *Queue {
	return &Queue{
		db:        db,
		browser:   bm,
		status:    QueueIdle,
		outputDir: outputDir,
		pauseCh:   make(chan struct{}),
		resumeCh:  make(chan struct{}),
	}
}

// SetCallbacks sets the event callbacks for the queue.
func (q *Queue) SetCallbacks(
	onTaskUpdate func(taskID int64, status string),
	onProgress func(taskID int64, step string, message string),
	onLog func(taskID *int64, level string, message string),
	onQueueStatus func(status QueueStatus),
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.onTaskUpdate = onTaskUpdate
	q.onProgress = onProgress
	q.onLog = onLog
	q.onQueueStatus = onQueueStatus
}

// Start begins processing tasks with the given number of worker goroutines.
func (q *Queue) Start(workers int) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.status == QueueRunning {
		return fmt.Errorf("queue is already running")
	}

	if workers <= 0 {
		workers = 1
	}
	q.workers = workers

	ctx, cancel := context.WithCancel(context.Background())
	q.cancel = cancel
	q.pauseCh = make(chan struct{})
	q.resumeCh = make(chan struct{})

	for i := 0; i < workers; i++ {
		q.wg.Add(1)
		go q.runWorker(ctx, i+1)
	}

	q.setStatusLocked(QueueRunning)
	q.logMessage(nil, "info", fmt.Sprintf("Queue started with %d workers", workers))
	return nil
}

// Pause signals workers to pause after their current task completes.
func (q *Queue) Pause() error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.status != QueueRunning {
		return fmt.Errorf("queue is not running")
	}

	// Signal pause by closing pauseCh
	close(q.pauseCh)
	q.setStatusLocked(QueuePaused)
	q.logMessage(nil, "info", "Queue paused")
	return nil
}

// Resume signals paused workers to continue processing.
func (q *Queue) Resume() error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.status != QueuePaused {
		return fmt.Errorf("queue is not paused")
	}

	// Create new pause channel and signal resume
	q.pauseCh = make(chan struct{})
	close(q.resumeCh)
	q.resumeCh = make(chan struct{})
	q.setStatusLocked(QueueRunning)
	q.logMessage(nil, "info", "Queue resumed")
	return nil
}

// Stop cancels all workers and waits for them to finish.
func (q *Queue) Stop() error {
	q.mu.Lock()
	if q.status == QueueIdle {
		q.mu.Unlock()
		return fmt.Errorf("queue is not running")
	}

	if q.cancel != nil {
		q.cancel()
	}

	// If paused, resume workers so they can see the cancellation
	if q.status == QueuePaused {
		close(q.resumeCh)
	}
	q.mu.Unlock()

	q.wg.Wait()

	q.mu.Lock()
	q.setStatusLocked(QueueIdle)
	q.logMessage(nil, "info", "Queue stopped")
	q.mu.Unlock()
	return nil
}

// GetStatus returns the current queue status.
func (q *Queue) GetStatus() QueueStatus {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.status
}

// GetProgress returns total, completed, and failed task counts.
func (q *Queue) GetProgress() (total, completed, failed int) {
	stats, err := q.db.GetDashboardStats()
	if err != nil {
		return 0, 0, 0
	}
	return stats.Total, stats.Completed, stats.Failed
}

func (q *Queue) setStatusLocked(s QueueStatus) {
	q.status = s
	if q.onQueueStatus != nil {
		go q.onQueueStatus(s)
	}
}

func (q *Queue) logMessage(taskID *int64, level, message string) {
	if q.onLog != nil {
		go q.onLog(taskID, level, message)
	}
	// Also persist to DB
	_, _ = q.db.AddLog(taskID, level, message)
}

func (q *Queue) emitTaskUpdate(taskID int64, status string) {
	if q.onTaskUpdate != nil {
		go q.onTaskUpdate(taskID, status)
	}
}

func (q *Queue) emitProgress(taskID int64, step, message string) {
	if q.onProgress != nil {
		go q.onProgress(taskID, step, message)
	}
}
