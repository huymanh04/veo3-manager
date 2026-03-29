package database

import (
	"database/sql"
	"fmt"
)

func (db *DB) CreateProject(name, typ, configJSON string) (Project, error) {
	res, err := db.writer.Exec(
		"INSERT INTO projects (name, type, config_json) VALUES (?, ?, ?)",
		name, typ, configJSON,
	)
	if err != nil {
		return Project{}, fmt.Errorf("create project: %w", err)
	}
	id, _ := res.LastInsertId()
	return db.GetProject(id)
}

func (db *DB) GetProject(id int64) (Project, error) {
	var p Project
	err := db.reader.QueryRow(
		"SELECT id, name, type, config_json, created_at FROM projects WHERE id = ?", id,
	).Scan(&p.ID, &p.Name, &p.Type, &p.ConfigJSON, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return Project{}, fmt.Errorf("project %d not found", id)
	}
	if err != nil {
		return Project{}, fmt.Errorf("get project: %w", err)
	}
	return p, nil
}

func (db *DB) GetProjects() ([]Project, error) {
	rows, err := db.reader.Query("SELECT id, name, type, config_json, created_at FROM projects ORDER BY created_at DESC")
	if err != nil {
		return nil, fmt.Errorf("get projects: %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.ConfigJSON, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (db *DB) UpdateProject(id int64, name, configJSON string) error {
	res, err := db.writer.Exec(
		"UPDATE projects SET name = ?, config_json = ? WHERE id = ?",
		name, configJSON, id,
	)
	if err != nil {
		return fmt.Errorf("update project: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("project %d not found", id)
	}
	return nil
}

func (db *DB) DeleteProject(id int64) error {
	res, err := db.writer.Exec("DELETE FROM projects WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("project %d not found", id)
	}
	return nil
}
