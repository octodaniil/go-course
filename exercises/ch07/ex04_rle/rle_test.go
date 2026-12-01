package rle

import (
	"strings"
	"testing"
)

var pairs = []struct {
	plain, packed string
}{
	{"aaabcc", "a3bc2"},
	{"abc", "abc"},
	{"a", "a"},
	{"жжжжжжжжжжжж", "ж12"},
	{"ааббв", "а2б2в"},
	{"😀😀😀!", "😀3!"},
	{"  x  ", " 2x 2"},
	{"aabaa", "a2ba2"},
	{strings.Repeat("z", 100) + "y", "z100y"},
}

func TestCompress(t *testing.T) {
	for _, tt := range pairs {
		t.Run(tt.packed, func(t *testing.T) {
			if got := Compress(tt.plain); got != tt.packed {
				t.Errorf("Compress(%q) = %q, ожидалось %q", tt.plain, got, tt.packed)
			}
		})
	}
	t.Run("пустая", func(t *testing.T) {
		if got := Compress(""); got != "" {
			t.Errorf("Compress(\"\") = %q, ожидалась пустая строка", got)
		}
	})
}

func TestDecompress(t *testing.T) {
	for _, tt := range pairs {
		t.Run(tt.packed, func(t *testing.T) {
			got, err := Decompress(tt.packed)
			if err != nil || got != tt.plain {
				t.Errorf("Decompress(%q) = %q, %v; ожидалось %q, nil", tt.packed, got, err, tt.plain)
			}
		})
	}
}

func TestDecompressErrors(t *testing.T) {
	bad := []string{"3a", "5", "a0", "a1", "a05", "ab1c"}
	for _, s := range bad {
		t.Run(s, func(t *testing.T) {
			if got, err := Decompress(s); err == nil {
				t.Errorf("Decompress(%q) = %q, nil; ожидалась ошибка", s, got)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	for _, s := range []string{"", "hello", "mississippi", "ооооочень дооолго", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaab"} {
		got, err := Decompress(Compress(s))
		if err != nil || got != s {
			t.Errorf("Decompress(Compress(%q)) = %q, %v; ожидалось исходное", s, got, err)
		}
	}
	if Compress("mississippi") != "mis2is2ip2i" {
		t.Errorf("Compress(%q) = %q, ожидалось %q", "mississippi", Compress("mississippi"), "mis2is2ip2i")
	}
}
