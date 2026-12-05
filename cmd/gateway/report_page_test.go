package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReportPage(t *testing.T) {
	t.Setenv("ANALYSIS_URL", "http://analysis.test:8082")
	report := BuildReport{
		ID: "ABC234", StudentID: `<script>alert("test")</script>`,
		AssignmentID: "hw-3", SubmissionID: "SUB234", ArtifactID: "artifact-123",
		CreatedAt: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC),
		Result:    CheckResult{Success: true, Details: "файл содержит данные"},
	}
	positive, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	report.Result = CheckResult{Success: false, Details: "файл пустой"}
	negative, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []struct {
		name, id, body, text       string
		upstreamStatus, wantStatus int
		unavailable                bool
	}{
		{"passed", "ABC234", string(positive), "Проверка пройдена", 200, 200, false},
		{"failed check", "ABC234", string(negative), "Проверка не пройдена", 200, 200, false},
		{"invalid id", "invalid-id", "", "Некорректный идентификатор", 0, 400, false},
		{"missing", "ABC234", "", "Отчёт не найден", 404, 404, false},
		{"upstream error", "ABC234", "", "не смог выдать результат", 500, 502, false},
		{"offline", "ABC234", "", "Сервис отчётов недоступен", 0, 502, true},
		{"bad json", "ABC234", "broken", "некорректный отчёт", 200, 502, false},
		{"wrong report", "ABC234", `{"id":"OTHER"}`, "некорректный отчёт", 200, 502, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			original := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })
			called := false
			http.DefaultTransport = testTransport(func(request *http.Request) (*http.Response, error) {
				called = true
				if request.URL.String() != "http://analysis.test:8082/reports/"+scenario.id {
					t.Fatalf("wrong upstream URL: %s", request.URL)
				}
				if scenario.unavailable {
					return nil, fmt.Errorf("offline")
				}
				return &http.Response{StatusCode: scenario.upstreamStatus, Body: io.NopCloser(strings.NewReader(scenario.body)), Header: make(http.Header)}, nil
			})
			mux := http.NewServeMux()
			mux.HandleFunc("GET /reports/{id}", handleGetReport)
			mux.HandleFunc("GET /reports/{id}/view", handleReportPage)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest("GET", "/reports/"+scenario.id+"/view", nil))
			if response.Code != scenario.wantStatus {
				t.Fatalf("got %d, want %d", response.Code, scenario.wantStatus)
			}
			if response.Header().Get("Content-Type") != "text/html; charset=utf-8" {
				t.Fatal("expected HTML")
			}
			body := response.Body.String()
			if !strings.Contains(body, scenario.text) {
				t.Fatalf("missing text %q", scenario.text)
			}
			if scenario.wantStatus == 400 && called {
				t.Fatal("invalid ID reached Analysis")
			}
			if scenario.wantStatus == 200 {
				for _, expected := range []string{"&lt;script&gt;", "hw-3", "05.12.2026 12:00:00 UTC", `href="/reports/ABC234"`, `href="/submissions/SUB234"`} {
					if !strings.Contains(body, expected) {
						t.Fatalf("missing %q", expected)
					}
				}
				if strings.Contains(body, "<script>") {
					t.Fatal("student input was not escaped")
				}
			}
		})
	}
}
