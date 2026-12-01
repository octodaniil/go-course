package wordfreq

import (
	"maps"
	"testing"
)

func TestWordFreq(t *testing.T) {
	tests := []struct {
		name string
		text string
		want map[string]int
	}{
		{"пустая строка", "", map[string]int{}},
		{"только пробелы", "   \t\n ", map[string]int{}},
		{"одно слово", "hello", map[string]int{"hello": 1}},
		{"пример", "Go is fun and go is fast", map[string]int{"go": 2, "is": 2, "fun": 1, "and": 1, "fast": 1}},
		{"регистр", "GO Go gO go", map[string]int{"go": 4}},
		{"разные пробелы", "a\tb\nc  a", map[string]int{"a": 2, "b": 1, "c": 1}},
		{"кириллица", "Мама мыла раму мама", map[string]int{"мама": 2, "мыла": 1, "раму": 1}},
		{"знаки препинания не трогаем", "go, go", map[string]int{"go,": 1, "go": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WordFreq(tt.text)
			if !maps.Equal(got, tt.want) {
				t.Errorf("WordFreq(%q) = %v, ожидалось %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestWordFreqWritable(t *testing.T) {
	// Результат должен быть настоящей map, в которую можно писать (не nil).
	got := WordFreq("")
	if got == nil {
		t.Fatal("WordFreq(\"\") вернул nil map — в неё нельзя писать; верни пустую map")
	}
	got["x"] = 1
}
