package project

import (
	"encoding/json"
	"fmt"
	"os"

	"veo3-manager/internal/database"
)

// ImportFromFile reads a project export JSON file and imports it into the database.
// A new project is created with new IDs; original IDs are not preserved.
func ImportFromFile(db *database.DB, filePath string) (*database.Project, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	return ImportFromJSON(db, data)
}

// ImportFromJSON imports a project from JSON bytes.
func ImportFromJSON(db *database.DB, data []byte) (*database.Project, error) {
	var export ProjectExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("unmarshal export: %w", err)
	}

	if export.Project.Name == "" {
		return nil, fmt.Errorf("invalid export: project name is empty")
	}

	// Create the project
	project, err := db.CreateProject(
		export.Project.Name,
		export.Project.Type,
		export.Project.ConfigJSON,
	)
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}

	// Import tasks with the new project ID, resetting status to pending
	if len(export.Tasks) > 0 {
		tasksToCreate := make([]database.Task, len(export.Tasks))
		for i, t := range export.Tasks {
			tasksToCreate[i] = database.Task{
				ProjectID:  project.ID,
				Type:       t.Type,
				Prompt:     t.Prompt,
				Model:      t.Model,
				ConfigJSON: t.ConfigJSON,
			}
		}

		_, err := db.CreateTasks(tasksToCreate)
		if err != nil {
			return nil, fmt.Errorf("create tasks: %w", err)
		}
	}

	return &project, nil
}
