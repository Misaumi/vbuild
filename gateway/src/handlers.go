package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
)

// submit - сдача работы: сохранить файл в storing, потом проверить в analysis
func submit(w http.ResponseWriter, r *http.Request) {
	student := r.FormValue("student")
	assignment := r.FormValue("assignment")
	file, header, err := r.FormFile("file")
	if student == "" || assignment == "" || err != nil {
		writeError(w, http.StatusBadRequest, "нужны поля student, assignment и file")
		return
	}
	defer file.Close()

	// 1. сохраняем файл
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", header.Filename)
	io.Copy(part, file)
	mw.Close()

	resp, err := client.Post(storingURL+"/files", mw.FormDataContentType(), &body)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "сервис хранения файлов недоступен, попробуйте позже")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		copyResponse(w, resp)
		return
	}
	var saved struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	json.NewDecoder(resp.Body).Decode(&saved)

	// 2. запускаем анализ
	req, _ := json.Marshal(map[string]string{
		"student":    student,
		"assignment": assignment,
		"file_id":    saved.ID,
		"file_name":  saved.Name,
	})
	resp2, err := client.Post(analysisURL+"/reports", "application/json", bytes.NewReader(req))
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error":   "сервис анализа недоступен, файл сохранён, но не проверен",
			"file_id": saved.ID,
		})
		return
	}
	defer resp2.Body.Close()
	copyResponse(w, resp2)
}

func getFile(w http.ResponseWriter, r *http.Request) {
	proxy(w, storingURL+"/files/"+url.PathEscape(r.PathValue("id")), "сервис хранения файлов")
}

func getReport(w http.ResponseWriter, r *http.Request) {
	proxy(w, analysisURL+"/reports/"+url.PathEscape(r.PathValue("id")), "сервис анализа")
}

func assignmentReports(w http.ResponseWriter, r *http.Request) {
	proxy(w, analysisURL+"/assignments/"+url.PathEscape(r.PathValue("id"))+"/reports", "сервис анализа")
}

// proxy пробрасывает GET-запрос в сервис и возвращает ответ как есть
func proxy(w http.ResponseWriter, target, service string) {
	resp, err := client.Get(target)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, service+" недоступен, попробуйте позже")
		return
	}
	defer resp.Body.Close()
	copyResponse(w, resp)
}

func copyResponse(w http.ResponseWriter, resp *http.Response) {
	for _, h := range []string{"Content-Type", "Content-Disposition"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
