package database

type Project struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	ConfigJSON string `json:"config_json"`
	CreatedAt  string `json:"created_at"`
}

type Task struct {
	ID         int64    `json:"id"`
	ProjectID  int64    `json:"project_id"`
	Type       string   `json:"type"`
	Prompt     string   `json:"prompt"`
	Status     string   `json:"status"`
	Model      string   `json:"model"`
	ConfigJSON string   `json:"config_json"`
	RetryCount int      `json:"retry_count"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
	Outputs    []Output `json:"outputs,omitempty"`
}

type Output struct {
	ID            int64  `json:"id"`
	TaskID        int64  `json:"task_id"`
	FilePath      string `json:"file_path"`
	FileType      string `json:"file_type"`
	ThumbnailPath string `json:"thumbnail_path,omitempty"`
	CreatedAt     string `json:"created_at"`
}

type Setting struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type LogEntry struct {
	ID        int64  `json:"id"`
	TaskID    *int64 `json:"task_id,omitempty"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
}

type TaskFilter struct {
	ProjectID *int64  `json:"project_id,omitempty"`
	Status    *string `json:"status,omitempty"`
	Type      *string `json:"type,omitempty"`
	Search    *string `json:"search,omitempty"`
	Limit     int     `json:"limit"`
	Offset    int     `json:"offset"`
}

type DashboardStats struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Running   int `json:"running"`
}
