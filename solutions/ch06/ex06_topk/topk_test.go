package topk

import (
	"slices"
	"strings"
	"testing"
)

func TestTopK(t *testing.T) {
	tests := []struct {
		name string
		text string
		k    int
		want []string
	}{
		{"пример", "b a c a b a", 2, []string{"a", "b"}},
		{"все", "b a c a b a", 3, []string{"a", "b", "c"}},
		{"k больше числа слов", "Go go GO rust", 5, []string{"go", "rust"}},
		{"равные частоты по алфавиту", "x z y", 2, []string{"x", "y"}},
		{"равные частоты среди лидеров", "pear apple pear apple fig", 2, []string{"apple", "pear"}},
		{"кириллица", "Да нет да ДА нет может", 2, []string{"да", "нет"}},
		{"k = 1", "one two two three three three", 1, []string{"three"}},
		{"многострочный текст", "a\nb\ta\n\nb c a", 3, []string{"a", "b", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Несколько повторов ловят зависимость от порядка обхода map.
			for range 10 {
				got := TopK(tt.text, tt.k)
				if !slices.Equal(got, tt.want) {
					t.Fatalf("TopK(%q, %d) = %q, ожидалось %q", tt.text, tt.k, got, tt.want)
				}
			}
		})
	}
}

func TestTopKEmpty(t *testing.T) {
	tests := []struct {
		name string
		text string
		k    int
	}{
		{"пустой текст", "", 3},
		{"k = 0", "a b c", 0},
		{"k < 0", "a b c", -2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TopK(tt.text, tt.k); len(got) != 0 {
				t.Errorf("TopK(%q, %d) = %q, ожидался пустой срез", tt.text, tt.k, got)
			}
		})
	}
}

func TestTopKLarge(t *testing.T) {
	var sb strings.Builder
	for i := range 1000 {
		sb.WriteString("common ")
		if i%2 == 0 {
			sb.WriteString("half ")
		}
		if i%10 == 0 {
			sb.WriteString("rare ")
		}
	}
	got := TopK(sb.String(), 3)
	want := []string{"common", "half", "rare"}
	if !slices.Equal(got, want) {
		t.Errorf("TopK(большой текст, 3) = %q, ожидалось %q", got, want)
	}
}
