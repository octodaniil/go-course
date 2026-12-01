package roman

import "testing"

var cases = []struct {
	n int
	s string
}{
	{1, "I"},
	{3, "III"},
	{4, "IV"},
	{9, "IX"},
	{14, "XIV"},
	{40, "XL"},
	{90, "XC"},
	{400, "CD"},
	{900, "CM"},
	{1994, "MCMXCIV"},
	{2024, "MMXXIV"},
	{3888, "MMMDCCCLXXXVIII"},
	{3999, "MMMCMXCIX"},
}

func TestToRoman(t *testing.T) {
	for _, c := range cases {
		got, ok := ToRoman(c.n)
		if got != c.s || !ok {
			t.Errorf("ToRoman(%d) = (%q, %v), ожидалось (%q, true)", c.n, got, ok, c.s)
		}
	}
	for _, n := range []int{0, -1, 4000, 10000} {
		got, ok := ToRoman(n)
		if got != "" || ok {
			t.Errorf("ToRoman(%d) = (%q, %v), ожидалось (\"\", false)", n, got, ok)
		}
	}
}

func TestFromRoman(t *testing.T) {
	for _, c := range cases {
		got, ok := FromRoman(c.s)
		if got != c.n || !ok {
			t.Errorf("FromRoman(%q) = (%d, %v), ожидалось (%d, true)", c.s, got, ok, c.n)
		}
	}
}

func TestFromRomanInvalid(t *testing.T) {
	bad := []string{"", "IIII", "IM", "VX", "IC", "MMMM", "ABC", "iv", "XXXX", "VV", "IIV", "CMC"}
	for _, s := range bad {
		got, ok := FromRoman(s)
		if got != 0 || ok {
			t.Errorf("FromRoman(%q) = (%d, %v), ожидалось (0, false)", s, got, ok)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for n := 1; n <= 3999; n++ {
		s, ok := ToRoman(n)
		if !ok {
			t.Fatalf("ToRoman(%d) вернул ok == false", n)
		}
		back, ok := FromRoman(s)
		if back != n || !ok {
			t.Fatalf("FromRoman(ToRoman(%d)) = (%d, %v), ожидалось (%d, true); ToRoman дал %q", n, back, ok, n, s)
		}
	}
}
