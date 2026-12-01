package runes

import "testing"

func TestLengths(t *testing.T) {
	tests := []struct {
		in               string
		wantB, wantRunes int
	}{
		{"", 0, 0},
		{"Go", 2, 2},
		{"Привет", 12, 6},
		{"Go, мир!", 11, 8},
		{"日本", 6, 2},
		{"😀", 4, 1},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			b, r := Lengths(tt.in)
			if b != tt.wantB || r != tt.wantRunes {
				t.Errorf("Lengths(%q) = (%d, %d), ожидалось (%d, %d)", tt.in, b, r, tt.wantB, tt.wantRunes)
			}
		})
	}
}

func TestFirstRune(t *testing.T) {
	tests := []struct {
		in     string
		want   rune
		wantOK bool
	}{
		{"Go", 'G', true},
		{"Ёлка", 'Ё', true},
		{"😀!", '😀', true},
		{"", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			r, ok := FirstRune(tt.in)
			if r != tt.want || ok != tt.wantOK {
				t.Errorf("FirstRune(%q) = (%q, %v), ожидалось (%q, %v)", tt.in, r, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestUpperASCII(t *testing.T) {
	tests := []struct {
		in, want byte
	}{
		{'a', 'A'},
		{'z', 'Z'},
		{'m', 'M'},
		{'A', 'A'},
		{'5', '5'},
		{'{', '{'},
		{'`', '`'},
	}
	for _, tt := range tests {
		if got := UpperASCII(tt.in); got != tt.want {
			t.Errorf("UpperASCII(%q) = %q, ожидалось %q", tt.in, got, tt.want)
		}
	}
}

func TestCaesar(t *testing.T) {
	tests := []struct {
		r     rune
		shift int
		want  rune
	}{
		{'a', 1, 'b'},
		{'z', 1, 'a'},
		{'x', 5, 'c'},
		{'c', -3, 'z'},
		{'a', 26, 'a'},
		{'a', -27, 'z'},
		{'m', 1000, 'y'},
		{'A', 3, 'A'},
		{'я', 3, 'я'},
		{'!', 1, '!'},
	}
	for _, tt := range tests {
		if got := Caesar(tt.r, tt.shift); got != tt.want {
			t.Errorf("Caesar(%q, %d) = %q, ожидалось %q", tt.r, tt.shift, got, tt.want)
		}
	}
}
