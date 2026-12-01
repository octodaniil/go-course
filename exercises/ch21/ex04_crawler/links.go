package crawler

import "net/url"

// Этап 1. ExtractLinks находит в HTML все ссылки из атрибутов href
// (в двойных или одинарных кавычках, имя атрибута — в любом регистре),
// превращает их в абсолютные относительно base и возвращает:
//   - только схемы http и https (mailto:, javascript: и т.п. — отбросить);
//   - без фрагмента (#...): "/a#x" и "/a" — одна и та же страница;
//   - без дубликатов, в порядке первого появления.
//
// Пример: base = http://h.test/dir/page.html
//
//	href="/abs"   → http://h.test/abs
//	href="rel"    → http://h.test/dir/rel
//	href="../up"  → http://h.test/up
//	href="#top"   → http://h.test/dir/page.html
//
// Настоящий краулер разбирал бы HTML парсером (golang.org/x/net/html),
// но для учебного проекта хватит регулярного выражения.
//
// Подсказка: regexp.MustCompile(`(?i)href\s*=\s*["']([^"']*)["']`) —
// компилируй один раз в переменную пакета, а не при каждом вызове.
// Подсказка: base.Parse(href) разрешает относительную ссылку; u.Fragment = "".

// ExtractLinks возвращает абсолютные http(s)-ссылки из HTML.
func ExtractLinks(base *url.URL, body string) []string {
	// TODO: реализуй
	return nil
}
