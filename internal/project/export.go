package project

import (
	"encoding/json"
	"fmt"
	"os"

	"veo3-manager/internal/database"
)

// ProjectExport is the serialization format for project import/export.
type ProjectExport struct {
	Version int             `json:"version"`
	Project database.Project `json:"project"`
	Tasks   []database.Task  `json:"tasks"`
}

// ExportProject serializes a project and all its tasks to JSON bytes.
func ExportProject(db *database.DB, projectID int64) ([]byte, error) {
	project, err := db.GetProject(projectID)
	if err != nil {
		return nil, fmt.Errorf("get project: %w", err)
	}

	tasks, err := db.GetTasksByProjectID(projectID)
	if err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}

	// Load outputs for each task
	for i := range tasks {
		outputs, err := db.GetOutputsByTaskID(tasks[i].ID)
		if err != nil {
			return nil, fmt.Errorf("get outputs for task %d: %w", tasks[i].ID, err)
		}
		tasks[i].Outputs = outputs
	}

	export := ProjectExport{
		Version: 1,
		Project: project,
		Tasks:   tasks,
	}

	data, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal export: %w", err)
	}
	return data, nil
}

// ExportToFile writes the project export to a file.
func ExportToFile(db *database.DB, projectID int64, filePath string) error {
	data, err := ExportProject(db, projectID)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	return nil
}
