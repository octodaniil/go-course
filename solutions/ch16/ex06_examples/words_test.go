package examples

import (
	"fmt"
	"strings"
	"testing"
)

func ExampleWordCount_String() {
	wc := WordCount{Word: "go", Count: 3}
	fmt.Println(wc)
	fmt.Println(wc.String() == "go:3")
	// Output:
	// go:3
	// true
}

func ExampleTopWords() {
	text := "the cat and the hat and the bat"
	fmt.Println(TopWords(text, 2))
	// Output: [the:3 and:2]
}

func ExampleTopWords_caseAndPunctuation() {
	// Регистр не важен, знаки препинания — разделители, цифры — часть слова.
	text := "Go, go, GO! Go1 is not go2... GO?"
	for _, wc := range TopWords(text, 10) {
		fmt.Println(wc.Word, wc.Count)
	}
	// Output:
	// go 4
	// go1 1
	// go2 1
	// is 1
	// not 1
}

func ExampleTopWords_ties() {
	// При равной частоте слова идут в алфавитном порядке.
	fmt.Println(TopWords("b c a c b a d", 3))
	// Output: [a:2 b:2 c:2]
}

func ExampleTopWords_unicode() {
	fmt.Println(TopWords("Мама мыла раму, мама — молодец!", 1))
	// Output: [мама:2]
}

func ExampleTopWords_limits() {
	fmt.Println(TopWords("x y", 10)) // n больше числа слов — все слова
	fmt.Println(TopWords("x y", 0))  // n <= 0 — пустой результат
	fmt.Println(TopWords("", 5))     // нет слов — пустой результат
	fmt.Println(len(TopWords("", 5)) == 0)
	// Output:
	// [x:1 y:1]
	// []
	// []
	// true
}

// TestTopWordsDoesNotPanic — обычный тест рядом с примерами.
func TestTopWordsDoesNotPanic(t *testing.T) {
	for _, n := range []int{-1, 0, 1, 100} {
		_ = TopWords("a b c", n)
	}
}

func BenchmarkTopWords(b *testing.B) {
	text := strings.Repeat("the quick brown fox jumps over the lazy dog ", 1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		TopWords(text, 5)
	}
}
