package database

import (
	"database/sql"
	"fmt"
	"strings"
)

func (db *DB) CreateTask(projectID int64, typ, prompt, model, configJSON string) (Task, error) {
	res, err := db.writer.Exec(
		"INSERT INTO tasks (project_id, type, prompt, model, config_json) VALUES (?, ?, ?, ?, ?)",
		projectID, typ, prompt, model, configJSON,
	)
	if err != nil {
		return Task{}, fmt.Errorf("create task: %w", err)
	}
	id, _ := res.LastInsertId()
	return db.GetTask(id)
}

func (db *DB) CreateTasks(tasks []Task) ([]Task, error) {
	tx, err := db.writer.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT INTO tasks (project_id, type, prompt, model, config_json) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		return nil, fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	var ids []int64
	for _, t := range tasks {
		res, err := stmt.Exec(t.ProjectID, t.Type, t.Prompt, t.Model, t.ConfigJSON)
		if err != nil {
			return nil, fmt.Errorf("insert task: %w", err)
		}
		id, _ := res.LastInsertId()
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	var result []Task
	for _, id := range ids {
		t, err := db.GetTask(id)
		if err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, nil
}

func (db *DB) GetTask(id int64) (Task, error) {
	var t Task
	err := db.reader.QueryRow(
		`SELECT id, project_id, type, prompt, status, model, config_json, retry_count, created_at, updated_at
		 FROM tasks WHERE id = ?`, id,
	).Scan(&t.ID, &t.ProjectID, &t.Type, &t.Prompt, &t.Status, &t.Model, &t.ConfigJSON, &t.RetryCount, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return Task{}, fmt.Errorf("task %d not found", id)
	}
	if err != nil {
		return Task{}, fmt.Errorf("get task: %w", err)
	}

	outputs, err := db.GetOutputsByTaskID(id)
	if err != nil {
		return Task{}, err
	}
	t.Outputs = outputs
	return t, nil
}

func (db *DB) GetTasks(filter TaskFilter) ([]Task, error) {
	var where []string
	var args []interface{}

	if filter.ProjectID != nil {
		where = append(where, "project_id = ?")
		args = append(args, *filter.ProjectID)
	}
	if filter.Status != nil {
		where = append(where, "status = ?")
		args = append(args, *filter.Status)
	}
	if filter.Type != nil {
		where = append(where, "type = ?")
		args = append(args, *filter.Type)
	}
	if filter.Search != nil && *filter.Search != "" {
		where = append(where, "prompt LIKE ?")
		args = append(args, "%"+*filter.Search+"%")
	}

	query := "SELECT id, project_id, type, prompt, status, model, config_json, retry_count, created_at, updated_at FROM tasks"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY created_at DESC"

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", limit, filter.Offset)

	rows, err := db.reader.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Type, &t.Prompt, &t.Status, &t.Model, &t.ConfigJSON, &t.RetryCount, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Load outputs cho mỗi task
	for i := range tasks {
		outputs, err := db.GetOutputsByTaskID(tasks[i].ID)
		if err == nil {
			tasks[i].Outputs = outputs
		}
	}
	return tasks, nil
}

func (db *DB) UpdateTaskStatus(id int64, status string) error {
	res, err := db.writer.Exec(
		"UPDATE tasks SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		status, id,
	)
	if err != nil {
		return fmt.Errorf("update task status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("task %d not found", id)
	}
	return nil
}

func (db *DB) IncrementRetryCount(id int64) error {
	res, err := db.writer.Exec(
		"UPDATE tasks SET retry_count = retry_count + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?", id,
	)
	if err != nil {
		return fmt.Errorf("increment retry: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("task %d not found", id)
	}
	return nil
}

func (db *DB) DeleteTasks(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	_, err := db.writer.Exec(
		"DELETE FROM tasks WHERE id IN ("+strings.Join(placeholders, ",")+")", args...,
	)
	if err != nil {
		return fmt.Errorf("delete tasks: %w", err)
	}
	return nil
}

func (db *DB) GetDashboardStats() (DashboardStats, error) {
	var s DashboardStats
	err := db.reader.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'completed' OR status = 'success' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'failed' OR status = 'error' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'running' THEN 1 ELSE 0 END), 0)
		FROM tasks
	`).Scan(&s.Total, &s.Completed, &s.Failed, &s.Running)
	if err != nil {
		return DashboardStats{}, fmt.Errorf("get stats: %w", err)
	}
	return s, nil
}

func (db *DB) GetRecentTasks(limit int) ([]Task, error) {
	if limit <= 0 {
		limit = 10
	}
	return db.GetTasks(TaskFilter{Limit: limit})
}
