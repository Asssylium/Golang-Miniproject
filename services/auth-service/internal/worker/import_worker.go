// Package worker implements the concurrent CSV bulk-import pipeline.
//
// Architecture:
//   CSV reader → jobs channel → N goroutine workers → results channel → aggregator
//
// Each worker independently validates and creates one user. The main goroutine
// collects results and returns a processing summary.
package worker

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"sync"

	"capstone/auth-service/internal/model"
	"capstone/auth-service/internal/service"
)

const defaultWorkers = 10

// Job is a single row to process.
type Job struct {
	LineNum  int
	Username string
	Email    string
	Password string
	Role     string
}

// Result captures the outcome of a single job.
type Result struct {
	LineNum int
	UserID  string
	Error   string
}

// ImportSummary is returned to the caller.
type ImportSummary struct {
	Total     int      `json:"total"`
	Succeeded int      `json:"succeeded"`
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors,omitempty"`
}

// Run reads a CSV from r, spawns a worker pool, and returns a summary.
//
// Expected CSV columns (header required):
//
//	username,email,password,role
func Run(r io.Reader, svc service.AuthService, numWorkers int) ImportSummary {
	if numWorkers <= 0 {
		numWorkers = defaultWorkers
	}

	jobs := make(chan Job, numWorkers*2)
	results := make(chan Result, numWorkers*2)
	var wg sync.WaitGroup

	// Launch worker pool.
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				results <- process(job, svc)
			}
		}()
	}

	// Close results when all workers are done.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Feed jobs from CSV in the background.
	go func() {
		defer close(jobs)
		reader := csv.NewReader(r)
		reader.TrimLeadingSpace = true

		header, err := reader.Read() // skip header
		if err != nil {
			return
		}
		if len(header) < 4 {
			return
		}

		line := 1
		for {
			record, err := reader.Read()
			if err == io.EOF {
				break
			}
			line++
			if err != nil || len(record) < 4 {
				results <- Result{LineNum: line, Error: fmt.Sprintf("line %d: malformed row", line)}
				continue
			}
			jobs <- Job{
				LineNum:  line,
				Username: strings.TrimSpace(record[0]),
				Email:    strings.TrimSpace(record[1]),
				Password: strings.TrimSpace(record[2]),
				Role:     strings.ToLower(strings.TrimSpace(record[3])),
			}
		}
	}()

	// Aggregate results.
	var summary ImportSummary
	for res := range results {
		summary.Total++
		if res.Error != "" {
			summary.Failed++
			summary.Errors = append(summary.Errors, res.Error)
		} else {
			summary.Succeeded++
		}
	}
	return summary
}

func process(job Job, svc service.AuthService) Result {
	if job.Role != string(model.RoleManager) && job.Role != string(model.RoleMember) {
		return Result{LineNum: job.LineNum, Error: fmt.Sprintf("line %d (%s): invalid role '%s'", job.LineNum, job.Email, job.Role)}
	}

	req := model.RegisterRequest{
		Username: job.Username,
		Email:    job.Email,
		Password: job.Password,
		Role:     model.Role(job.Role),
	}
	user, err := svc.Register(req)
	if err != nil {
		return Result{LineNum: job.LineNum, Error: fmt.Sprintf("line %d (%s): %s", job.LineNum, job.Email, err.Error())}
	}
	return Result{LineNum: job.LineNum, UserID: user.ID}
}
