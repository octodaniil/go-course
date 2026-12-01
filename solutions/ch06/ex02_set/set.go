// Упражнение 6.2 — Операции над множествами (решение)
package set

import (
	"maps"
	"slices"
)

// toSet превращает срез в множество, заодно убирая повторы.
// struct{} занимает 0 байт — храним только ключи.
func toSet(items []string) map[string]struct{} {
	s := make(map[string]struct{}, len(items))
	for _, it := range items {
		s[it] = struct{}{}
	}
	return s
}

// sortedKeys возвращает ключи множества по возрастанию.
// Сортировка обязательна: порядок обхода map случаен.
func sortedKeys(s map[string]struct{}) []string {
	return slices.Sorted(maps.Keys(s))
}

// Union возвращает отсортированное объединение a и b без повторов.
func Union(a, b []string) []string {
	s := toSet(a)
	for _, x := range b {
		s[x] = struct{}{}
	}
	return sortedKeys(s)
}

// Intersection возвращает отсортированное пересечение a и b без повторов.
func Intersection(a, b []string) []string {
	inB := toSet(b)
	res := make(map[string]struct{})
	for _, x := range a {
		if _, ok := inB[x]; ok {
			res[x] = struct{}{} // повторы из a схлопнутся сами
		}
	}
	return sortedKeys(res)
}

// Difference возвращает отсортированные элементы a, которых нет в b, без повторов.
func Difference(a, b []string) []string {
	s := toSet(a)
	for _, x := range b {
		delete(s, x) // удаление отсутствующего ключа безопасно
	}
	return sortedKeys(s)
}
