package chunk

import (
	"fmt"
	"slices"
	"testing"
)

func equalChunks(a, b [][]int) bool {
	return slices.EqualFunc(a, b, func(x, y []int) bool { return slices.Equal(x, y) })
}

func TestChunk(t *testing.T) {
	tests := []struct {
		in   []int
		n    int
		want [][]int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{[]int{1, 2, 3, 4, 5, 6}, 3, [][]int{{1, 2, 3}, {4, 5, 6}}},
		{[]int{1, 2, 3}, 5, [][]int{{1, 2, 3}}},
		{[]int{1, 2, 3}, 1, [][]int{{1}, {2}, {3}}},
		{[]int{1, 2, 3}, 3, [][]int{{1, 2, 3}}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%v по %d", tt.in, tt.n), func(t *testing.T) {
			got := Chunk(tt.in, tt.n)
			if !equalChunks(got, tt.want) {
				t.Errorf("Chunk(%v, %d) = %v, ожидалось %v", tt.in, tt.n, got, tt.want)
			}
		})
	}
}

func TestChunkEdge(t *testing.T) {
	t.Run("пустой срез", func(t *testing.T) {
		if got := Chunk([]int{}, 3); len(got) != 0 {
			t.Errorf("Chunk([], 3) = %v, ожидался пустой результат", got)
		}
	})
	t.Run("n = 0", func(t *testing.T) {
		if got := Chunk([]int{1, 2}, 0); got != nil {
			t.Errorf("Chunk([1 2], 0) = %v, ожидался nil", got)
		}
	})
	t.Run("n < 0", func(t *testing.T) {
		if got := Chunk([]int{1, 2}, -1); got != nil {
			t.Errorf("Chunk([1 2], -1) = %v, ожидался nil", got)
		}
	})
}

func TestChunkSharesMemory(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	chunks := Chunk(s, 2)
	if len(chunks) != 3 {
		t.Fatalf("Chunk(%v, 2) вернул %d чанков, ожидалось 3", s, len(chunks))
	}
	if &chunks[1][0] != &s[2] {
		t.Errorf("чанки должны быть подсрезами исходного среза, а не копиями")
	}
}

func TestChunkAppendIsSafe(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	chunks := Chunk(s, 2)
	if len(chunks) != 3 {
		t.Fatalf("Chunk(%v, 2) вернул %d чанков, ожидалось 3", s, len(chunks))
	}
	chunks[0] = append(chunks[0], 100)
	if !slices.Equal(chunks[1], []int{3, 4}) {
		t.Errorf("append к chunks[0] испортил chunks[1]: %v (ограничь ёмкость чанков)", chunks[1])
	}
	if !slices.Equal(s, []int{1, 2, 3, 4, 5}) {
		t.Errorf("append к chunks[0] испортил исходный срез: %v", s)
	}
	for i, c := range chunks {
		if cap(c) != len(c) && i != 0 {
			t.Errorf("cap(chunks[%d]) = %d, ожидалось равенство длине %d", i, cap(c), len(c))
		}
	}
}
