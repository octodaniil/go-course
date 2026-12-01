// Упражнение 5.8 — Очередь задач (решение)
package tasks

import (
	"cmp"
	"slices"
)

// Task — задача с именем и приоритетом (больше — важнее).
type Task struct {
	Name     string
	Priority int
}

// SortByPriority стабильно сортирует задачи по убыванию приоритета.
// SortFunc (pdqsort) не гарантирует порядок равных, поэтому — SortStableFunc.
func SortByPriority(tasks []Task) {
	slices.SortStableFunc(tasks, func(a, b Task) int {
		return cmp.Compare(b.Priority, a.Priority) // b, a — по убыванию
	})
}

// Head возвращает первые n задач с ограниченной ёмкостью.
// Трёхиндексный срез: cap == len, поэтому append к результату
// всегда выделит новый массив и не затрёт tasks[n].
func Head(tasks []Task, n int) []Task {
	n = max(0, min(n, len(tasks)))
	return tasks[:n:n]
}

// Merge склеивает группы задач в новый срез точного размера.
// slices.Concat выделяет ровно сумму длин и копирует элементы,
// так что общей памяти с аргументами нет.
func Merge(groups ...[]Task) []Task {
	return slices.Concat(groups...)
}

// Key превращает 16-байтовый идентификатор в массив.
// Преобразование [16]byte(id) копирует данные (Go 1.20+); длину проверяем
// заранее, иначе при len(id) < 16 будет паника.
func Key(id []byte) ([16]byte, bool) {
	if len(id) != 16 {
		return [16]byte{}, false
	}
	return [16]byte(id), true
}
