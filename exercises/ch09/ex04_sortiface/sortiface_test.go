package sortiface

import (
	"reflect"
	"sort"
	"testing"
)

func people() []Person {
	return []Person{
		{"Вера", 30}, {"Анна", 25}, {"Борис", 30}, {"Глеб", 19}, {"Анна", 19},
	}
}

func TestByAge(t *testing.T) {
	ps := people()
	sort.Sort(ByAge(ps))
	want := []Person{{"Анна", 19}, {"Глеб", 19}, {"Анна", 25}, {"Борис", 30}, {"Вера", 30}}
	if !reflect.DeepEqual(ps, want) {
		t.Errorf("sort.Sort(ByAge) = %v, ожидалось %v", ps, want)
	}
	if !sort.IsSorted(ByAge(ps)) {
		t.Errorf("sort.IsSorted(ByAge) = false после сортировки")
	}
}

func TestBy(t *testing.T) {
	tests := []struct {
		name string
		by   By
		want []Person
	}{
		{
			"по имени, затем по возрасту",
			func(a, b *Person) bool {
				if a.Name != b.Name {
					return a.Name < b.Name
				}
				return a.Age < b.Age
			},
			[]Person{{"Анна", 19}, {"Анна", 25}, {"Борис", 30}, {"Вера", 30}, {"Глеб", 19}},
		},
		{
			"по убыванию возраста, затем по убыванию имени",
			func(a, b *Person) bool {
				if a.Age != b.Age {
					return a.Age > b.Age
				}
				return a.Name > b.Name
			},
			[]Person{{"Вера", 30}, {"Борис", 30}, {"Анна", 25}, {"Глеб", 19}, {"Анна", 19}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := people()
			tt.by.Sort(ps)
			if !reflect.DeepEqual(ps, tt.want) {
				t.Errorf("By.Sort = %v, ожидалось %v", ps, tt.want)
			}
		})
	}
}

func TestSortDesc(t *testing.T) {
	ps := people()
	SortDesc(ByAge(ps))
	want := []Person{{"Вера", 30}, {"Борис", 30}, {"Анна", 25}, {"Глеб", 19}, {"Анна", 19}}
	if !reflect.DeepEqual(ps, want) {
		t.Errorf("SortDesc(ByAge) = %v, ожидалось %v", ps, want)
	}

	ints := []int{3, 1, 2}
	SortDesc(sort.IntSlice(ints))
	if !reflect.DeepEqual(ints, []int{3, 2, 1}) {
		t.Errorf("SortDesc(IntSlice) = %v, ожидалось [3 2 1]", ints)
	}
}

func TestMatrix(t *testing.T) {
	rows := [][]int{{1, 9, 5}, {2, 3, 4}, {3, 7, 1}}
	sort.Sort(Matrix{Rows: rows, Col: 1})
	want := [][]int{{2, 3, 4}, {3, 7, 1}, {1, 9, 5}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("сортировка по столбцу 1 = %v, ожидалось %v", rows, want)
	}
	sort.Sort(Matrix{Rows: rows, Col: 2})
	want = [][]int{{3, 7, 1}, {2, 3, 4}, {1, 9, 5}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("сортировка по столбцу 2 = %v, ожидалось %v", rows, want)
	}
}
