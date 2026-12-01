// Команда progress показывает, какие упражнения курса уже решены.
//
// Использование (из корня курса):
//
//	go run ./cmd/progress            — прогресс по всем главам
//	go run ./cmd/progress ch05       — только глава 5
//	go run ./cmd/progress solutions  — проверить эталонные решения
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type event struct {
	Action  string
	Package string
	Test    string
}

func main() {
	root := "exercises"
	filter := ""
	for _, a := range os.Args[1:] {
		if a == "solutions" {
			root = "solutions"
		} else {
			filter = a
		}
	}

	// Собираем список всех упражнений (каталоги с *_test.go).
	var pkgs []string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		matches, _ := filepath.Glob(filepath.Join(path, "*_test.go"))
		if len(matches) > 0 {
			rel := filepath.ToSlash(path)
			if filter == "" || strings.Contains(rel, filter) {
				pkgs = append(pkgs, "gocourse/"+rel)
			}
		}
		return nil
	})
	if len(pkgs) == 0 {
		fmt.Println("Упражнения не найдены. Запускай из корня курса: go run ./cmd/progress")
		os.Exit(1)
	}
	sort.Strings(pkgs)

	args := append([]string{"test", "-count=1", "-timeout=60s", "-json"}, pkgs...)
	cmd := exec.Command("go", args...)
	out, _ := cmd.StdoutPipe()
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		fmt.Println("не удалось запустить go test:", err)
		os.Exit(1)
	}

	status := map[string]string{}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Test != "" {
			continue
		}
		if e.Action == "pass" || e.Action == "fail" {
			status[e.Package] = e.Action
		}
	}
	_ = cmd.Wait()

	done, chapter := 0, ""
	var next string
	for _, p := range pkgs {
		rel := strings.TrimPrefix(p, "gocourse/"+root+"/")
		ch := strings.SplitN(rel, "/", 2)[0]
		if ch != chapter {
			chapter = ch
			fmt.Printf("\n== %s ==\n", ch)
		}
		mark := "✗"
		if status[p] == "pass" {
			mark = "✓"
			done++
		} else if next == "" {
			next = root + "/" + rel
		}
		fmt.Printf("  %s %s\n", mark, rel)
	}
	fmt.Printf("\nРешено: %d из %d (%.0f%%)\n", done, len(pkgs), 100*float64(done)/float64(len(pkgs)))
	if next != "" {
		fmt.Printf("Следующее: %s\n  проверить: go test ./%s\n", next, next)
	} else {
		fmt.Println("Всё решено! 🎉")
	}
}
