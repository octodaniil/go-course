// Упражнение 20.5 — Переиспользование буферов через sync.Pool (решение)
package pool

import (
	"bytes"
	"io"
	"strconv"
	"sync"
)

// maxPooledSize — буферы больше этого размера не возвращаем в пул:
// пусть их соберёт GC, а пул остаётся «стройным».
const maxPooledSize = 64 << 10

// Храним *bytes.Buffer (указатель), а не bytes.Buffer: Put(any) со значением
// не-указателем упаковывал бы структуру в интерфейс — а это аллокация.
var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// WriteReport форматирует отчёт и записывает его в w одним вызовом Write.
func WriteReport(w io.Writer, title string, lines []string) error {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset() // буфер мог остаться «грязным» от прошлого использования
	defer func() {
		if buf.Cap() <= maxPooledSize {
			bufPool.Put(buf)
		}
	}()

	buf.WriteString("== ")
	buf.WriteString(title)
	buf.WriteString(" ==\n")
	for i, line := range lines {
		// AppendInt пишет цифры прямо в свободную ёмкость буфера —
		// без промежуточной строки strconv.Itoa.
		buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(i+1), 10))
		buf.WriteString(". ")
		buf.WriteString(line)
		buf.WriteByte('\n')
	}

	_, err := w.Write(buf.Bytes())
	// Важно: после возврата буфера в пул его байты будут перезаписаны.
	// Поэтому w.Write не имеет права сохранять срез p (это требование
	// контракта io.Writer: "Write must not retain p").
	return err
}
