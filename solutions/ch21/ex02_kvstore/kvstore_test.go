package kvstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func openStore(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%q): неожиданная ошибка %v", path, err)
	}
	if s == nil {
		t.Fatal("Open вернула nil без ошибки")
	}
	return s
}

func closeStore(t *testing.T, s *Store) {
	t.Helper()
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func mustSet(t *testing.T, s *Store, k, v string) {
	t.Helper()
	if err := s.Set(k, v); err != nil {
		t.Fatalf("Set(%q, %q): %v", k, v, err)
	}
}

func expect(t *testing.T, s *Store, k, want string) {
	t.Helper()
	got, ok := s.Get(k)
	if !ok || got != want {
		t.Errorf("Get(%q) = %q, %v; ожидалось %q, true", k, got, ok, want)
	}
}

func expectMissing(t *testing.T, s *Store, k string) {
	t.Helper()
	if got, ok := s.Get(k); ok {
		t.Errorf("Get(%q) = %q, true; ключа быть не должно", k, got)
	}
}

// Этап 1: формат записи.

func TestRecordRoundTrip(t *testing.T) {
	recs := []record{
		{Op: opSet, Key: "k", Value: "v"},
		{Op: opSet, Key: "многострочное", Value: "строка 1\nстрока 2\t\"кавычки\""},
		{Op: opSet, Key: "", Value: ""},
		{Op: opDelete, Key: "k"},
	}
	for _, r := range recs {
		line, err := encodeRecord(r)
		if err != nil {
			t.Fatalf("encodeRecord(%+v): %v", r, err)
		}
		if len(line) == 0 || line[len(line)-1] != '\n' {
			t.Fatalf("encodeRecord должна возвращать одну строку с '\\n' в конце, получено %q", line)
		}
		if slices.Contains(line[:len(line)-1], '\n') {
			t.Fatalf("закодированная запись содержит перевод строки внутри: %q", line)
		}
		got, err := decodeRecord(line)
		if err != nil {
			t.Fatalf("decodeRecord(%q): %v", line, err)
		}
		if got != r {
			t.Errorf("decode(encode(%+v)) = %+v", r, got)
		}
	}
	for _, bad := range []string{"мусор\n", `{"op":"upsert","key":"k"}` + "\n", "{}\n"} {
		if _, err := decodeRecord([]byte(bad)); err == nil {
			t.Errorf("decodeRecord(%q) должна вернуть ошибку", bad)
		}
	}
}

// Этап 2: операции в памяти + запись в лог.

func TestSetGetDelete(t *testing.T) {
	s := openStore(t, filepath.Join(t.TempDir(), "db.log"))
	defer closeStore(t, s)

	expectMissing(t, s, "a")
	mustSet(t, s, "a", "1")
	mustSet(t, s, "b", "2")
	mustSet(t, s, "a", "10")
	expect(t, s, "a", "10")
	expect(t, s, "b", "2")
	if s.Len() != 2 {
		t.Errorf("Len() = %d, ожидалось 2", s.Len())
	}
	if err := s.Delete("b"); err != nil {
		t.Fatalf("Delete(b): %v", err)
	}
	expectMissing(t, s, "b")
	if err := s.Delete("b"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete отсутствующего ключа = %v, ожидалась ErrNotFound", err)
	}
	mustSet(t, s, "c", "3")
	if got := s.Keys(); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("Keys() = %v, ожидалось [a c] (отсортировано)", got)
	}
}

// Этап 3: персистентность и восстановление.

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.log")
	s := openStore(t, path)
	mustSet(t, s, "name", "Гофер")
	mustSet(t, s, "lang", "Go")
	mustSet(t, s, "lang", "Go 1.23")
	mustSet(t, s, "tmp", "x")
	mustSet(t, s, "multi", "a\nb\n")
	if err := s.Delete("tmp"); err != nil {
		t.Fatal(err)
	}
	closeStore(t, s)

	s2 := openStore(t, path)
	defer closeStore(t, s2)
	expect(t, s2, "name", "Гофер")
	expect(t, s2, "lang", "Go 1.23")
	expect(t, s2, "multi", "a\nb\n")
	expectMissing(t, s2, "tmp")
	if s2.Len() != 3 {
		t.Errorf("после восстановления Len() = %d, ожидалось 3", s2.Len())
	}
}

