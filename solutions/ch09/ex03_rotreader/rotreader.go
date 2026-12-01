// Упражнение 9.3 — Свой io.Reader и io.Writer (эталонное решение)
package rotreader

import "io"

// Rot13 сдвигает латинскую букву на 13 позиций по кругу. Остальные байты
// (цифры, пунктуация, байты UTF-8 кириллицы — все они >= 0x80) не меняются.
func Rot13(b byte) byte {
	switch {
	case b >= 'a' && b <= 'z':
		return 'a' + (b-'a'+13)%26
	case b >= 'A' && b <= 'Z':
		return 'A' + (b-'A'+13)%26
	default:
		return b
	}
}

// rot13Reader — декоратор: оборачивает любой io.Reader и преобразует байты
// «на лету». Он ничего не знает об источнике: файл, сеть, строка — всё равно.
type rot13Reader struct {
	r io.Reader
}

// NewRot13Reader возвращает интерфейс io.Reader: пользователю не нужно знать
// о конкретном типе, а мы можем менять реализацию, не ломая API.
func NewRot13Reader(r io.Reader) io.Reader {
	return rot13Reader{r: r}
}

func (rr rot13Reader) Read(p []byte) (int, error) {
	n, err := rr.r.Read(p)
	// Контракт io.Reader: даже если err != nil, первые n байт валидны
	// и их нужно обработать. Поэтому преобразуем p[:n] до проверки ошибки.
	for i := range p[:n] {
		p[i] = Rot13(p[i])
	}
	return n, err
}

// CountingWriter — io.Writer, который передаёт данные дальше в W и считает,
// сколько байт было успешно записано.
type CountingWriter struct {
	W io.Writer
	N int64
}

// Write — указатель в получателе обязателен: метод изменяет поле N.
// Поэтому io.Writer реализует *CountingWriter, а не CountingWriter.
func (cw *CountingWriter) Write(p []byte) (int, error) {
	n, err := cw.W.Write(p)
	cw.N += int64(n) // считаем только реально записанное, даже при ошибке
	return n, err
}

var _ io.Writer = (*CountingWriter)(nil)
