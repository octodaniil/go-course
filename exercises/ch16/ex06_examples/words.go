// Упражнение 16.6 — Спецификация в Example-функциях
//
// В этом упражнении условие почти не написано словами — оно записано
// примерами в файле words_test.go. Функции вида
//
//	func ExampleTopWords() {
//		fmt.Println(TopWords("a b a", 1))
//		// Output: [a:2]
//	}
//
// — одновременно документация (go doc и pkg.go.dev показывают их рядом с
// функцией) и тест: go test запускает Example, перехватывает stdout и
// сравнивает его с комментарием // Output:. Не совпало — тест упал.
//
// Открой words_test.go, изучи все Example-функции и реализуй:
//
//   - тип WordCount{Word string; Count int} и его метод String();
//   - TopWords(text, n) — n самых частых слов текста.
//
// Всё, что нужно знать о правилах разбиения на слова, регистре, порядке
// при равных частотах и граничных значениях n, — в примерах. Если пример
// неоднозначен, запусти go test -v и смотри на diff «got / want».
//
// Подсказка: strings.FieldsFunc с функцией «не буква и не цифра»,
// strings.ToLower, map[string]int, slices.SortFunc и cmp.Compare.
//
// Кстати, в тестовом файле есть и бенчмарк. Запусти:
//
//	go test -bench . -benchmem ./exercises/ch16/ex06_examples
package examples

// WordCount — слово и число его вхождений.
type WordCount struct {
	Word  string
	Count int
}

// String форматирует WordCount для вывода.
func (wc WordCount) String() string {
	// TODO: реализуй
	return ""
}

// TopWords возвращает n самых частых слов text.
func TopWords(text string, n int) []WordCount {
	// TODO: реализуй
	return nil
}
