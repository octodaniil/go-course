package mapfilter

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	if got := Map([]int{1, 2, 3}, func(x int) int { return x * x }); !reflect.DeepEqual(got, []int{1, 4, 9}) {
		t.Errorf("Map(квадраты) = %v, ожидалось [1 4 9]", got)
	}
	if got := Map([]int{7, 42}, strconv.Itoa); !reflect.DeepEqual(got, []string{"7", "42"}) {
		t.Errorf("Map(strconv.Itoa) = %q, ожидалось [7 42]", got)
	}
	if got := Map([]string{"go", "мир"}, func(s string) int { return len(s) }); !reflect.DeepEqual(got, []int{2, 6}) {
		t.Errorf("Map(len) = %v, ожидалось [2 6]", got)
	}
	if got := Map([]int{}, strconv.Itoa); got == nil || len(got) != 0 {
		t.Errorf("Map(пустой срез) = %#v, ожидался пустой (не nil) срез", got)
	}
	if got := Map(nil, strconv.Itoa); got != nil {
		t.Errorf("Map(nil) = %#v, ожидалось nil", got)
	}
}

func TestFilter(t *testing.T) {
	src := []int{1, 2, 3, 4, 5, 6}
	even := Filter(src, func(x int) bool { return x%2 == 0 })
	if !reflect.DeepEqual(even, []int{2, 4, 6}) {
		t.Errorf("Filter(чётные) = %v, ожидалось [2 4 6]", even)
	}
	if !reflect.DeepEqual(src, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("Filter не должен менять исходный срез, получилось %v", src)
	}
	words := Filter([]string{"go", "", "rust", ""}, func(s string) bool { return s != "" })
	if !reflect.DeepEqual(words, []string{"go", "rust"}) {
		t.Errorf("Filter(непустые) = %q", words)
	}
	if got := Filter([]int{1, 3}, func(x int) bool { return x > 10 }); len(got) != 0 {
		t.Errorf("Filter(ничего не подходит) = %v, ожидалось пусто", got)
	}
}

func TestReduce(t *testing.T) {
	sum := Reduce([]int{1, 2, 3, 4}, 0, func(acc, x int) int { return acc + x })
	if sum != 10 {
		t.Errorf("Reduce(сумма) = %d, ожидалось 10", sum)
	}
	joined := Reduce([]int{1, 2, 3}, "", func(acc string, x int) string { return acc + strconv.Itoa(x) })
	if joined != "123" {
		t.Errorf("Reduce(склейка) = %q, ожидалось %q", joined, "123")
	}
	longest := Reduce(strings.Fields("a quick brown fox"), "", func(best, w string) string {
		if len(w) > len(best) {
			return w
		}
		return best
	})
	if longest != "quick" {
		t.Errorf("Reduce(самое длинное) = %q, ожидалось %q", longest, "quick")
	}
	if got := Reduce(nil, 99, func(acc, x int) int { return acc + x }); got != 99 {
		t.Errorf("Reduce(nil, 99) = %d, ожидалось 99", got)
	}
}

func TestContainsIndex(t *testing.T) {
	type point struct{ X, Y int }
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"int есть", Contains([]int{1, 2, 3}, 2), true},
		{"int нет", Contains([]int{1, 2, 3}, 5), false},
		{"string", Contains([]string{"a", "b"}, "b"), true},
		{"struct", Contains([]point{{1, 2}, {3, 4}}, point{3, 4}), true},
		{"nil", Contains(nil, 0), false},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("Contains (%s) = %v, ожидалось %v", tt.name, tt.got, tt.want)
		}
	}
	if i := Index([]string{"a", "bb", "ccc"}, func(s string) bool { return len(s) > 1 }); i != 1 {
		t.Errorf("Index = %d, ожидалось 1", i)
	}
	if i := Index([]int{1, 2}, func(x int) bool { return x > 5 }); i != -1 {
		t.Errorf("Index(не найдено) = %d, ожидалось -1", i)
	}
}
