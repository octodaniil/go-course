// Упражнение 9.3 — Свой io.Reader и io.Writer
//
// Часть 1. Rot13(b byte) byte — сдвигает латинскую букву на 13 позиций по кругу
// ('a'->'n', 'n'->'a', 'Z'->'M'), сохраняя регистр. Любые другие байты
// (цифры, пробелы, байты кириллицы в UTF-8) возвращаются без изменений.
//
// Часть 2. NewRot13Reader(r io.Reader) io.Reader — «декоратор»: читает из r
// и отдаёт данные, пропущенные через Rot13:
//
//	io.ReadAll(NewRot13Reader(strings.NewReader("Lbh penpxrq gur pbqr!")))
//	// "You cracked the code!"
//
// Часть 3. CountingWriter — io.Writer, который пишет всё в W и накапливает в N
// число успешно записанных байт. Если W вернул ошибку, верни её и учти
// в N только реально записанные n байт.
//
// Подсказка: контракт io.Reader — Read может вернуть n > 0 И ошибку
// одновременно (например, последние байты вместе с io.EOF). Сначала обработай
// p[:n], потом возвращай ошибку.
// Подсказка: метод Write у CountingWriter меняет поле N — какой получатель
// для этого нужен?
package rotreader

import "io"

// Rot13 применяет ROT13 к одному байту.
func Rot13(b byte) byte {
	// TODO: реализуй
	return 0
}

type rot13Reader struct {
	r io.Reader
}

// NewRot13Reader оборачивает r в ROT13-декодер.
func NewRot13Reader(r io.Reader) io.Reader {
	return rot13Reader{r: r}
}

func (rr rot13Reader) Read(p []byte) (int, error) {
	// TODO: реализуй (читай из rr.r и преобразуй прочитанное)
	return 0, io.EOF
}

// CountingWriter пишет в W и считает записанные байты в N.
type CountingWriter struct {
	W io.Writer
	N int64
}

func (cw *CountingWriter) Write(p []byte) (int, error) {
	// TODO: реализуй
	return 0, nil
}
