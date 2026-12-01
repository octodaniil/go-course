package frames

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestWriteFrameBytes(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
		want    []byte
	}{
		{"abc", []byte("abc"), []byte{0, 0, 0, 3, 'a', 'b', 'c'}},
		{"пусто", nil, []byte{0, 0, 0, 0}},
		{"300 байт", bytes.Repeat([]byte{7}, 300), append([]byte{0, 0, 1, 44}, bytes.Repeat([]byte{7}, 300)...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := WriteFrame(&buf, tt.payload); err != nil {
				t.Fatalf("WriteFrame: неожиданная ошибка %v", err)
			}
			if !bytes.Equal(buf.Bytes(), tt.want) {
				t.Errorf("WriteFrame(%d байт) записал % x, ожидалось % x", len(tt.payload), buf.Bytes(), tt.want)
			}
		})
	}
}

func TestWriteFrameTooLarge(t *testing.T) {
	var buf bytes.Buffer
	err := WriteFrame(&buf, make([]byte, MaxFrameSize+1))
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("WriteFrame(MaxFrameSize+1): ошибка %v, ожидалась ErrTooLarge", err)
	}
	if buf.Len() != 0 {
		t.Errorf("WriteFrame при ошибке записал %d байт, ожидалось 0", buf.Len())
	}
	buf.Reset()
	if err := WriteFrame(&buf, make([]byte, MaxFrameSize)); err != nil {
		t.Errorf("WriteFrame(MaxFrameSize): неожиданная ошибка %v", err)
	}
	if buf.Len() != MaxFrameSize+4 {
		t.Errorf("WriteFrame(MaxFrameSize) записал %d байт, ожидалось %d", buf.Len(), MaxFrameSize+4)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("диск переполнен") }

func TestWriteFrameWriteError(t *testing.T) {
	if err := WriteFrame(failWriter{}, []byte("x")); err == nil {
		t.Error("WriteFrame в сломанный Writer: ожидалась ошибка, получено nil")
	}
}

func encode(t *testing.T, msgs ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	for _, m := range msgs {
		if err := WriteFrame(&buf, []byte(m)); err != nil {
			t.Fatalf("WriteFrame(%q): %v", m, err)
		}
	}
	return buf.Bytes()
}

func TestRoundTrip(t *testing.T) {
	msgs := []string{"привет", "", "мир", "\x00\xff бинарные данные"}
	data := encode(t, msgs...)
	readers := map[string]func() io.Reader{
		"обычный":    func() io.Reader { return bytes.NewReader(data) },
		"по байту":   func() io.Reader { return iotest.OneByteReader(bytes.NewReader(data)) },
		"половинами": func() io.Reader { return iotest.HalfReader(bytes.NewReader(data)) },
		"данные+EOF": func() io.Reader { return iotest.DataErrReader(bytes.NewReader(data)) },
	}
	for name, mk := range readers {
		t.Run(name, func(t *testing.T) {
			got, err := ReadAll(mk(), 1024)
			if err != nil {
				t.Fatalf("ReadAll: неожиданная ошибка %v", err)
			}
			if len(got) != len(msgs) {
				t.Fatalf("ReadAll вернул %d рамок, ожидалось %d", len(got), len(msgs))
			}
			for i := range msgs {
				if string(got[i]) != msgs[i] {
					t.Errorf("рамка %d = %q, ожидалось %q", i, got[i], msgs[i])
				}
			}
		})
	}
}

func TestReadFrameEOF(t *testing.T) {
	_, err := ReadFrame(strings.NewReader(""), 10)
	if err != io.EOF {
		t.Errorf("ReadFrame(пустой поток): ошибка %v, ожидался ровно io.EOF", err)
	}
	all, err := ReadAll(strings.NewReader(""), 10)
	if err != nil || len(all) != 0 {
		t.Errorf("ReadAll(пустой поток) = %d рамок, %v; ожидалось 0, nil", len(all), err)
	}
}

func TestReadFrameEmpty(t *testing.T) {
	got, err := ReadFrame(bytes.NewReader([]byte{0, 0, 0, 0, 0, 0, 0, 1, 'z'}), 10)
	if err != nil || len(got) != 0 {
		t.Errorf("ReadFrame(рамка нулевой длины) = %q, %v; ожидалось пусто, nil", got, err)
	}
}

func TestReadFrameTruncated(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"обрыв в заголовке", []byte{0, 0}},
		{"обрыв в данных", []byte{0, 0, 0, 5, 'a', 'b'}},
		{"заголовок без данных", []byte{0, 0, 0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadFrame(iotest.OneByteReader(bytes.NewReader(tt.data)), 100)
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Errorf("ReadFrame(% x): ошибка %v, ожидалась io.ErrUnexpectedEOF", tt.data, err)
			}
		})
	}
}

func TestReadFrameTooLarge(t *testing.T) {
	// Заголовок обещает 4 ГБ, а данных нет: правильное решение откажет
	// по заголовку, не пытаясь ни выделять память, ни читать данные.
	_, err := ReadFrame(bytes.NewReader([]byte{0xFF, 0xFF, 0xFF, 0xFF}), 1024)
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("ReadFrame(длина 0xFFFFFFFF, max 1024): ошибка %v, ожидалась ErrTooLarge", err)
	}
	_, err = ReadFrame(bytes.NewReader([]byte{0, 0, 0, 11}), 10)
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("ReadFrame(длина 11, max 10): ошибка %v, ожидалась ErrTooLarge", err)
	}
	got, err := ReadFrame(bytes.NewReader(append([]byte{0, 0, 0, 10}, "0123456789"...)), 10)
	if err != nil || string(got) != "0123456789" {
		t.Errorf("ReadFrame(длина 10, max 10) = %q, %v; ожидалось \"0123456789\", nil", got, err)
	}
}

func TestReadFrameReadError(t *testing.T) {
	boom := errors.New("соединение сброшено")
	r := io.MultiReader(bytes.NewReader([]byte{0, 0, 0, 3, 'a'}), iotest.ErrReader(boom))
	_, err := ReadFrame(r, 10)
	if !errors.Is(err, boom) {
		t.Errorf("ReadFrame: ошибка %v, ожидалась исходная ошибка чтения %v", err, boom)
	}
}

func TestReadAllPartial(t *testing.T) {
	data := append(encode(t, "раз", "два"), 0, 0, 0, 9, 'x')
	got, err := ReadAll(bytes.NewReader(data), 100)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("ReadAll(оборванная третья рамка): ошибка %v, ожидалась io.ErrUnexpectedEOF", err)
	}
	if len(got) != 2 || string(got[0]) != "раз" || string(got[1]) != "два" {
		t.Errorf("ReadAll должен вернуть 2 уже прочитанные рамки, получено %q", got)
	}
}
