package matrix

import (
	"fmt"
	"slices"
	"testing"
)

func equal(a, b [][]int) bool {
	return slices.EqualFunc(a, b, func(x, y []int) bool { return slices.Equal(x, y) })
}

func TestNew(t *testing.T) {
	tests := []struct {
		rows, cols int
		want       [][]int
	}{
		{1, 1, [][]int{{0}}},
		{2, 3, [][]int{{0, 0, 0}, {0, 0, 0}}},
		{3, 1, [][]int{{0}, {0}, {0}}},
		{0, 3, nil},
		{3, 0, nil},
		{-1, 2, nil},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%dx%d", tt.rows, tt.cols), func(t *testing.T) {
			got := New(tt.rows, tt.cols)
			if !equal(got, tt.want) || (tt.want == nil && got != nil) {
				t.Errorf("New(%d, %d) = %v, ожидалось %v", tt.rows, tt.cols, got, tt.want)
			}
		})
	}
	t.Run("строки независимы", func(t *testing.T) {
		m := New(2, 2)
		if len(m) != 2 || len(m[0]) != 2 || len(m[1]) != 2 {
			t.Fatalf("New(2, 2) = %v, ожидалась матрица 2x2", m)
		}
		m[0] = append(m[0], 1)
		m[0][0] = 5
		if m[1][0] != 0 {
			t.Errorf("запись в m[0] изменила m[1]: %v", m)
		}
	})
}

func TestTranspose(t *testing.T) {
	tests := []struct {
		name string
		in   [][]int
		want [][]int
	}{
		{"1x1", [][]int{{7}}, [][]int{{7}}},
		{"2x3", [][]int{{1, 2, 3}, {4, 5, 6}}, [][]int{{1, 4}, {2, 5}, {3, 6}}},
		{"строка", [][]int{{1, 2, 3}}, [][]int{{1}, {2}, {3}}},
		{"столбец", [][]int{{1}, {2}}, [][]int{{1, 2}}},
		{"квадратная", [][]int{{1, 2}, {3, 4}}, [][]int{{1, 3}, {2, 4}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := fmt.Sprint(tt.in)
			got := Transpose(tt.in)
			if !equal(got, tt.want) {
				t.Errorf("Transpose(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
			if fmt.Sprint(tt.in) != before {
				t.Errorf("Transpose не должен менять аргумент: был %s, стал %v", before, tt.in)
			}
		})
	}
	t.Run("пустая", func(t *testing.T) {
		if got := Transpose(nil); got != nil {
			t.Errorf("Transpose(nil) = %v, ожидался nil", got)
		}
	})
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		name   string
		a, b   [][]int
		want   [][]int
		wantOK bool
	}{
		{"2x2 на 2x2", [][]int{{1, 2}, {3, 4}}, [][]int{{5, 6}, {7, 8}}, [][]int{{19, 22}, {43, 50}}, true},
		{"единичная", [][]int{{1, 0}, {0, 1}}, [][]int{{9, 8}, {7, 6}}, [][]int{{9, 8}, {7, 6}}, true},
		{"2x3 на 3x1", [][]int{{1, 2, 3}, {4, 5, 6}}, [][]int{{1}, {0}, {-1}}, [][]int{{-2}, {-2}}, true},
		{"строка на столбец", [][]int{{1, 2, 3}}, [][]int{{4}, {5}, {6}}, [][]int{{32}}, true},
		{"столбец на строку", [][]int{{1}, {2}}, [][]int{{3, 4}}, [][]int{{3, 4}, {6, 8}}, true},
		{"несовместимые", [][]int{{1, 2}}, [][]int{{1, 2}}, nil, false},
		{"пустая", nil, [][]int{{1}}, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Multiply(tt.a, tt.b)
			if ok != tt.wantOK || !equal(got, tt.want) {
				t.Errorf("Multiply(%v, %v) = %v, %v; ожидалось %v, %v", tt.a, tt.b, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
