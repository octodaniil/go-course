package flags

import "testing"

func TestConstants(t *testing.T) {
	if Exec != 1 || Write != 2 || Read != 4 {
		t.Fatalf("константы испорчены: Exec=%d Write=%d Read=%d, ожидалось 1 2 4", Exec, Write, Read)
	}
}

func TestSetClearToggle(t *testing.T) {
	tests := []struct {
		name string
		got  Perm
		want Perm
	}{
		{"Set(0, Read)", Set(0, Read), Read},
		{"Set(Read, Write)", Set(Read, Write), Read | Write},
		{"Set(Read, Read)", Set(Read, Read), Read},
		{"Set(0, Read|Exec)", Set(0, Read|Exec), 5},
		{"Clear(Read|Write, Write)", Clear(Read|Write, Write), Read},
		{"Clear(Read, Write)", Clear(Read, Write), Read},
		{"Clear(7, Read|Exec)", Clear(7, Read|Exec), Write},
		{"Toggle(Read, Write)", Toggle(Read, Write), Read | Write},
		{"Toggle(Read|Write, Write)", Toggle(Read|Write, Write), Read},
		{"Toggle(Read, Read|Exec)", Toggle(Read, Read|Exec), Exec},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %03b, ожидалось %03b", tt.name, tt.got, tt.want)
		}
	}
}

func TestHas(t *testing.T) {
	tests := []struct {
		p, f Perm
		want bool
	}{
		{Read | Write, Read, true},
		{Read | Write, Exec, false},
		{Read | Write, Read | Write, true},
		{Read, Read | Write, false},
		{7, 7, true},
		{0, Read, false},
	}
	for _, tt := range tests {
		if got := Has(tt.p, tt.f); got != tt.want {
			t.Errorf("Has(%03b, %03b) = %v, ожидалось %v", tt.p, tt.f, got, tt.want)
		}
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		p    Perm
		want string
	}{
		{0, "---"},
		{Read, "r--"},
		{Read | Exec, "r-x"},
		{Write, "-w-"},
		{Read | Write | Exec, "rwx"},
	}
	for _, tt := range tests {
		if got := Format(tt.p); got != tt.want {
			t.Errorf("Format(%03b) = %q, ожидалось %q", tt.p, got, tt.want)
		}
	}
}

func TestMode(t *testing.T) {
	tests := []struct {
		owner, group, other Perm
		want                uint16
		wantStr             string
	}{
		{Read | Write | Exec, Read | Exec, Read, 0o754, "rwxr-xr--"},
		{Read | Write, Read, Read, 0o644, "rw-r--r--"},
		{0, 0, 0, 0, "---------"},
		{7, 7, 7, 0o777, "rwxrwxrwx"},
	}
	for _, tt := range tests {
		m := Mode(tt.owner, tt.group, tt.other)
		if m != tt.want {
			t.Errorf("Mode(%03b, %03b, %03b) = %#o, ожидалось %#o", tt.owner, tt.group, tt.other, m, tt.want)
		}
		if got := FormatMode(tt.want); got != tt.wantStr {
			t.Errorf("FormatMode(%#o) = %q, ожидалось %q", tt.want, got, tt.wantStr)
		}
	}
}
