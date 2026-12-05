package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"regexp"
	"time"
)

var submissionIDPattern = regexp.MustCompile(`^[A-Z2-7]+$`)

func handleGetSubmission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !submissionIDPattern.MatchString(id) {
		http.Error(w, "некорректный идентификатор сдачи", http.StatusBadRequest)
		return
	}

	submission, err := loadSubmission(id)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "сдача не найдена", http.StatusNotFound)
			return
		}
		log.Printf("не удалось прочитать сдачу %s: %v", id, err)
		http.Error(w, "не удалось прочитать сдачу", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(submission); err != nil {
		log.Printf("не удалось отправить сдачу: %v", err)
	}
}

type Submission struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	ArtifactID   string    `json:"artifact_id"`
	ReportID     string    `json:"report_id"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

func handleSubmission(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "не удалось прочитать форму", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	studentID := r.FormValue("student_id")
	assignmentID := r.FormValue("assignment_id")

	if studentID == "" || assignmentID == "" {
		http.Error(w, "нужно указать student_id и assignment_id",
			http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "нужно приложить файл в поле file",
			http.StatusBadRequest)
		return
	}
	defer file.Close()

	submission := Submission{
		ID:           rand.Text(),
		StudentID:    studentID,
		AssignmentID: assignmentID,
		Status:       "received",
		CreatedAt:    time.Now().UTC(),
	}

	err = saveSubmission(submission)
	if err != nil {
		log.Printf("не удалось зарегистрировать сдачу: %v", err)
		http.Error(w, "не удалось зарегистрировать сдачу", http.StatusInternalServerError)
		return
	}

	w.Header().Set("X-Submission-ID", submission.ID)

	uploaded, err := uploadToStore(file, header.Filename)
	if err != nil {
		log.Printf("не удалось сохранить файл через Store: %v", err)
		submission.Status = "failed"
		if saveErr := saveSubmission(submission); saveErr != nil {
			log.Printf("не удалось записать ошибку сдачи %s: %v", submission.ID, saveErr)
			http.Error(w, "загрузка не завершена; не удалось обновить состояние сдачи", http.StatusInternalServerError)
			return
		}
		http.Error(w, "не удалось сохранить файл", http.StatusBadGateway)
		return
	}

	submission.ArtifactID = uploaded.ID
	submission.Status = "stored"
	if err := saveSubmission(submission); err != nil {
		log.Printf("не удалось обновить сдачу %s после сохранения файла %s: %v", submission.ID, uploaded.ID, err)
		http.Error(w, "файл сохранён, но не удалось обновить состояние сдачи", http.StatusInternalServerError)
		return
	}

	submissionID := submission.ID
	report, err := requestAnalysis(AnalyzeRequest{
		ArtifactID:   uploaded.ID,
		SubmissionID: submissionID,
		StudentID:    studentID,
		AssignmentID: assignmentID,
	})

	if err != nil {
		log.Printf(
			"не удалось проверить сдачу %s, файл %s: %v",
			submissionID,
			uploaded.ID,
			err,
		)
		submission.Status = "failed"
		if saveErr := saveSubmission(submission); saveErr != nil {
			log.Printf("не удалось записать ошибку сдачи %s: %v", submission.ID, saveErr)
			http.Error(w, "проверка не завершена; не удалось обновить состояние сдачи", http.StatusInternalServerError)
			return
		}
		http.Error(
			w,
			"файл сохранён, но получить результат проверки не удалось",
			http.StatusBadGateway,
		)
		return
	}

	submission.ReportID = report.ID
	submission.Status = "completed"
	if err := saveSubmission(submission); err != nil {
		log.Printf("не удалось обновить сдачу %s после получения отчёта %s: %v", submission.ID, report.ID, err)
		http.Error(w, "отчёт создан, но не удалось обновить состояние сдачи", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(report)
	if err != nil {
		log.Printf("не удалось отправить ответ: %v", err)
	}
}
