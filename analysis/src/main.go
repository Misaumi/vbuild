package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"analysis/include"
)

var (
	repo       domain.ReportRepository = &MemReportRepo{}
	storingURL                         = "http://localhost:8081"
	client                             = &http.Client{Timeout: 10 * time.Second}
)

func main() {
	if u := os.Getenv("STORING_URL"); u != "" {
		storingURL = u
	}

	http.HandleFunc("POST /reports", createReport)
	http.HandleFunc("GET /reports/{id}", getReport)
	http.HandleFunc("GET /assignments/{id}/reports", assignmentReports)

	log.Println("analysis на :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

type reportRequest struct {
	Student    string `json:"student"`
	Assignment string `json:"assignment"`
	FileID     string `json:"file_id"`
	FileName   string `json:"file_name"`
}

// createReport скачивает файл из storing, проверяет его и сохраняет отчёт
func createReport(w http.ResponseWriter, r *http.Request) {
	var req reportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FileID == "" {
		writeError(w, http.StatusBadRequest, "нужны student, assignment, file_id")
		return
	}

	resp, err := client.Get(storingURL + "/files/" + req.FileID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "storing недоступен, файл не получить")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeError(w, http.StatusNotFound, "файл не найден в storing")
		return
	}
	data, _ := io.ReadAll(resp.Body)

	rep := domain.NewReport(newID(), req.Student, req.Assignment, req.FileID, req.FileName, data)
	repo.Save(rep)
	writeJSON(w, http.StatusCreated, rep)
}

func getReport(w http.ResponseWriter, r *http.Request) {
	rep, err := repo.Get(r.PathValue("id"))
	if errors.Is(err, domain.ErrReportNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// assignmentReports - сводка для преподавателя по одному заданию
func assignmentReports(w http.ResponseWriter, r *http.Request) {
	reports := repo.ListByAssignment(r.PathValue("id"))
	passed := 0
	for _, rep := range reports {
		if rep.Success {
			passed++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"assignment": r.PathValue("id"),
		"total":      len(reports),
		"passed":     passed,
		"failed":     len(reports) - passed,
		"reports":    reports,
	})
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
