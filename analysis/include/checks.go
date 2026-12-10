package domain

import (
	"archive/zip"
	"bytes"
	"io"
	"path"
	"strings"
)

var sourceExts = []string{".go", ".c", ".cpp", ".h", ".hpp", ".cs", ".java", ".py", ".js", ".ts"}

var buildFiles = []string{"go.mod", "CMakeLists.txt", "Makefile", "pom.xml", "build.gradle", "package.json", "requirements.txt"}

var entryPoints = []string{"func main(", "int main(", "static void Main", "public static void main", "__main__"}

// Analyze - эвристическая проверка на сборку, сам код не компилируется
func Analyze(data []byte) []Check {
	if len(data) == 0 {
		return []Check{{"not_empty", false, "файл пустой"}}
	}
	checks := []Check{{"not_empty", true, "размер больше 0"}}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return append(checks, Check{"zip", false, "файл не zip-архив"})
	}
	checks = append(checks, Check{"zip", true, "архив открывается"})

	sources, build, entry := 0, "", ""
	for _, f := range zr.File {
		name := path.Base(f.Name)
		if isBuildFile(name) {
			build = name
		}
		if !isSource(name) {
			continue
		}
		sources++
		if entry == "" && hasEntryPoint(f) {
			entry = f.Name
		}
	}

	checks = append(checks, check("sources", sources > 0, "есть файлы с кодом", "в архиве нет файлов с кодом"))
	checks = append(checks, check("build_file", build != "", "найден "+build, "нет файла сборки (go.mod, Makefile, CMakeLists.txt, *.csproj ...)"))
	checks = append(checks, check("entry_point", entry != "", "точка входа в "+entry, "не найдена функция main"))
	return checks
}

func check(name string, ok bool, good, bad string) Check {
	if ok {
		return Check{name, true, good}
	}
	return Check{name, false, bad}
}

func isSource(name string) bool {
	for _, ext := range sourceExts {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

func isBuildFile(name string) bool {
	if strings.HasSuffix(name, ".csproj") || strings.HasSuffix(name, ".sln") {
		return true
	}
	for _, b := range buildFiles {
		if name == b {
			return true
		}
	}
	return false
}

func hasEntryPoint(f *zip.File) bool {
	rc, err := f.Open()
	if err != nil {
		return false
	}
	defer rc.Close()
	text, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
	for _, e := range entryPoints {
		if strings.Contains(string(text), e) {
			return true
		}
	}
	return false
}
