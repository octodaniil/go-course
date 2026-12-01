package graph

import (
	"slices"
	"testing"
	"time"
)

var metro = map[string][]string{
	"A": {"B", "C"},
	"B": {"D"},
	"C": {"D", "E"},
	"D": {"F"},
	"E": {"F"},
}

var cyclic = map[string][]string{
	"a": {"b"},
	"b": {"c", "a"},
	"c": {"a", "d"},
	"d": {"d"}, // петля
	"x": {"a"},
}

func TestReachable(t *testing.T) {
	tests := []struct {
		name string
		g    map[string][]string
		from string
		want []string
	}{
		{"из C", metro, "C", []string{"C", "D", "E", "F"}},
		{"из A", metro, "A", []string{"A", "B", "C", "D", "E", "F"}},
		{"тупик", metro, "F", []string{"F"}},
		{"вершина не ключ map", metro, "Z", []string{"Z"}},
		{"цикл", cyclic, "b", []string{"a", "b", "c", "d"}},
		{"цикл не идёт назад", cyclic, "a", []string{"a", "b", "c", "d"}},
		{"петля", cyclic, "d", []string{"d"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			done := make(chan []string, 1)
			go func() { done <- Reachable(tt.g, tt.from) }()
			select {
			case got := <-done:
				if !slices.Equal(got, tt.want) {
					t.Errorf("Reachable(g, %q) = %v, ожидалось %v", tt.from, got, tt.want)
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("Reachable(g, %q) завис — забыли отмечать посещённые вершины?", tt.from)
			}
		})
	}
}

// validPath проверяет, что path — путь от from до to по рёбрам графа g.
func validPath(g map[string][]string, path []string, from, to string) bool {
	if len(path) == 0 || path[0] != from || path[len(path)-1] != to {
		return false
	}
	for i := 0; i+1 < len(path); i++ {
		if !slices.Contains(g[path[i]], path[i+1]) {
			return false
		}
	}
	return true
}

func TestShortestPath(t *testing.T) {
	tests := []struct {
		name     string
		g        map[string][]string
		from, to string
		wantLen  int // количество вершин в пути; 0 — пути нет
	}{
		{"A → F", metro, "A", "F", 4},
		{"A → D", metro, "A", "D", 3},
		{"C → F", metro, "C", "F", 3},
		{"A → B", metro, "A", "B", 2},
		{"сам в себя", metro, "A", "A", 1},
		{"нет пути", metro, "F", "A", 0},
		{"неизвестная вершина", metro, "A", "Z", 0},
		{"цикл: b → a напрямую", cyclic, "b", "a", 2},
		{"цикл: a → d", cyclic, "a", "d", 4},
		{"x → c", cyclic, "x", "c", 4},
		{"из петли не выбраться", cyclic, "d", "a", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			done := make(chan []string, 1)
			go func() { done <- ShortestPath(tt.g, tt.from, tt.to) }()
			var got []string
			select {
			case got = <-done:
			case <-time.After(2 * time.Second):
				t.Fatalf("ShortestPath(g, %q, %q) завис — забыли отмечать посещённые вершины?", tt.from, tt.to)
			}
			if tt.wantLen == 0 {
				if got != nil {
					t.Errorf("ShortestPath(g, %q, %q) = %v, ожидался nil (пути нет)", tt.from, tt.to, got)
				}
				return
			}
			if !validPath(tt.g, got, tt.from, tt.to) {
				t.Errorf("ShortestPath(g, %q, %q) = %v — это не путь из %q в %q", tt.from, tt.to, got, tt.from, tt.to)
				return
			}
			if len(got) != tt.wantLen {
				t.Errorf("ShortestPath(g, %q, %q) = %v (%d вершин), а кратчайший путь содержит %d вершин",
					tt.from, tt.to, got, len(got), tt.wantLen)
			}
		})
	}
}
