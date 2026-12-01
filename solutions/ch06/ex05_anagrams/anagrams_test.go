package anagrams

import (
	"slices"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want [][]string
	}{
		{
			"кириллица",
			[]string{"кот", "листок", "ток", "слиток", "стол"},
			[][]string{{"кот", "ток"}, {"листок", "слиток"}, {"стол"}},
		},
		{
			"латиница",
			[]string{"eat", "tea", "tan", "ate", "nat", "bat"},
			[][]string{{"ate", "eat", "tea"}, {"bat"}, {"nat", "tan"}},
		},
		{
			"регистр",
			[]string{"Listen", "silent", "Enlist", "google"},
			[][]string{{"Enlist", "Listen", "silent"}, {"google"}},
		},
		{
			"повторы",
			[]string{"ab", "ba", "ab"},
			[][]string{{"ab", "ab", "ba"}},
		},
		{
			"одно слово",
			[]string{"go"},
			[][]string{{"go"}},
		},
		{
			"пустая строка",
			[]string{"", "a", ""},
			[][]string{{"", ""}, {"a"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.in)
			got := GroupAnagrams(in)
			if !slices.EqualFunc(got, tt.want, slices.Equal[[]string]) {
				t.Errorf("GroupAnagrams(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
	t.Run("пустой вход", func(t *testing.T) {
		if got := GroupAnagrams(nil); len(got) != 0 {
			t.Errorf("GroupAnagrams(nil) = %q, ожидался пустой результат", got)
		}
	})
}
