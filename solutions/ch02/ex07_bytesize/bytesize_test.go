package bytesize

import (
	"math"
	"testing"
)

func TestConstants(t *testing.T) {
	tests := []struct {
		name string
		got  uint64
		want uint64
	}{
		{"KiB", KiB, 1 << 10},
		{"MiB", MiB, 1 << 20},
		{"GiB", GiB, 1 << 30},
		{"TiB", TiB, 1 << 40},
		{"PiB", PiB, 1 << 50},
		{"EiB", EiB, 1 << 60},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %d, ожидалось %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		in   uint64
		want string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{1023, "1023 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{10 * 1024, "10.0 KiB"},
		{1 << 20, "1.0 MiB"},
		{5*(1<<30) + 1<<29, "5.5 GiB"},
		{3 << 40, "3.0 TiB"},
		{1 << 50, "1.0 PiB"},
		{1 << 60, "1.0 EiB"},
		{math.MaxUint64, "16.0 EiB"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := Format(tt.in); got != tt.want {
				t.Errorf("Format(%d) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestUnitSize(t *testing.T) {
	tests := []struct {
		in     string
		want   uint64
		wantOK bool
	}{
		{"B", 1, true},
		{"KiB", 1024, true},
		{"MiB", 1 << 20, true},
		{"GiB", 1 << 30, true},
		{"TiB", 1 << 40, true},
		{"PiB", 1 << 50, true},
		{"EiB", 1 << 60, true},
		{"kib", 0, false},
		{"KB", 0, false},
		{"", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := UnitSize(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("UnitSize(%q) = (%d, %v), ожидалось (%d, %v)", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
