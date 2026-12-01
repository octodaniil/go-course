package duration

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"0s", 0},
		{"45s", 45},
		{"90s", 90},
		{"1m", 60},
		{"1h30m", 5400},
		{"2d", 172800},
		{"1d2h3m4s", 93784},
		{"1d1s", 86401},
		{"90m", 5400},
		{"100h", 360000},
		{"007s", 7},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := Parse(tt.in)
			if err != nil || got != tt.want {
				t.Errorf("Parse(%q) = %d, %v; ожидалось %d, nil", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	bad := []string{
		"",       // пусто
		"15",     // число без единицы
		"h",      // единица без числа
		"5x",     // неизвестная единица
		"30m1h",  // неправильный порядок
		"1h1h",   // повтор единицы
		"1h 30m", // пробел
		"-5s",    // знак
		"1.5h",   // дробное число
		"1h30",   // хвост без единицы
		"1hm",    // m без числа
		"１h",     // «полноширинная» цифра — не ASCII
	}
	for _, s := range bad {
		t.Run(s, func(t *testing.T) {
			if got, err := Parse(s); err == nil {
				t.Errorf("Parse(%q) = %d, nil; ожидалась ошибка", s, got)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{0, "0s"},
		{59, "59s"},
		{60, "1m"},
		{5400, "1h30m"},
		{93784, "1d2h3m4s"},
		{86400, "1d"},
		{86401, "1d1s"},
		{3600 * 25, "1d1h"},
		{-61, "-1m1s"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := Format(tt.in); got != tt.want {
				t.Errorf("Format(%d) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	for _, sec := range []int{1, 61, 3599, 3601, 86399, 86400 * 7, 123456} {
		s := Format(sec)
		got, err := Parse(s)
		if err != nil || got != sec {
			t.Errorf("Parse(Format(%d)) = Parse(%q) = %d, %v; ожидалось %d", sec, s, got, err, sec)
		}
	}
}
