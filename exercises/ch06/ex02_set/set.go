// Упражнение 6.2 — Операции над множествами
//
// Реализуй классические операции над множествами строк. На вход функции получают срезы
// (в них могут быть повторы!), а результат — срез без повторов, ОТСОРТИРОВАННЫЙ по
// возрастанию. Для пустого результата можно вернуть nil или пустой срез.
//
//	a := []string{"go", "rust", "go", "c"}
//	b := []string{"c", "java", "go"}
//
//	Union(a, b)        == [c go java rust]   // есть хотя бы в одном
//	Intersection(a, b) == [c go]             // есть в обоих
//	Difference(a, b)   == [rust]             // есть в a, но нет в b
//
// Требования: сложность O(n log n) — то есть без вложенных циклов «каждый с каждым».
//
// Подсказка: сначала напиши вспомогательную функцию toSet(items []string) map[string]struct{}
// и функцию sortedKeys(set map[string]struct{}) []string. Остальное — несколько строк.
// Подсказка: slices.Sorted(maps.Keys(m)) собирает и сортирует ключи map.
package set

// Union возвращает отсортированное объединение a и b без повторов.
func Union(a, b []string) []string {
	// TODO: реализуй
	return nil
}

// Intersection возвращает отсортированное пересечение a и b без повторов.
func Intersection(a, b []string) []string {
	// TODO: реализуй
	return nil
}

// Difference возвращает отсортированные элементы a, которых нет в b, без повторов.
func Difference(a, b []string) []string {
	// TODO: реализуй
	return nil
}
