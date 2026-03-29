package queue

import (
	"context"
	"fmt"
	"time"

	"veo3-manager/internal/database"
)

// runWorker is the main loop for a queue worker goroutine.
func (q *Queue) runWorker(ctx context.Context, workerID int) {
	defer q.wg.Done()

	q.logMessage(nil, "debug", fmt.Sprintf("Worker %d started", workerID))
	defer q.logMessage(nil, "debug", fmt.Sprintf("Worker %d stopped", workerID))

	for {
		// Check for cancellation
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Check for pause
		q.mu.Lock()
		pauseCh := q.pauseCh
		resumeCh := q.resumeCh
		q.mu.Unlock()

		select {
		case <-pauseCh:
			// Paused — wait for resume or cancel
			q.logMessage(nil, "debug", fmt.Sprintf("Worker %d paused", workerID))
			select {
			case <-resumeCh:
				q.logMessage(nil, "debug", fmt.Sprintf("Worker %d resumed", workerID))
				continue
			case <-ctx.Done():
				return
			}
		default:
		}

		// Pick next task
		task, err := q.pickNextTask()
		if err != nil {
			q.logMessage(nil, "error", fmt.Sprintf("Worker %d: failed to pick task: %v", workerID, err))
			sleepOrCancel(ctx, 2*time.Second)
			continue
		}
		if task == nil {
			// No pending tasks — poll after delay
			sleepOrCancel(ctx, 2*time.Second)
			continue
		}

		cfg := q.getConfig()

		q.logMessage(&task.ID, "info", fmt.Sprintf("Worker %d: processing task %d (type=%s)", workerID, task.ID, task.Type))
		q.emitTaskUpdate(task.ID, "running")
		q.emitProgress(task.ID, "started", fmt.Sprintf("Processing task %d", task.ID))

		// Execute with timeout
		taskCtx, taskCancel := context.WithTimeout(ctx, cfg.Timeout)
		execErr := q.executeTask(taskCtx, task)
		taskCancel()

		if execErr != nil {
			q.handleTaskError(task, execErr, cfg.MaxRetry)
		} else {
			q.handleTaskSuccess(task)
		}

		// Inter-task delay
		if cfg.Delay > 0 {
			sleepOrCancel(ctx, cfg.Delay)
		}
	}
}

// executeTask dispatches to the appropriate generator based on task type.
func (q *Queue) executeTask(ctx context.Context, task *database.Task) error {
	switch task.Type {
	case "text_to_video":
		q.emitProgress(task.ID, "generating", "Generating video from text prompt")
		// TODO: integrate with generator.GenerateTextToVideo(ctx, q.browser, task, q.outputDir)
		return nil

	case "image_prompt":
		q.emitProgress(task.ID, "generating", "Generating image from prompt")
		// TODO: integrate with generator.GenerateImageFromPrompt(ctx, q.browser, task, q.outputDir)
		return nil

	case "image_to_video":
		q.emitProgress(task.ID, "generating", "Generating video from image")
		// TODO: integrate with generator.GenerateImageToVideo(ctx, q.browser, task, q.outputDir)
		return nil

	default:
		return fmt.Errorf("unknown task type: %s", task.Type)
	}
}

func (q *Queue) handleTaskSuccess(task *database.Task) {
	if err := q.db.UpdateTaskStatus(task.ID, "completed"); err != nil {
		q.logMessage(&task.ID, "error", fmt.Sprintf("Failed to update task status: %v", err))
		return
	}
	q.emitTaskUpdate(task.ID, "completed")
	q.emitProgress(task.ID, "completed", "Task completed successfully")
	q.logMessage(&task.ID, "info", fmt.Sprintf("Task %d completed successfully", task.ID))
}

func (q *Queue) handleTaskError(task *database.Task, execErr error, maxRetry int) {
	q.logMessage(&task.ID, "error", fmt.Sprintf("Task %d failed: %v", task.ID, execErr))

	_ = q.db.IncrementRetryCount(task.ID)
	newRetryCount := task.RetryCount + 1

	if newRetryCount < maxRetry {
		if err := q.db.UpdateTaskStatus(task.ID, "pending"); err != nil {
			q.logMessage(&task.ID, "error", fmt.Sprintf("Failed to reset task status: %v", err))
		}
		q.emitTaskUpdate(task.ID, "pending")
		q.logMessage(&task.ID, "warn", fmt.Sprintf("Task %d will retry (%d/%d)", task.ID, newRetryCount, maxRetry))
	} else {
		if err := q.db.UpdateTaskStatus(task.ID, "error"); err != nil {
			q.logMessage(&task.ID, "error", fmt.Sprintf("Failed to set task error status: %v", err))
		}
		q.emitTaskUpdate(task.ID, "error")
		q.logMessage(&task.ID, "error", fmt.Sprintf("Task %d failed permanently after %d retries", task.ID, maxRetry))
	}
}

// sleepOrCancel blocks for the given duration or until the context is cancelled.
func sleepOrCancel(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
