package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hse-build/internal/config"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type StoreUploadResponse struct {
	ID           string `json:"id"`
	OriginalName string `json:"original_name"`
	Size         int64  `json:"size"`
}

func uploadToStore(file io.Reader, filename string) (StoreUploadResponse, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return StoreUploadResponse{}, fmt.Errorf("создание поля файла: %w", err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return StoreUploadResponse{}, fmt.Errorf("копирование файла в форму: %w", err)
	}

	err = writer.Close()
	if err != nil {
		return StoreUploadResponse{}, fmt.Errorf("завершение формы: %w", err)
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	response, err := client.Post(
		config.ServiceURL("STORE_URL", "http://localhost:8081")+"/artifacts",
		writer.FormDataContentType(),
		&body,
	)
	if err != nil {
		return StoreUploadResponse{}, fmt.Errorf("обращение к Store: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		return StoreUploadResponse{}, fmt.Errorf("Store вернул статус %d", response.StatusCode)
	}

	var uploaded StoreUploadResponse

	err = json.NewDecoder(response.Body).Decode(&uploaded)
	if err != nil {
		return StoreUploadResponse{}, fmt.Errorf("чтение ответа Store: %w", err)
	}

	if uploaded.ID == "" {
		return StoreUploadResponse{}, fmt.Errorf("Store вернул пустой id")
	}
	return uploaded, nil
}
