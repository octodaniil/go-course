// Упражнение 3.1 — FizzBuzz
//
// Классика собеседований.
//
// 1. FizzBuzz(n int) []string — для каждого числа i от 1 до n включительно:
//   - "FizzBuzz", если i делится и на 3, и на 5;
//   - "Fizz", если делится на 3;
//   - "Buzz", если делится на 5;
//   - иначе само число строкой ("7").
//
// Для n <= 0 вернуть пустой срез.
// FizzBuzz(5) == ["1" "2" "Fizz" "4" "Buzz"]
//
// 2. Count(n int) (fizz, buzz, fizzbuzz int) — сколько раз среди 1..n
// встретились "Fizz", "Buzz" и "FizzBuzz" соответственно.
// Count(15) == (4, 2, 1)
//
// Проверка: go test ./exercises/ch03/ex01_fizzbuzz
//
// Подсказка: strconv.Itoa(7) == "7".
// Подсказка: срез создаётся так: res := make([]string, 0, n), а элемент
// добавляется так: res = append(res, "Fizz") (подробно — глава 5).
// Подсказка: порядок проверок важен — какую проверку нужно сделать первой?
// Подсказка: в Go 1.22+ можно писать for i := range n { ... } — i пробегает 0..n-1.
package fizzbuzz

// FizzBuzz возвращает последовательность от 1 до n.
func FizzBuzz(n int) []string {
	// TODO: реализуй
	return nil
}

// Count считает, сколько раз среди 1..n встретились Fizz, Buzz и FizzBuzz.
func Count(n int) (fizz, buzz, fizzbuzz int) {
	// TODO: реализуй
	return 0, 0, 0
}
