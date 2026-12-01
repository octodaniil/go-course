package pool

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

// sliceWriter пишет в заранее выделенный буфер и не аллоцирует сам.
type sliceWriter struct{ buf []byte }

func (w *sliceWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	return len(p), nil
}

// countingWriter запоминает, сколько раз был вызван Write.
type countingWriter struct {
	calls int
	sb    strings.Builder
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.calls++
	return w.sb.Write(p)
}

type failingWriter struct{}

var errDiskFull = errors.New("disk full")

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

func TestWriteReport(t *testing.T) {
	tests := []struct {
		name  string
		title string
		lines []string
		want  string
	}{
		{"без строк", "Пусто", nil, "== Пусто ==\n"},
		{"одна строка", "Итоги", []string{"всё хорошо"}, "== Итоги ==\n1. всё хорошо\n"},
		{"несколько", "TODO", []string{"a", "b", "c"}, "== TODO ==\n1. a\n2. b\n3. c\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &countingWriter{}
			if err := WriteReport(w, tt.title, tt.lines); err != nil {
				t.Fatalf("WriteReport вернула ошибку %v", err)
			}
			if got := w.sb.String(); got != tt.want {
				t.Errorf("WriteReport записала %q, ожидалось %q", got, tt.want)
			}
			if w.calls != 1 {
				t.Errorf("WriteReport должна вызывать w.Write ровно один раз, вызвано %d", w.calls)
			}
		})
	}
}

func TestWriteReportTwoDigits(t *testing.T) {
	lines := make([]string, 12)
	for i := range lines {
		lines[i] = "x"
	}
	w := &countingWriter{}
	if err := WriteReport(w, "T", lines); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.sb.String(), "\n12. x\n") {
		t.Errorf("ожидалась строка \"12. x\", получено %q", w.sb.String())
	}
}

func TestWriteReportReusesCleanBuffer(t *testing.T) {
	// Если буфер из пула не сбрасывается, второй отчёт «унаследует» первый.
	for range 5 {
		w := &countingWriter{}
		if err := WriteReport(w, "A", []string{"x"}); err != nil {
			t.Fatal(err)
		}
		if got := w.sb.String(); got != "== A ==\n1. x\n" {
			t.Fatalf("повторный вызов записал %q — буфер из пула не сброшен?", got)
		}
	}
}

func TestWriteReportError(t *testing.T) {
	if err := WriteReport(failingWriter{}, "A", []string{"x"}); !errors.Is(err, errDiskFull) {
		t.Errorf("WriteReport должна вернуть ошибку writer'а, получено %v", err)
	}
}

func TestWriteReportConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for i := range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			title := strings.Repeat("t", i%5+1)
			w := &countingWriter{}
			_ = WriteReport(w, title, []string{"a", "b"})
			want := "== " + title + " ==\n1. a\n2. b\n"
			if w.sb.String() != want {
				errs <- w.sb.String()
			}
		}()
	}
	wg.Wait()
	close(errs)
	for got := range errs {
		t.Errorf("конкурентный вызов записал неверные данные: %q", got)
	}
}

func TestWriteReportAllocs(t *testing.T) {
	lines := []string{"первая строка отчёта", "вторая строка отчёта", "третья строка отчёта"}
	w := &sliceWriter{buf: make([]byte, 0, 4096)}
	if err := WriteReport(w, "Отчёт", lines); err != nil || len(w.buf) == 0 {
		t.Fatalf("WriteReport работает неверно: %v, записано %d байт", err, len(w.buf))
	}
	if raceEnabled {
		// Под детектором гонок sync.Pool намеренно выбрасывает часть объектов
		// (чтобы ловить код, который полагается на их сохранность), поэтому
		// число аллокаций здесь не показательно. Запускай этот тест без -race.
		t.Skip("подсчёт аллокаций с sync.Pool не имеет смысла под -race")
	}
	allocs := testing.AllocsPerRun(200, func() {
		w.buf = w.buf[:0]
		_ = WriteReport(w, "Отчёт", lines)
	})
	if allocs > 0 {
		t.Errorf("WriteReport: %.0f аллокаций на вызов, ожидалось 0 (переиспользуй буфер через sync.Pool)", allocs)
	}
}
