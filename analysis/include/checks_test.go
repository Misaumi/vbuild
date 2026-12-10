package domain

import (
	"archive/zip"
	"bytes"
	"testing"
)

func makeZip(files map[string]string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	return buf.Bytes()
}

func TestEmptyFile(t *testing.T) {
	r := NewReport("1", "Иван", "hw3", "f", "a.zip", nil)
	if r.Success {
		t.Fatal("пустой файл не должен проходить")
	}
}

func TestNotZip(t *testing.T) {
	r := NewReport("1", "Иван", "hw3", "f", "main.go", []byte("package main"))
	if r.Success || r.Checks[1].Name != "zip" {
		t.Fatalf("получили %+v", r.Checks)
	}
}

func TestOnlyReadme(t *testing.T) {
	r := NewReport("1", "Иван", "hw3", "f", "a.zip", makeZip(map[string]string{"README.md": "# ДЗ"}))
	if r.Success {
		t.Fatal("архив из одного README не должен проходить")
	}
}

func TestGoProject(t *testing.T) {
	data := makeZip(map[string]string{
		"hw/go.mod":  "module hw",
		"hw/main.go": "package main\n\nfunc main() {}",
	})
	r := NewReport("1", "Иван", "hw3", "f", "hw.zip", data)
	if !r.Success || r.Status != "success" {
		t.Fatalf("получили %+v", r.Checks)
	}
}
