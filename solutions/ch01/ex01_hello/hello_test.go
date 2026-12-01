package hello

import "testing"

func TestGreeting(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"обычное имя", "Гофер", "Привет, Гофер!"},
		{"латиница", "Rob", "Привет, Rob!"},
		{"пустое имя", "", "Привет, мир!"},
		{"имя с пробелом", "Анна Мария", "Привет, Анна Мария!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Greeting(tt.in); got != tt.want {
				t.Errorf("Greeting(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestVersionLine(t *testing.T) {
	tests := []struct {
		major, minor int
		want         string
	}{
		{1, 23, "Go 1.23"},
		{1, 0, "Go 1.0"},
		{2, 5, "Go 2.5"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := VersionLine(tt.major, tt.minor); got != tt.want {
				t.Errorf("VersionLine(%d, %d) = %q, ожидалось %q", tt.major, tt.minor, got, tt.want)
			}
		})
	}
}
