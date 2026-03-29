package database

import "fmt"

func (db *DB) AddLog(taskID *int64, level, message string) (LogEntry, error) {
	res, err := db.writer.Exec(
		"INSERT INTO logs (task_id, level, message) VALUES (?, ?, ?)",
		taskID, level, message,
	)
	if err != nil {
		return LogEntry{}, fmt.Errorf("add log: %w", err)
	}
	id, _ := res.LastInsertId()

	var entry LogEntry
	err = db.reader.QueryRow(
		"SELECT id, task_id, level, message, created_at FROM logs WHERE id = ?", id,
	).Scan(&entry.ID, &entry.TaskID, &entry.Level, &entry.Message, &entry.CreatedAt)
	if err != nil {
		return LogEntry{}, fmt.Errorf("get log: %w", err)
	}
	return entry, nil
}

func (db *DB) GetLogs(taskID *int64, limit int) ([]LogEntry, error) {
	if limit <= 0 {
		limit = 100
	}

	var query string
	var args []interface{}

	if taskID != nil {
		query = "SELECT id, task_id, level, message, created_at FROM logs WHERE task_id = ? ORDER BY created_at DESC LIMIT ?"
		args = []interface{}{*taskID, limit}
	} else {
		query = "SELECT id, task_id, level, message, created_at FROM logs ORDER BY created_at DESC LIMIT ?"
		args = []interface{}{limit}
	}

	rows, err := db.reader.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get logs: %w", err)
	}
	defer rows.Close()

	var entries []LogEntry
	for rows.Next() {
		var e LogEntry
		if err := rows.Scan(&e.ID, &e.TaskID, &e.Level, &e.Message, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan log: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (db *DB) ClearLogs() error {
	_, err := db.writer.Exec("DELETE FROM logs")
	if err != nil {
		return fmt.Errorf("clear logs: %w", err)
	}
	return nil
}
