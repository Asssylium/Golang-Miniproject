package processor

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/Asssylium/golang-capstone/internal/worker/models"
	"github.com/Asssylium/golang-capstone/pkg/httpclient"
	redisClient "github.com/Asssylium/golang-capstone/pkg/redis"
)

// ImportProcessor handles bulk user import
type ImportProcessor struct {
	redis          *redisClient.Client
	httpClient     *httpclient.Client
	authServiceURL string
	workerPoolSize int
}

// NewImportProcessor creates a new import processor
func NewImportProcessor(redis *redisClient.Client, authServiceURL string) *ImportProcessor {
	return &ImportProcessor{
		redis:          redis,
		httpClient:     httpclient.NewClient(),
		authServiceURL: authServiceURL,
		workerPoolSize: 10, // 10 concurrent workers
	}
}

// ProcessCSV processes a CSV file and imports users concurrently
func (p *ImportProcessor) ProcessCSV(csvContent []byte) (string, error) {
	// Generate job ID
	jobID := uuid.New().String()

	// Parse CSV
	rows, err := p.parseCSV(csvContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse CSV: %w", err)
	}

	if len(rows) == 0 {
		return "", fmt.Errorf("CSV file is empty")
	}

	// Store initial job status in Redis
	job := &models.ImportJob{
		JobID:     jobID,
		Status:    "processing",
		TotalRows: len(rows),
		Success:   0,
		Failed:    0,
		Errors:    []string{},
	}

	if err := p.saveJobStatus(context.Background(), job); err != nil {
		return "", fmt.Errorf("failed to save job status: %w", err)
	}

	// Process rows concurrently in background
	go p.processRowsConcurrently(jobID, rows)

	return jobID, nil
}

// processRowsConcurrently processes rows using a worker pool
func (p *ImportProcessor) processRowsConcurrently(jobID string, rows []models.UserRow) {
	// Create channels
	jobChan := make(chan models.UserRow, len(rows))
	resultChan := make(chan models.ImportResult, len(rows))

	// Start worker pool
	for i := 0; i < p.workerPoolSize; i++ {
		go p.worker(jobChan, resultChan)
	}

	// Send jobs to workers
	for _, row := range rows {
		jobChan <- row
	}
	close(jobChan)

	// Collect results
	var successCount, failedCount int
	var errors []string

	for i := 0; i < len(rows); i++ {
		result := <-resultChan
		if result.Success {
			successCount++
		} else {
			failedCount++
			errors = append(errors, result.Error)
		}
	}

	// Update job status in Redis
	ctx := context.Background()
	job := &models.ImportJob{
		JobID:     jobID,
		Status:    "completed",
		TotalRows: len(rows),
		Success:   successCount,
		Failed:    failedCount,
		Errors:    errors,
	}

	p.saveJobStatus(ctx, job)
}

// worker processes user creation requests
func (p *ImportProcessor) worker(jobs <-chan models.UserRow, results chan<- models.ImportResult) {
	for row := range jobs {
		result := p.createUser(row)
		results <- result
	}
}

// createUser creates a single user via Auth Service
func (p *ImportProcessor) createUser(row models.UserRow) models.ImportResult {
	// Validate row
	if err := p.validateRow(row); err != nil {
		return models.ImportResult{
			Success: false,
			Error:   fmt.Sprintf("validation error for %s: %v", row.Email, err),
		}
	}

	// Call Auth Service to create user
	url := fmt.Sprintf("%s/auth/register", p.authServiceURL)
	payload := map[string]interface{}{
		"username": row.Username,
		"email":    row.Email,
		"password": row.Password,
		"role":     row.Role,
	}

	_, statusCode, err := p.httpClient.Post(url, payload, nil)
	if err != nil || statusCode != 201 {
		errorMsg := fmt.Sprintf("failed to create user %s", row.Email)
		if err != nil {
			errorMsg += fmt.Sprintf(": %v", err)
		}
		return models.ImportResult{
			Success: false,
			Error:   errorMsg,
		}
	}

	return models.ImportResult{
		Success: true,
	}
}

// validateRow validates a user row
func (p *ImportProcessor) validateRow(row models.UserRow) error {
	if row.Username == "" {
		return fmt.Errorf("username is required")
	}
	if row.Email == "" {
		return fmt.Errorf("email is required")
	}
	if row.Password == "" {
		return fmt.Errorf("password is required")
	}
	if row.Role != "manager" && row.Role != "member" {
		return fmt.Errorf("role must be 'manager' or 'member'")
	}
	return nil
}

// parseCSV parses CSV content into UserRows
func (p *ImportProcessor) parseCSV(content []byte) ([]models.UserRow, error) {
	reader := csv.NewReader(strings.NewReader(string(content)))

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Validate header
	expectedHeader := []string{"username", "email", "password", "role"}
	if len(header) != len(expectedHeader) {
		return nil, fmt.Errorf("invalid header: expected %v", expectedHeader)
	}

	// Read rows
	rows := make([]models.UserRow, 0)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read row: %w", err)
		}

		if len(record) != 4 {
			continue // Skip invalid rows
		}

		rows = append(rows, models.UserRow{
			Username: strings.TrimSpace(record[0]),
			Email:    strings.TrimSpace(record[1]),
			Password: strings.TrimSpace(record[2]),
			Role:     strings.TrimSpace(record[3]),
		})
	}

	return rows, nil
}

// saveJobStatus saves job status to Redis
func (p *ImportProcessor) saveJobStatus(ctx context.Context, job *models.ImportJob) error {
	key := fmt.Sprintf("import_job:%s", job.JobID)
	jobJSON, err := json.Marshal(job)
	if err != nil {
		return err
	}

	// Store with 24 hour expiry
	return p.redis.SetWithExpiry(ctx, key, string(jobJSON), 24*time.Hour)
}

// GetJobStatus retrieves job status from Redis
func (p *ImportProcessor) GetJobStatus(ctx context.Context, jobID string) (*models.ImportJob, error) {
	key := fmt.Sprintf("import_job:%s", jobID)
	jobJSON, err := p.redis.GetString(ctx, key)
	if err != nil {
		return nil, err
	}

	var job models.ImportJob
	if err := json.Unmarshal([]byte(jobJSON), &job); err != nil {
		return nil, err
	}

	return &job, nil
}
