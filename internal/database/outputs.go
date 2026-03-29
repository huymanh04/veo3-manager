package database

import "fmt"

func (db *DB) CreateOutput(taskID int64, filePath, fileType, thumbnailPath string) (Output, error) {
	res, err := db.writer.Exec(
		"INSERT INTO outputs (task_id, file_path, file_type, thumbnail_path) VALUES (?, ?, ?, ?)",
		taskID, filePath, fileType, thumbnailPath,
	)
	if err != nil {
		return Output{}, fmt.Errorf("create output: %w", err)
	}
	id, _ := res.LastInsertId()

	var o Output
	err = db.reader.QueryRow(
		"SELECT id, task_id, file_path, file_type, thumbnail_path, created_at FROM outputs WHERE id = ?", id,
	).Scan(&o.ID, &o.TaskID, &o.FilePath, &o.FileType, &o.ThumbnailPath, &o.CreatedAt)
	if err != nil {
		return Output{}, fmt.Errorf("get output: %w", err)
	}
	return o, nil
}

func (db *DB) GetOutputsByTaskID(taskID int64) ([]Output, error) {
	rows, err := db.reader.Query(
		"SELECT id, task_id, file_path, file_type, thumbnail_path, created_at FROM outputs WHERE task_id = ? ORDER BY created_at ASC",
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("get outputs: %w", err)
	}
	defer rows.Close()

	var outputs []Output
	for rows.Next() {
		var o Output
		if err := rows.Scan(&o.ID, &o.TaskID, &o.FilePath, &o.FileType, &o.ThumbnailPath, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan output: %w", err)
		}
		outputs = append(outputs, o)
	}
	return outputs, rows.Err()
}

func (db *DB) DeleteOutputsByTaskID(taskID int64) error {
	_, err := db.writer.Exec("DELETE FROM outputs WHERE task_id = ?", taskID)
	if err != nil {
		return fmt.Errorf("delete outputs: %w", err)
	}
	return nil
}
