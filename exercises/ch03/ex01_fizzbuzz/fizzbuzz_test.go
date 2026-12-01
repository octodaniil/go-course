package fizzbuzz

import (
	"slices"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	tests := []struct {
		n    int
		want []string
	}{
		{0, []string{}},
		{-5, []string{}},
		{1, []string{"1"}},
		{5, []string{"1", "2", "Fizz", "4", "Buzz"}},
		{15, []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}},
	}
	for _, tt := range tests {
		got := FizzBuzz(tt.n)
		if !slices.Equal(got, tt.want) {
			t.Errorf("FizzBuzz(%d) = %q, ожидалось %q", tt.n, got, tt.want)
		}
	}
}

func TestFizzBuzzLong(t *testing.T) {
	got := FizzBuzz(100)
	if len(got) != 100 {
		t.Fatalf("len(FizzBuzz(100)) = %d, ожидалось 100", len(got))
	}
	checks := []struct {
		i    int
		want string
	}{
		{30, "FizzBuzz"}, {45, "FizzBuzz"}, {98, "98"}, {99, "Fizz"}, {100, "Buzz"},
	}
	for _, c := range checks {
		if got[c.i-1] != c.want {
			t.Errorf("FizzBuzz(100)[%d] (число %d) = %q, ожидалось %q", c.i-1, c.i, got[c.i-1], c.want)
		}
	}
}

func TestCount(t *testing.T) {
	tests := []struct {
		n                    int
		fizz, buzz, fizzbuzz int
	}{
		{0, 0, 0, 0},
		{15, 4, 2, 1},
		{100, 27, 14, 6},
	}
	for _, tt := range tests {
		f, b, fb := Count(tt.n)
		if f != tt.fizz || b != tt.buzz || fb != tt.fizzbuzz {
			t.Errorf("Count(%d) = (%d, %d, %d), ожидалось (%d, %d, %d)", tt.n, f, b, fb, tt.fizz, tt.buzz, tt.fizzbuzz)
		}
	}
}
