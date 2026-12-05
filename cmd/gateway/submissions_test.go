package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGetSubmission(t *testing.T) {
	t.Chdir(t.TempDir())
	saved := Submission{
		ID: "ABC234", StudentID: "matvey", AssignmentID: "hw-3",
		ArtifactID: "artifact-123", ReportID: "REPORT234", Status: "completed",
		CreatedAt: time.Now().UTC(),
	}
	if err := saveSubmission(saved); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("submissions/BAD.json", []byte("broken JSON"), 0600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /submissions/{id}", handleGetSubmission)
	for _, scenario := range []struct {
		id   string
		code int
	}{
		{"ABC234", 200},
		{"invalid-id", 400},
		{"..%2FABC234", 400},
		{"MISSING", 404},
		{"BAD", 500},
	} {
		t.Run(scenario.id, func(t *testing.T) {
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest("GET", "/submissions/"+scenario.id, nil))
			if response.Code != scenario.code {
				t.Fatalf("got %d, want %d: %s", response.Code, scenario.code, response.Body.String())
			}
			if scenario.code == 200 {
				if response.Header().Get("Content-Type") != "application/json" {
					t.Fatal("expected JSON response")
				}
				var got Submission
				if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got != saved {
					t.Fatalf("submission differs: %+v", got)
				}
			}
		})
	}
}

type testTransport func(*http.Request) (*http.Response, error)

func (transport testTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestSubmissionStates(t *testing.T) {
	t.Setenv("STORE_URL", "http://store.test:8081/")
	t.Setenv("ANALYSIS_URL", "http://analysis.test:8082/")
	for _, scenario := range []struct {
		name          string
		storeFails    bool
		analysisFails bool
		checkSuccess  bool
		wantStatus    string
		wantCode      int
	}{
		{"success", false, false, true, "completed", 200},
		{"negative check is completed", false, false, false, "completed", 200},
		{"store failure", true, false, false, "failed", 502},
		{"analysis failure", false, true, false, "failed", 502},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			readSaved := func() Submission {
				t.Helper()
				files, err := filepath.Glob("submissions/*.json")
				if err != nil || len(files) != 1 {
					t.Fatalf("expected one submission: %v, %v", files, err)
				}
				data, err := os.ReadFile(files[0])
				if err != nil {
					t.Fatal(err)
				}
				var saved Submission
				if err := json.Unmarshal(data, &saved); err != nil {
					t.Fatal(err)
				}
				return saved
			}

			originalTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = originalTransport })
			calls := 0
			http.DefaultTransport = testTransport(func(request *http.Request) (*http.Response, error) {
				defer request.Body.Close()
				calls++
				saved := readSaved()
				code := http.StatusCreated
				body := `{"id":"artifact-123"}`
				switch request.URL.Host {
				case "store.test:8081":
					if saved.Status != "received" {
						t.Fatalf("before Store: %+v", saved)
					}
					if scenario.storeFails {
						return nil, fmt.Errorf("Store unavailable")
					}
				case "analysis.test:8082":
					if saved.Status != "stored" || saved.ArtifactID != "artifact-123" {
						t.Fatalf("before Analysis: %+v", saved)
					}
					if scenario.analysisFails {
						return nil, fmt.Errorf("Analysis unavailable")
					}
					code = http.StatusOK
					body = fmt.Sprintf(`{"id":"REPORT234","submission_id":%q,"result":{"success":%t}}`, saved.ID, scenario.checkSuccess)
				default:
					t.Fatalf("unexpected address: %s", request.URL)
				}
				return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
			})

			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			for key, value := range map[string]string{"student_id": "matvey", "assignment_id": "hw-3"} {
				if err := form.WriteField(key, value); err != nil {
					t.Fatal(err)
				}
			}
			part, err := form.CreateFormFile("file", "go.mod")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(part, "module example"); err != nil {
				t.Fatal(err)
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest("POST", "/submissions", &body)
			request.Header.Set("Content-Type", form.FormDataContentType())
			response := httptest.NewRecorder()
			handleSubmission(response, request)
			if response.Code != scenario.wantCode {
				t.Fatalf("status %d: %s", response.Code, response.Body.String())
			}
			saved := readSaved()
			if saved.Status != scenario.wantStatus || saved.ID != response.Header().Get("X-Submission-ID") {
				t.Fatalf("unexpected submission: %+v", saved)
			}
			wantArtifact, wantReport, wantCalls := "artifact-123", "REPORT234", 2
			if scenario.storeFails {
				wantArtifact, wantCalls = "", 1
			}
			if scenario.storeFails || scenario.analysisFails {
				wantReport = ""
			}
			if saved.ArtifactID != wantArtifact || saved.ReportID != wantReport || calls != wantCalls {
				t.Fatalf("wrong identifiers or calls: %+v, calls=%d", saved, calls)
			}
		})
	}
}
