package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

var artifactIDPattern = regexp.MustCompile(`^artifact-[0-9]+$`)

type UploadResponse struct {
	ID           string `json:"id"`
	OriginalName string `json:"original_name"`
	Size         int64  `json:"size"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/artifacts", uploadArtifact)

	mux.HandleFunc("GET /artifacts/{id}", downloadArtifact)

	log.Println("Store listen port 8081")

	err := http.ListenAndServe(":8081", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func uploadArtifact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "используй метод POST", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "не удалось прочитать форму: проверь формат и размер запроса",
			http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "нужно приложить файл в поле file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	err = os.MkdirAll("data", 0755)
	if err != nil {
		log.Printf("не удалось создать папку data: %v", err)
		http.Error(w, "не удалось сохранить файл", http.StatusInternalServerError)
		return
	}

	savedFile, err := os.CreateTemp("data", "artifact-*")
	if err != nil {
		log.Printf("не удалось создать файл: %v", err)
		http.Error(w, "не удалось сохранить файл", http.StatusInternalServerError)
		return
	}

	written, copyErr := io.Copy(savedFile, file)
	closeErr := savedFile.Close()

	if copyErr != nil || closeErr != nil {
		log.Printf("ошибка сохранения: copy=%v, close=%v", copyErr, closeErr)

		if err := os.Remove(savedFile.Name()); err != nil {
			log.Printf("не удалось удалить незавершённый файл: %v", err)
		}

		http.Error(w, "не удалось сохранить файл", http.StatusInternalServerError)
		return
	}

	response := UploadResponse{
		ID:           filepath.Base(savedFile.Name()),
		OriginalName: header.Filename,
		Size:         written,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("не удалось отправить ответ: %v", err)
	}
}

func downloadArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if !artifactIDPattern.MatchString(id) {
		http.Error(w, "некорректный идентификатор файла", http.StatusBadRequest)
		return
	}

	path := filepath.Join("data", id)

	w.Header().Set("Content-Type", "application/octet-stream")

	http.ServeFile(w, r, path)
}
