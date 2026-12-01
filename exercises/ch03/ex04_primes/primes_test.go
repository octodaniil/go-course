package primes

import (
	"slices"
	"testing"
)

func TestIsPrime(t *testing.T) {
	primes := []int{2, 3, 5, 7, 11, 13, 97, 7919, 104729, 2147483647}
	for _, p := range primes {
		if !IsPrime(p) {
			t.Errorf("IsPrime(%d) = false, ожидалось true", p)
		}
	}
	notPrimes := []int{-7, -1, 0, 1, 4, 9, 15, 25, 49, 91, 7917, 104730, 2147483649}
	for _, n := range notPrimes {
		if IsPrime(n) {
			t.Errorf("IsPrime(%d) = true, ожидалось false", n)
		}
	}
}

func TestUpTo(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{-1, []int{}},
		{0, []int{}},
		{1, []int{}},
		{2, []int{2}},
		{10, []int{2, 3, 5, 7}},
		{30, []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29}},
		{31, []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31}},
	}
	for _, tt := range tests {
		if got := UpTo(tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("UpTo(%d) = %v, ожидалось %v", tt.n, got, tt.want)
		}
	}
}

func TestUpToCount(t *testing.T) {
	tests := []struct{ n, count int }{
		{100, 25},
		{1000, 168},
		{100000, 9592},
	}
	for _, tt := range tests {
		if got := len(UpTo(tt.n)); got != tt.count {
			t.Errorf("len(UpTo(%d)) = %d, ожидалось %d", tt.n, got, tt.count)
		}
	}
}

func TestNth(t *testing.T) {
	tests := []struct{ n, want int }{
		{1, 2}, {2, 3}, {6, 13}, {100, 541}, {10001, 104743}, {0, 0}, {-3, 0},
	}
	for _, tt := range tests {
		if got := Nth(tt.n); got != tt.want {
			t.Errorf("Nth(%d) = %d, ожидалось %d", tt.n, got, tt.want)
		}
	}
}
