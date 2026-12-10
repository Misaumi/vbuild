package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"time"
)

type summary struct {
	Assignment string `json:"assignment"`
	Total      int    `json:"total"`
	Passed     int    `json:"passed"`
	Failed     int    `json:"failed"`
	Reports    []struct {
		Student     string    `json:"student"`
		FileName    string    `json:"file_name"`
		SubmittedAt time.Time `json:"submitted_at"`
		Success     bool      `json:"success"`
		Checks      []struct {
			Name    string `json:"name"`
			Passed  bool   `json:"passed"`
			Details string `json:"details"`
		} `json:"checks"`
	} `json:"reports"`
}

var page = template.Must(template.New("card").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><title>ВышBuild {{.Assignment}}</title>
<style>
body { font-family: sans-serif; margin: 30px; background: #f3f3f3; }
.card { background: white; padding: 12px 16px; margin: 10px 0; border-left: 6px solid #c33; max-width: 600px; }
.card.ok { border-color: #2a2; }
.check { font-size: 14px; }
</style></head><body>
<h1>{{.Assignment}}</h1>
<p>Сдач: {{.Total}}, собралось: {{.Passed}}, не собралось: {{.Failed}}</p>
{{range .Reports}}
<div class="card {{if .Success}}ok{{end}}">
  <b>{{.Student}}</b> — {{if .Success}}собралось{{else}}не собралось{{end}}<br>
  <small>{{.FileName}}, {{.SubmittedAt.Format "02.01.2006 15:04"}}</small>
  {{range .Checks}}<div class="check">{{if .Passed}}✔{{else}}✘{{end}} {{.Name}}: {{.Details}}</div>{{end}}
</div>
{{else}}<p>Сдач пока нет</p>{{end}}
</body></html>`))

// assignmentCard - простая визуализация отчётов по заданию
func assignmentCard(w http.ResponseWriter, r *http.Request) {
	resp, err := client.Get(analysisURL + "/assignments/" + url.PathEscape(r.PathValue("id")) + "/reports")
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "сервис анализа недоступен, попробуйте позже")
		return
	}
	defer resp.Body.Close()

	var s summary
	json.NewDecoder(resp.Body).Decode(&s)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page.Execute(w, s)
}
