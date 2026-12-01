package groupby

import (
	"reflect"
	"strings"
	"testing"
)

type Employee struct {
	Name string
	Dept string
	Age  int
}

var staff = []Employee{
	{"Анна", "dev", 30},
	{"Борис", "ops", 41},
	{"Вера", "dev", 25},
	{"Глеб", "sales", 35},
	{"Дина", "ops", 29},
	{"Егор", "dev", 52},
}

func names(es []Employee) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Name)
	}
	return out
}

func TestGroupBy(t *testing.T) {
	groups := GroupBy(staff, func(e Employee) string { return e.Dept })
	want := map[string][]string{
		"dev":   {"Анна", "Вера", "Егор"},
		"ops":   {"Борис", "Дина"},
		"sales": {"Глеб"},
	}
	if len(groups) != len(want) {
		t.Fatalf("GroupBy: %d групп, ожидалось %d", len(groups), len(want))
	}
	for dept, ws := range want {
		if got := names(groups[dept]); !reflect.DeepEqual(got, ws) {
			t.Errorf("группа %q = %v, ожидалось %v (порядок сохраняется)", dept, got, ws)
		}
	}
	byDecade := GroupBy(staff, func(e Employee) int { return e.Age / 10 * 10 })
	if got := names(byDecade[20]); !reflect.DeepEqual(got, []string{"Вера", "Дина"}) {
		t.Errorf("группа 20-29 = %v", got)
	}
	if got := GroupBy([]int{}, func(x int) bool { return x > 0 }); got == nil || len(got) != 0 {
		t.Errorf("GroupBy(пусто) = %#v, ожидалась пустая (не nil) map", got)
	}
}

func TestCountBy(t *testing.T) {
	got := CountBy(strings.Fields("a b a c b a"), func(s string) string { return s })
	if want := map[string]int{"a": 3, "b": 2, "c": 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("CountBy = %v, ожидалось %v", got, want)
	}
	byLen := CountBy([]string{"go", "rust", "c", "java", "js"}, func(s string) int { return len(s) })
	if want := map[int]int{2: 2, 4: 2, 1: 1}; !reflect.DeepEqual(byLen, want) {
		t.Errorf("CountBy(len) = %v, ожидалось %v", byLen, want)
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string]int{"pear": 1, "apple": 2, "mango": 3}
	if got := SortedKeys(m); !reflect.DeepEqual(got, []string{"apple", "mango", "pear"}) {
		t.Errorf("SortedKeys = %v", got)
	}
	if got := SortedKeys(map[int]bool{3: true, -1: false, 2: true}); !reflect.DeepEqual(got, []int{-1, 2, 3}) {
		t.Errorf("SortedKeys(map[int]bool) = %v", got)
	}
	if got := SortedKeys(map[string]int{}); len(got) != 0 {
		t.Errorf("SortedKeys(пусто) = %v", got)
	}
}

func TestPartition(t *testing.T) {
	yes, no := Partition(staff, func(e Employee) bool { return e.Age >= 35 })
	if got := names(yes); !reflect.DeepEqual(got, []string{"Борис", "Глеб", "Егор"}) {
		t.Errorf("Partition: yes = %v", got)
	}
	if got := names(no); !reflect.DeepEqual(got, []string{"Анна", "Вера", "Дина"}) {
		t.Errorf("Partition: no = %v", got)
	}
}

func TestUniq(t *testing.T) {
	if got := Uniq([]int{3, 1, 3, 2, 1, 3}); !reflect.DeepEqual(got, []int{3, 1, 2}) {
		t.Errorf("Uniq = %v, ожидалось [3 1 2]", got)
	}
	if got := Uniq([]string{"x"}); !reflect.DeepEqual(got, []string{"x"}) {
		t.Errorf("Uniq([x]) = %v", got)
	}
	if got := Uniq([]int(nil)); len(got) != 0 {
		t.Errorf("Uniq(nil) = %v", got)
	}
}

func TestTopN(t *testing.T) {
	counts := CountBy(strings.Fields("go is fun go is go cool fun x"), func(s string) string { return s })
	tests := []struct {
		n    int
		want []string
	}{
		{1, []string{"go"}},
		{3, []string{"go", "fun", "is"}},
		{10, []string{"go", "fun", "is", "cool", "x"}},
		{0, []string{}},
	}
	for _, tt := range tests {
		got := TopN(counts, tt.n)
		if len(got) == 0 && len(tt.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("TopN(%d) = %v, ожидалось %v", tt.n, got, tt.want)
		}
	}
}
