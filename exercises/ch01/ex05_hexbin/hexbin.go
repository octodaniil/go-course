// Упражнение 1.5 — Шестнадцатеричный и двоичный вывод
//
// Задача 1. HexBytes(s string) string — байты строки в hex через пробел,
// строчными буквами (кириллица в UTF-8 занимает 2 байта!):
//
//	HexBytes("Go") == "47 6f"
//	HexBytes("Я")  == "d0 af"
//	HexBytes("")   == ""
//
// Задача 2. Binary8(b byte) string — байт в двоичном виде, всегда 8 цифр:
//
//	Binary8(5) == "00000101"
//
// Задача 3. HexUpper(n int) string — шестнадцатеричная запись с префиксом
// "0x" (строчный x) и ЗАГЛАВНЫМИ цифрами:
//
//	HexUpper(255) == "0xFF"
//	HexUpper(0)   == "0x0"
//	HexUpper(-1)  == "-0x1"
//
// Задача 4. CodePoint(r rune) string — кодовая точка Unicode и сам символ:
//
//	CodePoint('A') == "U+0041 'A'"
//	CodePoint('Я') == "U+042F 'Я'"
//
// Проверка: go test ./exercises/ch01/ex05_hexbin
//
// Подсказка: %x и %X — hex строчными и заглавными; флаг «пробел» (% x) разделяет байты.
// Подсказка: %08b — двоичное число шириной 8, дополненное нулями.
// Подсказка: %U печатает U+XXXX, а флаг # у него добавляет сам символ.
package hexbin

// HexBytes возвращает байты строки в шестнадцатеричном виде через пробел.
func HexBytes(s string) string {
	// TODO: реализуй
	return ""
}

// Binary8 возвращает байт в двоичном виде, ровно 8 цифр.
func Binary8(b byte) string {
	// TODO: реализуй
	return ""
}

// HexUpper возвращает число в hex с префиксом 0x и заглавными цифрами.
func HexUpper(n int) string {
	// TODO: реализуй
	return ""
}

// CodePoint возвращает кодовую точку руны и саму руну в кавычках.
func CodePoint(r rune) string {
	// TODO: реализуй
	return ""
}
