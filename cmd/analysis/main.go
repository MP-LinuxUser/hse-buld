package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"hse-build/internal/config"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"time"
)

var reportIDPattern = regexp.MustCompile(`^[A-Z2-7]+$`)

type CheckResult struct {
	Success bool   `json:"success"`
	Details string `json:"details"`
}

type AnalyzeRequest struct {
	ArtifactID   string `json:"artifact_id"`
	SubmissionID string `json:"submission_id"`
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
}

type BuildReport struct {
	ID           string      `json:"id"`
	ArtifactID   string      `json:"artifact_id"`
	SubmissionID string      `json:"submission_id"`
	StudentID    string      `json:"student_id"`
	AssignmentID string      `json:"assignment_id"`
	CreatedAt    time.Time   `json:"created_at"`
	Result       CheckResult `json:"result"`
}

func analyze(data []byte) CheckResult {
	if len(data) == 0 {
		return CheckResult{
			Success: false,
			Details: "файл пустой",
		}
	}

	return CheckResult{
		Success: true,
		Details: "файл содержит данные",
	}
}

func downloadArtifact(id string) ([]byte, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	url := config.ServiceURL("STORE_URL", "http://localhost:8081") + "/artifacts/" + id

	response, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("не удалось обратиться к Store: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Store вернул статус %d", response.StatusCode)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать файл: %w", err)
	}

	return data, nil
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var request AnalyzeRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "не удалось прочитать JSON", http.StatusBadRequest)
		return
	}

	if request.ArtifactID == "" {
		http.Error(w, "нужно указать artifact_id", http.StatusBadRequest)
		return
	}

	if request.SubmissionID == "" ||
		request.StudentID == "" ||
		request.AssignmentID == "" {
		http.Error(
			w,
			"нужно указать submission_id, student_id и assignment_id",
			http.StatusBadRequest,
		)
		return
	}

	data, err := downloadArtifact(request.ArtifactID)
	if err != nil {
		log.Printf("не удалось получить артефакт: %v", err)
		http.Error(w, "не удалось получить файл из Store", http.StatusBadGateway)
		return
	}

	result := analyze(data)

	report := BuildReport{
		ID:           rand.Text(),
		ArtifactID:   request.ArtifactID,
		SubmissionID: request.SubmissionID,
		StudentID:    request.StudentID,
		AssignmentID: request.AssignmentID,
		CreatedAt:    time.Now().UTC(),
		Result:       result,
	}

	err = saveReport(report)
	if err != nil {
		log.Printf("не удалось сохранить отчёт: %v", err)
		http.Error(w, "не удалось сохранить отчёт", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(report)
	if err != nil {
		log.Printf("не удалось отправить результат: %v", err)
	}
}

func handleGetReport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if !reportIDPattern.MatchString(id) {
		http.Error(w, "некорректный идентификатор отчёта", http.StatusBadRequest)
		return
	}

	report, err := loadReport(id)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "отчёт не найден", http.StatusNotFound)
			return
		}

		log.Printf("не удалось загрузить отчёт: %v", err)
		http.Error(w, "не удалось прочитать отчёт", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(report)
	if err != nil {
		log.Printf("не удалось отправить отчёт: %v", err)
	}
}

func handleAssignmenReports(w http.ResponseWriter, r *http.Request) {
	assignmentID := r.PathValue("assignment_id")
	reports, err := listReportByAssignment(assignmentID)
	if err != nil {
		log.Printf("не удалось получить отчёты: %v", err)
		http.Error(w, "не удалось получить отчёты", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(reports)
	if err != nil {
		log.Printf("не удалось отправить отчёты: %v", err)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /analyze", handleAnalyze)
	mux.HandleFunc("GET /reports/{id}", handleGetReport)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", handleAssignmenReports)

	log.Println("Analysis слушает порт 8082")

	err := http.ListenAndServe(":8082", mux)
	if err != nil {
		log.Fatal(err)
	}
}
