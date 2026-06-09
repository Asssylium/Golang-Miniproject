package models

// ImportJob represents a bulk import job
type ImportJob struct {
	JobID     string   `json:"job_id"`
	Status    string   `json:"status"` // "pending", "processing", "completed", "failed"
	TotalRows int      `json:"total_rows"`
	Success   int      `json:"success"`
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors,omitempty"`
}

// UserRow represents a row from CSV import
type UserRow struct {
	Username string
	Email    string
	Password string
	Role     string
}

// ImportResult represents the result of processing one row
type ImportResult struct {
	Success bool
	Error   string
}
