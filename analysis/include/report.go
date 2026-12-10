package domain

import (
	"errors"
	"time"
)

var ErrReportNotFound = errors.New("отчёт не найден")

type Check struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Details string `json:"details"`
}

// Report - build report по одной сдаче
type Report struct {
	ID          string    `json:"id"`
	Student     string    `json:"student"`
	Assignment  string    `json:"assignment"`
	FileID      string    `json:"file_id"`
	FileName    string    `json:"file_name"`
	SubmittedAt time.Time `json:"submitted_at"`
	Status      string    `json:"status"`
	Success     bool      `json:"success"`
	Checks      []Check   `json:"checks"`
}

// NewReport прогоняет проверки и выставляет статус
func NewReport(id, student, assignment, fileID, fileName string, data []byte) Report {
	r := Report{
		ID:          id,
		Student:     student,
		Assignment:  assignment,
		FileID:      fileID,
		FileName:    fileName,
		SubmittedAt: time.Now(),
		Checks:      Analyze(data),
		Success:     true,
	}
	for _, c := range r.Checks {
		if !c.Passed {
			r.Success = false
		}
	}
	r.Status = "failed"
	if r.Success {
		r.Status = "success"
	}
	return r
}

// ReportRepository - порт хранилища отчётов, реализация в src
type ReportRepository interface {
	Save(r Report)
	Get(id string) (Report, error)
	ListByAssignment(assignment string) []Report
}
