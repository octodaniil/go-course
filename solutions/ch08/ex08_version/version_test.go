package version

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in      string
		want    Version
		wantErr bool
	}{
		{"1.2.3", Version{1, 2, 3}, false},
		{"v1.2.3", Version{1, 2, 3}, false},
		{"0.0.0", Version{0, 0, 0}, false},
		{"v10.20.30", Version{10, 20, 30}, false},
		{"", Version{}, true},
		{"v", Version{}, true},
		{"1.2", Version{}, true},
		{"1.2.3.4", Version{}, true},
		{"1.x.3", Version{}, true},
		{"1..3", Version{}, true},
		{"-1.2.3", Version{}, true},
		{"1.2.+3", Version{}, true},
		{"V1.2.3", Version{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := Parse(tt.in)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Errorf("Parse(%q): ошибка = %v, ожидалась ErrInvalid", tt.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q): неожиданная ошибка %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %#v, ожидалось %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	v := Version{1, 2, 3}
	if got := v.String(); got != "v1.2.3" {
		t.Errorf("String() = %q, ожидалось %q", got, "v1.2.3")
	}
	// Печать ЗНАЧЕНИЯ, указателя и среза значений через fmt.
	// Если String объявлен с получателем-указателем, первая и третья проверки упадут.
	cases := []struct {
		name string
		arg  any
		want string
	}{
		{"значение", v, "v1.2.3"},
		{"указатель", &v, "v1.2.3"},
		{"срез значений", []Version{{1, 0, 0}, {0, 9, 1}}, "[v1.0.0 v0.9.1]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := fmt.Sprint(c.arg); got != c.want {
				t.Errorf("fmt.Sprint(%s) = %q, ожидалось %q", c.name, got, c.want)
			}
		})
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		a, b Version
		want int
	}{
		{Version{1, 2, 3}, Version{1, 2, 3}, 0},
		{Version{1, 2, 3}, Version{1, 2, 4}, -1},
		{Version{1, 3, 0}, Version{1, 2, 9}, 1},
		{Version{2, 0, 0}, Version{1, 99, 99}, 1},
		{Version{0, 9, 0}, Version{1, 0, 0}, -1},
	}
	for _, tt := range tests {
		t.Run(tt.a.String()+"_"+tt.b.String(), func(t *testing.T) {
			if got := tt.a.Compare(tt.b); got != tt.want {
				t.Errorf("%v.Compare(%v) = %d, ожидалось %d", tt.a, tt.b, got, tt.want)
			}
			if got := tt.a.Less(tt.b); got != (tt.want < 0) {
				t.Errorf("%v.Less(%v) = %v, ожидалось %v", tt.a, tt.b, got, tt.want < 0)
			}
		})
	}
}

func TestSort(t *testing.T) {
	vs := []Version{{1, 10, 0}, {1, 2, 0}, {0, 1, 0}, {1, 2, 0}, {2, 0, 0}}
	Sort(vs)
	want := []Version{{0, 1, 0}, {1, 2, 0}, {1, 2, 0}, {1, 10, 0}, {2, 0, 0}}
	if !slices.Equal(vs, want) {
		t.Errorf("Sort = %v, ожидалось %v", vs, want)
	}
	Sort(nil) // не должно паниковать
}

func TestUnique(t *testing.T) {
	tests := []struct {
		name string
		in   []Version
		want []Version
	}{
		{"пусто", nil, []Version{}},
		{"без повторов", []Version{{1, 0, 0}, {0, 1, 0}}, []Version{{1, 0, 0}, {0, 1, 0}}},
		{"повторы", []Version{{1, 0, 0}, {0, 1, 0}, {1, 0, 0}, {0, 1, 0}, {3, 0, 0}},
			[]Version{{1, 0, 0}, {0, 1, 0}, {3, 0, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.in)
			got := Unique(in)
			if len(got) != len(tt.want) || (len(got) > 0 && !slices.Equal(got, tt.want)) {
				t.Errorf("Unique(%v) = %v, ожидалось %v", tt.in, got, tt.want)
			}
			if !slices.Equal(in, tt.in) {
				t.Errorf("Unique изменила входной срез: %v, было %v", in, tt.in)
			}
		})
	}
}

func TestLatestByMajor(t *testing.T) {
	vs := []Version{{1, 2, 0}, {2, 0, 1}, {1, 10, 3}, {0, 9, 0}, {2, 0, 0}, {1, 10, 2}}
	got := LatestByMajor(vs)
	want := map[int]Version{0: {0, 9, 0}, 1: {1, 10, 3}, 2: {2, 0, 1}}
	if len(got) != len(want) {
		t.Fatalf("LatestByMajor = %v, ожидалось %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("LatestByMajor[%d] = %v, ожидалось %v", k, got[k], v)
		}
	}
	if got := LatestByMajor(nil); len(got) != 0 {
		t.Errorf("LatestByMajor(nil) = %v, ожидалась пустая map", got)
	}
}
