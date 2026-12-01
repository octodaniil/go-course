// Упражнение 16.2 — Найди и исправь: slug для URL (решение)
//
// Исправленные баги:
//  1. обход по байтам ломал многобайтовые символы UTF-8 (кириллица, эмодзи):
//     каждый байт «не-ASCII» превращался в дефис — теперь обходим по рунам;
//  2. заглавные буквы выбрасывались — теперь приводим к нижнему регистру;
//  3. каждая «прочая» руна давала свой дефис ("a   b" → "a---b") — теперь
//     серия разделителей схлопывается в один дефис.
package slugify

import (
	"strings"
	"unicode"
)

// Slugify превращает заголовок в slug.
func Slugify(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	pendingDash := false // встретили разделитель после слова — дефис «в долг»

	for _, r := range s { // range по строке декодирует UTF-8 в руны
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			// Дефис пишем только между словами: не в начале (b.Len() > 0)
			// и не в конце (в конце долг просто не будет оплачен).
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingDash = false
			b.WriteRune(unicode.ToLower(r))
		} else {
			pendingDash = true
		}
	}
	return b.String()
}
