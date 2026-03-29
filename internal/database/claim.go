package database

import (
	"database/sql"
	"fmt"
)

// ClaimNextPendingTask atomically finds the next pending task and sets it to running.
// Returns the claimed task, or sql.ErrNoRows if no pending tasks exist.
func (db *DB) ClaimNextPendingTask() (Task, error) {
	tx, err := db.writer.Begin()
	if err != nil {
		return Task{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRow(
		`SELECT id FROM tasks WHERE status = 'pending' ORDER BY created_at ASC LIMIT 1`,
	).Scan(&id)
	if err == sql.ErrNoRows {
		return Task{}, sql.ErrNoRows
	}
	if err != nil {
		return Task{}, fmt.Errorf("select pending task: %w", err)
	}

	_, err = tx.Exec(
		`UPDATE tasks SET status = 'running', updated_at = CURRENT_TIMESTAMP WHERE id = ?`, id,
	)
	if err != nil {
		return Task{}, fmt.Errorf("update task to running: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Task{}, fmt.Errorf("commit: %w", err)
	}

	return db.GetTask(id)
}

// CountTasksByStatus returns the count of tasks with the given status.
func (db *DB) CountTasksByStatus(status string) (int, error) {
	var count int
	err := db.reader.QueryRow("SELECT COUNT(*) FROM tasks WHERE status = ?", status).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count tasks by status: %w", err)
	}
	return count, nil
}

// GetTasksByProjectID returns all tasks for a project.
func (db *DB) GetTasksByProjectID(projectID int64) ([]Task, error) {
	pid := projectID
	return db.GetTasks(TaskFilter{ProjectID: &pid, Limit: 10000})
}
