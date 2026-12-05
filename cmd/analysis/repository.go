package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func saveReport(report BuildReport) error {
	err := os.MkdirAll("reports", 0755)
	if err != nil {
		return fmt.Errorf("создание папки отчётов: %w", err)
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("преобразование отчёта в JSON: %w", err)
	}

	file, err := os.CreateTemp("reports", ".report-*.tmp")
	if err != nil {
		return fmt.Errorf("создание временного файла: %w", err)
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(data)
	closeErr := file.Close()

	if writeErr != nil {
		return fmt.Errorf("запись отчёта: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("закрытие файла отчёта: %w", closeErr)
	}

	path := filepath.Join("reports", report.ID+".json")

	err = os.Rename(file.Name(), path)
	if err != nil {
		return fmt.Errorf("сохранение файла отчёта: %w", err)
	}

	return nil
}

func loadReport(id string) (BuildReport, error) {
	path := filepath.Join("reports", id+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		return BuildReport{}, fmt.Errorf("чтение отчёта: %w", err)
	}

	var report BuildReport

	err = json.Unmarshal(data, &report)
	if err != nil {
		return BuildReport{}, fmt.Errorf("разбор отчёта: %w", err)
	}

	return report, nil
}

func listReportByAssignment(assignmentID string) ([]BuildReport, error) {
	reports := make([]BuildReport, 0)

	entires, err := os.ReadDir("reports")
	if err != nil {
		if os.IsNotExist(err) {
			return reports, nil
		}

		return nil, fmt.Errorf("чтение папки отчётов: %w", err)
	}

	for _, entry := range entires {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		report, err := loadReport(id)
		if err != nil {
			return nil, fmt.Errorf("загрузка отчёта %s: %w", id, err)
		}

		if report.AssignmentID == assignmentID {
			reports = append(reports, report)
		}
	}
	return reports, nil
}
