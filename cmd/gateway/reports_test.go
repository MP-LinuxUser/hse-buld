package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReportRoutes(t *testing.T) {
	t.Setenv("ANALYSIS_URL", "http://analysis.test:8082/")
	for _, scenario := range []struct {
		name, path, upstreamPath, body string
		upstreamStatus, wantStatus     int
		unavailable                    bool
	}{
		{"report", "/reports/ABC234", "/reports/ABC234", `{"id":"ABC234"}`, 200, 200, false},
		{"assignment", "/assignments/hw-3/reports", "/assignments/hw-3/reports", `[]`, 200, 200, false},
		{"missing", "/reports/MISSING", "/reports/MISSING", "отчёт не найден", 404, 404, false},
		{"invalid", "/reports/invalid-id", "", "", 0, 400, false},
		{"unavailable", "/reports/ABC234", "/reports/ABC234", "", 0, 502, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			original := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })
			called := false
			http.DefaultTransport = testTransport(func(request *http.Request) (*http.Response, error) {
				called = true
				if request.Method != "GET" || request.URL.Host != "analysis.test:8082" || request.URL.Path != scenario.upstreamPath {
					t.Fatalf("unexpected upstream request: %s %s", request.Method, request.URL)
				}
				if scenario.unavailable {
					return nil, fmt.Errorf("Analysis unavailable")
				}
				return &http.Response{
					StatusCode: scenario.upstreamStatus,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(strings.NewReader(scenario.body)),
				}, nil
			})
			mux := http.NewServeMux()
			mux.HandleFunc("GET /reports/{id}", handleGetReport)
			mux.HandleFunc("GET /assignments/{assignment_id}/reports", handleAssignmentReports)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest("GET", scenario.path, nil))
			if response.Code != scenario.wantStatus {
				t.Fatalf("got %d, want %d", response.Code, scenario.wantStatus)
			}
			if called != (scenario.upstreamPath != "") {
				t.Fatal("unexpected upstream call count")
			}
			if scenario.upstreamStatus != 0 && (response.Body.String() != scenario.body || response.Header().Get("Content-Type") != "application/json") {
				t.Fatal("upstream response was not preserved")
			}
		})
	}
}
