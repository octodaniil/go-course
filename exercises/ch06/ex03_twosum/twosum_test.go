package twosum

import (
	"testing"
	"time"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		i, j   int
		ok     bool
	}{
		{"пример", []int{2, 7, 11, 15}, 9, 0, 1, true},
		{"нельзя дважды один индекс", []int{3, 2, 4}, 6, 1, 2, true},
		{"одинаковые значения", []int{3, 3}, 6, 0, 1, true},
		{"нет пары", []int{1, 2}, 10, -1, -1, false},
		{"пустой", nil, 0, -1, -1, false},
		{"один элемент", []int{5}, 10, -1, -1, false},
		{"отрицательные", []int{-3, 4, 3, 90}, 0, 0, 2, true},
		{"минимальный j", []int{1, 5, 4, 2}, 6, 0, 1, true},
		{"минимальный i при равном j", []int{1, 1, 5}, 6, 0, 2, true},
		{"ноль", []int{0, 4, 3, 0}, 0, 0, 3, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, j, ok := TwoSum(tt.nums, tt.target)
			if i != tt.i || j != tt.j || ok != tt.ok {
				t.Errorf("TwoSum(%v, %d) = %d, %d, %v; ожидалось %d, %d, %v",
					tt.nums, tt.target, i, j, ok, tt.i, tt.j, tt.ok)
			}
		})
	}
}

func TestTwoSumLarge(t *testing.T) {
	const n = 200_000
	nums := make([]int, n)
	for k := range nums {
		nums[k] = k * 2 // только чётные числа
	}
	// Сумма последних двух элементов — пара найдётся только в самом конце.
	target := nums[n-2] + nums[n-1]

	start := time.Now()
	i, j, ok := TwoSum(nums, target)
	elapsed := time.Since(start)

	if !ok || i != n-2 || j != n-1 {
		t.Errorf("TwoSum(большой срез) = %d, %d, %v; ожидалось %d, %d, true", i, j, ok, n-2, n-1)
	}
	if elapsed > 2*time.Second {
		t.Errorf("TwoSum работает слишком долго (%v) — нужно решение за O(n) с map", elapsed)
	}
}
