package expire

import (
	"maps"
	"slices"
	"testing"
)

func TestExpire(t *testing.T) {
	tests := []struct {
		name      string
		cache     map[string]int64
		now       int64
		wantGone  []string
		wantAfter map[string]int64
	}{
		{"пример", map[string]int64{"a": 5, "b": 10, "c": 3}, 5, []string{"a", "c"}, map[string]int64{"b": 10}},
		{"ничего не истекло", map[string]int64{"x": 100, "y": 200}, 1, nil, map[string]int64{"x": 100, "y": 200}},
		{"всё истекло", map[string]int64{"z": 1, "y": 2, "x": 3, "w": 4}, 4, []string{"w", "x", "y", "z"}, map[string]int64{}},
		{"граница включительно", map[string]int64{"k": 7}, 7, []string{"k"}, map[string]int64{}},
		{"пустая", map[string]int64{}, 0, nil, map[string]int64{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := maps.Clone(tt.cache)
			got := Expire(tt.cache, tt.now)
			if len(got) != len(tt.wantGone) || (len(got) > 0 && !slices.Equal(got, tt.wantGone)) {
				t.Errorf("Expire(%v, %d) = %v, ожидалось %v", orig, tt.now, got, tt.wantGone)
			}
			if !maps.Equal(tt.cache, tt.wantAfter) {
				t.Errorf("после Expire(%v, %d) cache = %v, ожидалось %v", orig, tt.now, tt.cache, tt.wantAfter)
			}
		})
	}
	t.Run("nil", func(t *testing.T) {
		if got := Expire(nil, 10); len(got) != 0 {
			t.Errorf("Expire(nil, 10) = %v, ожидался пустой срез", got)
		}
	})
	t.Run("много элементов", func(t *testing.T) {
		cache := make(map[string]int64)
		for i := range 1000 {
			cache[string(rune('a'+i%26))+string(rune('A'+i/26))] = int64(i)
		}
		got := Expire(cache, 499)
		if len(got) != 500 || len(cache) != 500 {
			t.Fatalf("удалено %d, осталось %d; ожидалось 500 и 500", len(got), len(cache))
		}
		if !slices.IsSorted(got) {
			t.Errorf("ключи не отсортированы: %v...", got[:5])
		}
		for _, v := range cache {
			if v <= 499 {
				t.Fatalf("в cache осталась просроченная запись со сроком %d", v)
			}
		}
	})
}

func TestCompact(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]int64
	}{
		{"обычная", map[string]int64{"a": 1, "b": 2, "c": 3}},
		{"пустая", map[string]int64{}},
		{"nil", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := maps.Clone(tt.in)
			got := Compact(tt.in)
			if got == nil {
				t.Fatalf("Compact(%v) вернул nil, ожидалась map", tt.in)
			}
			if !maps.Equal(got, tt.in) {
				t.Fatalf("Compact(%v) = %v, ожидались те же пары", tt.in, got)
			}
			got["новый"] = 42
			if !maps.Equal(tt.in, orig) {
				t.Errorf("запись в результат Compact изменила исходную map: %v", tt.in)
			}
		})
	}
}

func TestAddTag(t *testing.T) {
	tags := map[string][]string{}
	AddTag(tags, "go", "lang")
	AddTag(tags, "go", "lang")
	AddTag(tags, "go", "fast")
	AddTag(tags, "rust", "lang")
	AddTag(tags, "go", "fast")

	want := map[string][]string{
		"go":   {"lang", "fast"},
		"rust": {"lang"},
	}
	if !maps.EqualFunc(tags, want, slices.Equal[[]string]) {
		t.Errorf("после AddTag tags = %v, ожидалось %v", tags, want)
	}
}
