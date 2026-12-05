package main

import (
	"hse-build/internal/config"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

var reportIDPattern = regexp.MustCompile(`^[A-Z2-7]+$`)

func handleAssignmentReports(w http.ResponseWriter, r *http.Request) {
	assignmentID := r.PathValue("assignment_id")
	address := config.ServiceURL("ANALYSIS_URL", "http://localhost:8082") + "/assignments/" + url.PathEscape(assignmentID) + "/reports"
	forwardAnalysisResponse(w, address)
}

func handleGetReport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !reportIDPattern.MatchString(id) {
		http.Error(w, "некорректный идентификатор отчёта", http.StatusBadRequest)
		return
	}
	forwardAnalysisResponse(w, config.ServiceURL("ANALYSIS_URL", "http://localhost:8082")+"/reports/"+id)
}

func forwardAnalysisResponse(w http.ResponseWriter, address string) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	response, err := client.Get(address)
	if err != nil {
		log.Printf("не удалось обратиться к Analysis: %v", err)
		http.Error(w, "сервис отчётов недоступен", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Printf("не удалось прочитать ответ Analysis: %v", err)
		http.Error(w, "не удалось получить ответ сервиса отчётов",
			http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", response.Header.Get("Content-Type"))
	w.WriteHeader(response.StatusCode)

	_, err = w.Write(body)
	if err != nil {
		log.Printf("не удалось отправить ответ клиенту: %v", err)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /assignments/{assignment_id}/reports", handleAssignmentReports)
	mux.HandleFunc("GET /assignments/{assignment_id}/summary", handleAssignmentSummary)
	mux.HandleFunc("GET /reports/{id}", handleGetReport)
	mux.HandleFunc("GET /reports/{id}/view", handleReportPage)
	mux.HandleFunc("POST /submissions", handleSubmission)
	mux.HandleFunc("GET /submissions/{id}", handleGetSubmission)
	log.Println("Gateway слушает порт 8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
