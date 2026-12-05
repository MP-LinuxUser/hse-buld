package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hse-build/internal/config"
	"net/http"
	"time"
)

type AnalyzeRequest struct {
	ArtifactID   string `json:"artifact_id"`
	SubmissionID string `json:"submission_id"`
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
}

type CheckResult struct {
	Success bool   `json:"success"`
	Details string `json:"details"`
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

func requestAnalysis(request AnalyzeRequest) (BuildReport, error) {
	data, err := json.Marshal(request)
	if err != nil {
		return BuildReport{}, fmt.Errorf("создание JSON запроса: %w", err)
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	response, err := client.Post(
		config.ServiceURL("ANALYSIS_URL", "http://localhost:8082")+"/analyze",
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		return BuildReport{}, fmt.Errorf("обращение к Analysis: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return BuildReport{}, fmt.Errorf(
			"Analysis вернул статус %d", response.StatusCode,
		)
	}

	var report BuildReport

	err = json.NewDecoder(response.Body).Decode(&report)
	if err != nil {
		return BuildReport{}, fmt.Errorf("чтение отчёта: %w", err)
	}

	if report.ID == "" {
		return BuildReport{}, fmt.Errorf("Отсутствует Id репорта")
	}
	return report, nil
}
