package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type File struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	UploadedAt time.Time `json:"uploaded_at"`
}

var dir = "./files"

func main() {
	if d := os.Getenv("FILES_DIR"); d != "" {
		dir = d
	}
	os.MkdirAll(dir, 0755)

	http.HandleFunc("POST /files", upload)
	http.HandleFunc("GET /files/{id}", download)

	log.Println("storing на :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func upload(w http.ResponseWriter, r *http.Request) {
	src, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "нет файла в поле file")
		return
	}
	defer src.Close()

	f := File{ID: newID(), Name: header.Filename, UploadedAt: time.Now()}
	dst, err := os.Create(filepath.Join(dir, f.ID))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить файл")
		return
	}
	defer dst.Close()
	f.Size, _ = io.Copy(dst, src)

	// рядом кладём json с метаданными
	meta, _ := json.Marshal(f)
	os.WriteFile(filepath.Join(dir, f.ID+".json"), meta, 0644)

	writeJSON(w, http.StatusCreated, f)
}

func download(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	meta, err := os.ReadFile(filepath.Join(dir, filepath.Base(id)+".json"))
	if err != nil {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	var f File
	json.Unmarshal(meta, &f)

	w.Header().Set("Content-Disposition", "attachment; filename=\""+f.Name+"\"")
	http.ServeFile(w, r, filepath.Join(dir, f.ID))
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
