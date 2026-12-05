package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type AssignmentSummary struct {
	AssignmentID string         `json:"assignment_id"`
	Total        int            `json:"total"`
	ByStatus     map[string]int `json:"by_status"`
	Submissions  []Submission   `json:"submissions"`
}

func handleAssignmentSummary(w http.ResponseWriter, r *http.Request) {
	assignmentID := r.PathValue("assignment_id")
	submissions, err := listSubmissionsByAssignment(assignmentID)
	if err != nil {
		log.Printf("не удалось собрать сводку по заданию %s: %v", assignmentID, err)
		http.Error(w, "не удалось получить сводку по заданию", http.StatusInternalServerError)
		return
	}

	summary := AssignmentSummary{
		AssignmentID: assignmentID,
		Total:        len(submissions),
		ByStatus: map[string]int{
			"received":  0,
			"stored":    0,
			"completed": 0,
			"failed":    0,
		},
		Submissions: submissions,
	}
	for _, submission := range submissions {
		summary.ByStatus[submission.Status]++
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(summary); err != nil {
		log.Printf("не удалось отправить сводку: %v", err)
	}
}
