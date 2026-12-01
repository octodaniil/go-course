package golden

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

// -update перезаписывает эталоны текущим выводом. Используй осознанно:
// после этого внимательно посмотри git diff по testdata/.
var update = flag.Bool("update", false, "перезаписать golden-файлы")

func TestRenderGolden(t *testing.T) {
	tests := []struct {
		name   string
		header []string
		rows   [][]string
	}{
		{
			name:   "basic",
			header: []string{"Имя", "Город", "Возраст"},
			rows: [][]string{
				{"Анна", "Москва", "31"},
				{"Боб", "Минск", "7"},
			},
		},
		{
			name:   "ragged",
			header: []string{"key", "value", "note"},
			rows: [][]string{
				{"a"},
				{"bb", "2"},
				{"ccc", "3", "x", "лишняя"},
			},
		},
		{
			name:   "no_rows",
			header: []string{"id", "title"},
		},
		{
			name:   "wide_cells",
			header: []string{"go", "x"},
			rows: [][]string{
				{"горутины и каналы", ""},
				{"", "y"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Render(tt.header, tt.rows)
			path := filepath.Join("testdata", tt.name+".golden")
			if *update {
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("не удалось прочитать эталон: %v", err)
			}
			if got != string(want) {
				t.Errorf("вывод не совпал с %s\nполучено:\n%s\nожидалось:\n%s", path, got, want)
			}
		})
	}
}

func TestRenderEmptyHeader(t *testing.T) {
	if got := Render(nil, [][]string{{"a"}}); got != "" {
		t.Errorf("Render(nil, ...) = %q, ожидалась пустая строка", got)
	}
}
