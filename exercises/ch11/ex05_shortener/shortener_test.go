package shortener

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
)

func TestCodec(t *testing.T) {
	tests := []struct {
		id   uint64
		code string
	}{
		{0, "0"}, {9, "9"}, {10, "a"}, {35, "z"}, {36, "A"}, {61, "Z"},
		{62, "10"}, {3843, "ZZ"}, {100000, "q0U"}, {math.MaxUint64, "lYGhA16ahyf"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.id), func(t *testing.T) {
			if got := CodeFor(tt.id); got != tt.code {
				t.Errorf("CodeFor(%d) = %q, ожидалось %q", tt.id, got, tt.code)
			}
			got, err := IDFor(tt.code)
			if err != nil || got != tt.id {
				t.Errorf("IDFor(%q) = (%d, %v), ожидалось (%d, nil)", tt.code, got, err, tt.id)
			}
		})
	}
	for _, bad := range []string{"", "a-b", "привет", "lYGhA16ahyg", "zzzzzzzzzzzz"} {
		if _, err := IDFor(bad); err == nil {
			t.Errorf("IDFor(%q): ожидалась ошибка", bad)
		}
	}
}

func TestShortenResolve(t *testing.T) {
	s := New()
	if s == nil {
		t.Fatal("New вернул nil")
	}
	c1, err := s.Shorten("https://go.dev")
	if err != nil || c1 != CodeFor(FirstID) {
		t.Errorf("первый код = (%q, %v), ожидалось (%q, nil)", c1, err, CodeFor(FirstID))
	}
	c2, _ := s.Shorten("https://pkg.go.dev")
	if c2 != CodeFor(FirstID+1) {
		t.Errorf("второй код = %q, ожидалось %q", c2, CodeFor(FirstID+1))
	}
	again, _ := s.Shorten("https://go.dev")
	if again != c1 {
		t.Errorf("повторный Shorten того же URL = %q, ожидалось %q", again, c1)
	}
	if s.Len() != 2 {
		t.Errorf("Len() = %d, ожидалось 2", s.Len())
	}
	for code, want := range map[string]string{c1: "https://go.dev", c2: "https://pkg.go.dev"} {
		if got, err := s.Resolve(code); got != want || err != nil {
			t.Errorf("Resolve(%q) = (%q, %v), ожидалось (%q, nil)", code, got, err, want)
		}
	}
	if _, err := s.Shorten(""); !errors.Is(err, ErrEmptyURL) {
		t.Errorf(`Shorten("") = %v, ожидалось ErrEmptyURL`, err)
	}
}

func TestResolveErrors(t *testing.T) {
	s := New()
	s.Shorten("https://example.com")
	for _, code := range []string{"zzz", "", "!!", "q0V"} {
		t.Run(code, func(t *testing.T) {
			url, err := s.Resolve(code)
			if !errors.Is(err, ErrNotFound) || url != "" {
				t.Errorf("Resolve(%q) = (%q, %v), ожидалось (\"\", ErrNotFound)", code, url, err)
			}
		})
	}
}

func TestConcurrentShorten(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	codes := make([]string, 100)
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], _ = s.Shorten(fmt.Sprintf("https://example.com/%d", i%50))
		}()
	}
	wg.Wait()
	if s.Len() != 50 {
		t.Errorf("Len() = %d, ожидалось 50 уникальных URL", s.Len())
	}
	for i := range 50 {
		if codes[i] != codes[i+50] {
			t.Errorf("один URL получил разные коды: %q и %q", codes[i], codes[i+50])
		}
	}
}
