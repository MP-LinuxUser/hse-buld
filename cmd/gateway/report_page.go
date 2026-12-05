package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"time"

	"hse-build/internal/config"
)

//go:embed templates/report.html
var reportHTML string

var reportTemplate = template.Must(template.New("report").Parse(reportHTML))

type reportPage struct {
	Report         *BuildReport
	Error          string
	CreatedAt      string
	JSONPath       string
	SubmissionPath string
}

func renderReportPage(w http.ResponseWriter, status int, page reportPage) {
	var body bytes.Buffer
	if err := reportTemplate.Execute(&body, page); err != nil {
		log.Printf("не удалось сформировать страницу отчёта: %v", err)
		http.Error(w, "не удалось показать отчёт", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := body.WriteTo(w); err != nil {
		log.Printf("не удалось отправить страницу отчёта: %v", err)
	}
}

func handleReportPage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !reportIDPattern.MatchString(id) {
		renderReportPage(w, http.StatusBadRequest, reportPage{Error: "Некорректный идентификатор отчёта. Возьмите поле id из ответа на сдачу работы."})
		return
	}

	address := config.ServiceURL("ANALYSIS_URL", "http://localhost:8082") + "/reports/" + id
	request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, address, nil)
	if err != nil {
		log.Printf("не удалось создать запрос отчёта: %v", err)
		renderReportPage(w, http.StatusInternalServerError, reportPage{Error: "Не удалось обратиться к сервису отчётов."})
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		log.Printf("не удалось получить отчёт для страницы: %v", err)
		renderReportPage(w, http.StatusBadGateway, reportPage{Error: "Сервис отчётов недоступен. Попробуйте обновить страницу позже."})
		return
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		renderReportPage(w, http.StatusNotFound, reportPage{Error: "Отчёт не найден. Проверьте идентификатор в адресе страницы."})
		return
	}
	if response.StatusCode != http.StatusOK {
		renderReportPage(w, http.StatusBadGateway, reportPage{Error: "Сервис отчётов не смог выдать результат. Попробуйте позже."})
		return
	}

	var report BuildReport
	err = json.NewDecoder(response.Body).Decode(&report)
	if err != nil || report.ID != id {
		log.Printf("некорректный ответ Analysis для отчёта %s: %v", id, err)
		renderReportPage(w, http.StatusBadGateway, reportPage{Error: "Сервис вернул некорректный отчёт."})
		return
	}
	renderReportPage(w, http.StatusOK, reportPage{
		Report:         &report,
		CreatedAt:      report.CreatedAt.UTC().Format("02.01.2006 15:04:05 UTC"),
		JSONPath:       "/reports/" + id,
		SubmissionPath: "/submissions/" + url.PathEscape(report.SubmissionID),
	})
}
