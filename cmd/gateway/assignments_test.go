package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestAssignmentSummary(t *testing.T) {
	t.Chdir(t.TempDir())
	originalTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	http.DefaultTransport = testTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("summary must not call another service")
		return nil, nil
	})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /assignments/{assignment_id}/summary", handleAssignmentSummary)
	get := func(assignment string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest("GET", "/assignments/"+assignment+"/summary", nil))
		return response
	}
	decode := func(response *httptest.ResponseRecorder) AssignmentSummary {
		t.Helper()
		if response.Code != 200 {
			t.Fatalf("status %d: %s", response.Code, response.Body.String())
		}
		var summary AssignmentSummary
		if err := json.Unmarshal(response.Body.Bytes(), &summary); err != nil {
			t.Fatal(err)
		}
		return summary
	}
	if empty := decode(get("hw-3")); empty.Total != 0 || empty.Submissions == nil || len(empty.ByStatus) != 4 {
		t.Fatalf("unexpected empty summary: %+v", empty)
	}
	for _, submission := range []Submission{
		{ID: "AAA", AssignmentID: "hw-3", Status: "completed", ReportID: "REPORT"},
		{ID: "BBB", AssignmentID: "hw-3", Status: "failed", ArtifactID: "artifact-123"},
		{ID: "CCC", AssignmentID: "hw-3", Status: "stored"},
		{ID: "DDD", AssignmentID: "hw-3", Status: "received"},
		{ID: "EEE", AssignmentID: "hw-2", Status: "completed"},
	} {
		if err := saveSubmission(submission); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile("submissions/.pending.tmp", []byte("unfinished"), 0600); err != nil {
		t.Fatal(err)
	}
	summary := decode(get("hw-3"))
	if summary.AssignmentID != "hw-3" || summary.Total != 4 || len(summary.Submissions) != 4 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	for _, status := range []string{"received", "stored", "completed", "failed"} {
		if summary.ByStatus[status] != 1 {
			t.Fatalf("incorrect counters: %+v", summary.ByStatus)
		}
	}
	for _, submission := range summary.Submissions {
		if submission.AssignmentID != "hw-3" {
			t.Fatal("another assignment included")
		}
		if submission.ID == "BBB" && (submission.ArtifactID != "artifact-123" || submission.ReportID != "") {
			t.Fatal("failed submission identifiers lost")
		}
	}
	if empty := decode(get("unknown")); empty.Total != 0 || empty.Submissions == nil {
		t.Fatalf("unexpected empty result: %+v", empty)
	}
	if err := os.WriteFile("submissions/BROKEN.json", []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if response := get("hw-3"); response.Code != 500 {
		t.Fatalf("corrupt data must not produce partial summary: %d", response.Code)
	}
}
