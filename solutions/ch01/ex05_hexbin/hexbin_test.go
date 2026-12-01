package hexbin

import "testing"

func TestHexBytes(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Go", "47 6f"},
		{"Я", "d0 af"},
		{"a b", "61 20 62"},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := HexBytes(tt.in); got != tt.want {
				t.Errorf("HexBytes(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestBinary8(t *testing.T) {
	tests := []struct {
		in   byte
		want string
	}{
		{0, "00000000"},
		{5, "00000101"},
		{128, "10000000"},
		{255, "11111111"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := Binary8(tt.in); got != tt.want {
				t.Errorf("Binary8(%d) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestHexUpper(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{255, "0xFF"},
		{0, "0x0"},
		{48879, "0xBEEF"},
		{-1, "-0x1"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := HexUpper(tt.in); got != tt.want {
				t.Errorf("HexUpper(%d) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCodePoint(t *testing.T) {
	tests := []struct {
		in   rune
		want string
	}{
		{'A', "U+0041 'A'"},
		{'Я', "U+042F 'Я'"},
		{'⌘', "U+2318 '⌘'"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := CodePoint(tt.in); got != tt.want {
				t.Errorf("CodePoint(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}
