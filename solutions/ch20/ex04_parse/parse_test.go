package parse

import (
	"testing"
)

func TestSumInts(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"", 0, false},
		{"   ", 0, false},
		{"42", 42, false},
		{"1,2,3", 6, false},
		{" 1 , 2 ,3 ", 6, false},
		{"-5,10", 5, false},
		{"1,,2", 0, true},
		{"1,a", 0, true},
		{"1,2,", 0, true},
		{"1 2", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := SumInts(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SumInts(%q): ошибка %v, ожидалась ошибка: %v", tt.in, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("SumInts(%q) = %d, ожидалось %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestField(t *testing.T) {
	line := "id,name,,email"
	tests := []struct {
		i      int
		want   string
		wantOK bool
	}{
		{0, "id", true},
		{1, "name", true},
		{2, "", true},
		{3, "email", true},
		{4, "", false},
		{-1, "", false},
	}
	for _, tt := range tests {
		got, ok := Field(line, tt.i)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("Field(%q, %d) = %q, %v; ожидалось %q, %v", line, tt.i, got, ok, tt.want, tt.wantOK)
		}
	}
	if got, ok := Field("", 0); got != "" || !ok {
		t.Errorf("Field(\"\", 0) = %q, %v; ожидалось \"\", true (пустая строка — одно пустое поле)", got, ok)
	}
}

func TestParseKV(t *testing.T) {
	var keys, values []string
	err := ParseKV("host=localhost; port = 5432 ;user=admin", func(k, v string) {
		keys = append(keys, k)
		values = append(values, v)
	})
	if err != nil {
		t.Fatalf("ParseKV: неожиданная ошибка %v", err)
	}
	wantK := []string{"host", "port", "user"}
	wantV := []string{"localhost", "5432", "admin"}
	if len(keys) != 3 {
		t.Fatalf("ParseKV вызвала fn %d раз, ожидалось 3 (ключи: %q)", len(keys), keys)
	}
	for i := range wantK {
		if keys[i] != wantK[i] || values[i] != wantV[i] {
			t.Errorf("пара %d = %q=%q, ожидалось %q=%q", i, keys[i], values[i], wantK[i], wantV[i])
		}
	}

	bad := []string{"novalue", "a=1;;b=2", "=1", "a=1;b"}
	for _, s := range bad {
		if err := ParseKV(s, func(string, string) {}); err == nil {
			t.Errorf("ParseKV(%q) должна вернуть ошибку", s)
		}
	}
	if err := ParseKV("", func(string, string) {
		t.Error("fn не должна вызываться для пустой строки")
	}); err != nil {
		t.Errorf("ParseKV(\"\") = %v, ожидалось nil", err)
	}
}

func TestZeroAllocs(t *testing.T) {
	input := "10, 20, 30, 40, 50, 60, 70, 80, 90, 100"
	if s, err := SumInts(input); err != nil || s != 550 {
		t.Fatalf("SumInts работает неверно: %d, %v", s, err)
	}
	csv := "a,b,c,d,e,f,g,h"
	if f, ok := Field(csv, 7); !ok || f != "h" {
		t.Fatalf("Field работает неверно: %q, %v", f, ok)
	}
	kv := "a=1;b=2;c=3;d=4"
	n := 0
	count := func(k, v string) { n++ }
	if err := ParseKV(kv, count); err != nil || n != 4 {
		t.Fatalf("ParseKV работает неверно: %d вызовов, %v", n, err)
	}

	tests := []struct {
		name string
		f    func()
	}{
		{"SumInts", func() { _, _ = SumInts(input) }},
		{"Field", func() { _, _ = Field(csv, 7) }},
		{"ParseKV", func() { _ = ParseKV(kv, count) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if allocs := testing.AllocsPerRun(100, tt.f); allocs != 0 {
				t.Errorf("%s: %.0f аллокаций на вызов, ожидалось 0 (не используй strings.Split/Fields)", tt.name, allocs)
			}
		})
	}
}
