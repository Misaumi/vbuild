package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

var (
	storingURL  = "http://localhost:8081"
	analysisURL = "http://localhost:8082"
	client      = &http.Client{Timeout: 15 * time.Second}
)

func main() {
	if u := os.Getenv("STORING_URL"); u != "" {
		storingURL = u
	}
	if u := os.Getenv("ANALYSIS_URL"); u != "" {
		analysisURL = u
	}

	http.HandleFunc("POST /submissions", submit)
	http.HandleFunc("GET /files/{id}", getFile)
	http.HandleFunc("GET /reports/{id}", getReport)
	http.HandleFunc("GET /assignments/{id}/reports", assignmentReports)
	http.HandleFunc("GET /assignments/{id}/card", assignmentCard)

	log.Println("gateway на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
