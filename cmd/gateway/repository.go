package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func listSubmissionsByAssignment(assignmentID string) ([]Submission, error) {
	submissions := make([]Submission, 0)
	entries, err := os.ReadDir("submissions")
	if err != nil {
		if os.IsNotExist(err) {
			return submissions, nil
		}
		return nil, fmt.Errorf("чтение папки сдач: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		submission, err := loadSubmission(id)
		if err != nil {
			return nil, fmt.Errorf("загрузка сдачи %s: %w", id, err)
		}
		if submission.AssignmentID == assignmentID {
			submissions = append(submissions, submission)
		}
	}
	return submissions, nil
}

func loadSubmission(id string) (Submission, error) {
	path := filepath.Join("submissions", id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return Submission{}, fmt.Errorf("чтение сдачи: %w", err)
	}

	var submission Submission
	if err := json.Unmarshal(data, &submission); err != nil {
		return Submission{}, fmt.Errorf("разбор сдачи: %w", err)
	}
	return submission, nil
}

func saveSubmission(submission Submission) error {
	err := os.MkdirAll("submissions", 0755)
	if err != nil {
		return fmt.Errorf("создание папки сдач: %w", err)
	}

	data, err := json.MarshalIndent(submission, "", "  ")
	if err != nil {
		return fmt.Errorf("преобразование сдачи в JSON: %w", err)
	}

	file, err := os.CreateTemp("submissions", ".submission-*.tmp")
	if err != nil {
		return fmt.Errorf("создание временного файла сдачи: %w", err)
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("запись сдачи: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие файла сдачи: %w", closeErr)
	}

	path := filepath.Join("submissions", submission.ID+".json")
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("сохранение файла сдачи: %w", err)
	}

	return nil
}
