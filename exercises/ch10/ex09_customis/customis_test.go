package customis

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestStatusErrorMessage(t *testing.T) {
	e := &StatusError{Op: "get /users/7", Code: 404}
	if got, want := e.Error(), "get /users/7: status 404"; got != want {
		t.Errorf("Error() = %q, ожидалось %q", got, want)
	}
}

func TestStatusErrorIs(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		target error
		want   bool
	}{
		{"шаблон с тем же кодом", 404, &StatusError{Code: 404}, true},
		{"шаблон с другим кодом", 404, &StatusError{Code: 500}, false},
		{"404 — ErrNotFound", 404, ErrNotFound, true},
		{"500 — не ErrNotFound", 500, ErrNotFound, false},
		{"503 — ErrRetryable", 503, ErrRetryable, true},
		{"500 — ErrRetryable", 500, ErrRetryable, true},
		{"429 — ErrRetryable", 429, ErrRetryable, true},
		{"400 — не ErrRetryable", 400, ErrRetryable, false},
		{"404 — не ErrRetryable", 404, ErrRetryable, false},
		{"чужая ошибка", 404, io.EOF, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Оборачиваем дважды: Is должен работать через цепочку.
			err := fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", &StatusError{Op: "call", Code: tt.code}))
			if got := errors.Is(err, tt.target); got != tt.want {
				t.Errorf("errors.Is(обёрнутый StatusError{Code: %d}, %v) = %v, ожидалось %v",
					tt.code, tt.target, got, tt.want)
			}
		})
	}
}

func TestStatusErrorAs(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &StatusError{Op: "x", Code: 418})
	var se *StatusError
	if !errors.As(err, &se) || se.Code != 418 {
		t.Errorf("errors.As не нашёл *StatusError с кодом 418 (получено %v)", se)
	}
}

// fakeWriter — WriteCloser с настраиваемыми ошибками.
type fakeWriter struct {
	sb       strings.Builder
	writeErr error
	closeErr error
	closed   int
}

func (w *fakeWriter) Write(p []byte) (int, error) {
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	return w.sb.Write(p)
}

func (w *fakeWriter) Close() error {
	w.closed++
	return w.closeErr
}

func TestCopyAndClose(t *testing.T) {
	errWrite := errors.New("write failed")
	errClose := errors.New("disk full")
	tests := []struct {
		name      string
		writeErr  error
		closeErr  error
		wantN     int64
		wantIs    error  // ошибка, которую должен найти errors.Is (nil — успех)
		wantNotIs error  // ошибка, которой НЕ должно быть в результате
		wantText  string // ожидаемый текст ошибки ("" — без проверки)
	}{
		{"успех", nil, nil, 6, nil, nil, ""},
		{"ошибка Close не теряется", nil, errClose, 6, errClose, nil, "close: disk full"},
		{"ошибка записи важнее", errWrite, errClose, 0, errWrite, errClose, ""},
		{"только ошибка записи", errWrite, nil, 0, errWrite, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &fakeWriter{writeErr: tt.writeErr, closeErr: tt.closeErr}
			n, err := CopyAndClose(w, strings.NewReader("abcdef"))
			if w.closed != 1 {
				t.Errorf("Close вызван %d раз, ожидалось ровно 1", w.closed)
			}
			if n != tt.wantN {
				t.Errorf("n = %d, ожидалось %d", n, tt.wantN)
			}
			if tt.wantIs == nil {
				if err != nil {
					t.Errorf("неожиданная ошибка: %v", err)
				}
				if w.sb.String() != "abcdef" {
					t.Errorf("записано %q, ожидалось %q", w.sb.String(), "abcdef")
				}
				return
			}
			if !errors.Is(err, tt.wantIs) {
				t.Errorf("ошибка %v, ожидалось, что errors.Is найдёт %v", err, tt.wantIs)
			}
			if tt.wantNotIs != nil && errors.Is(err, tt.wantNotIs) {
				t.Errorf("ошибка %v не должна содержать %v: важнее первая ошибка", err, tt.wantNotIs)
			}
			if tt.wantText != "" && (err == nil || err.Error() != tt.wantText) {
				t.Errorf("текст ошибки %v, ожидалось %q", err, tt.wantText)
			}
		})
	}
}