func TestClosed(t *testing.T) {
	s := openStore(t, filepath.Join(t.TempDir(), "db.log"))
	closeStore(t, s)
	if err := s.Set("a", "b"); !errors.Is(err, ErrClosed) {
		t.Errorf("Set после Close = %v, ожидалась ErrClosed", err)
	}
	if err := s.Close(); !errors.Is(err, ErrClosed) {
		t.Errorf("повторный Close = %v, ожидалась ErrClosed", err)
	}
}

func TestTruncatedTailIsRecovered(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.log")
	s := openStore(t, path)
	mustSet(t, s, "a", "1")
	closeStore(t, s)

	// Имитируем падение процесса посреди записи: последняя строка обрезана.
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"op":"set","key":"x","val`); err != nil {
		t.Fatal(err)
	}
	f.Close()

	s2 := openStore(t, path)
	expect(t, s2, "a", "1")
	expectMissing(t, s2, "x")
	mustSet(t, s2, "b", "2") // новая запись не должна «приклеиться» к мусору
	closeStore(t, s2)

	s3 := openStore(t, path)
	defer closeStore(t, s3)
	expect(t, s3, "a", "1")
	expect(t, s3, "b", "2")
}

func TestCorruptMiddleLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.log")
	content := `{"op":"set","key":"a","value":"1"}` + "\n" + "!!!мусор!!!\n" + `{"op":"set","key":"b","value":"2"}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err == nil {
		if s != nil {
			s.Close()
		}
		t.Fatal("Open файла с повреждённой строкой в середине должна вернуть ошибку")
	}
	if !errors.Is(err, ErrCorrupt) {
		t.Errorf("ошибка %v должна оборачивать ErrCorrupt", err)
	}
}

// Этап 4: компактификация.

func TestCompact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.log")
	s := openStore(t, path)
	for i := range 200 {
		mustSet(t, s, "counter", fmt.Sprint(i))
	}
	mustSet(t, s, "keep", "me")
	mustSet(t, s, "gone", "soon")
	if err := s.Delete("gone"); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Compact(); err != nil {
		t.Fatalf("Compact: %v", err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() >= before.Size()/10 {
		t.Errorf("после Compact размер файла %d байт (было %d) — ожидалось сильное уменьшение", after.Size(), before.Size())
	}
	expect(t, s, "counter", "199")
	mustSet(t, s, "after", "compact") // хранилище продолжает работать
	closeStore(t, s)

	s2 := openStore(t, path)
	defer closeStore(t, s2)
	expect(t, s2, "counter", "199")
	expect(t, s2, "keep", "me")
	expect(t, s2, "after", "compact")
	expectMissing(t, s2, "gone")
	if s2.Len() != 3 {
		t.Errorf("Len() = %d, ожидалось 3", s2.Len())
	}
	if _, err := os.Stat(path + ".tmp"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("временный файл %s.tmp не должен оставаться после Compact", path)
	}
}

func TestConcurrentWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.log")
	s := openStore(t, path)
	var wg sync.WaitGroup
	for g := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 30 {
				_ = s.Set(fmt.Sprintf("g%d-k%d", g, i), "v")
				_, _ = s.Get("g0-k0")
			}
		}()
	}
	wg.Wait()
	closeStore(t, s)

	s2 := openStore(t, path)
	defer closeStore(t, s2)
	if s2.Len() != 300 {
		t.Errorf("после конкурентной записи и перезапуска Len() = %d, ожидалось 300", s2.Len())
	}
}
