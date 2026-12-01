package buildtags

import (
	"errors"
	"testing"
)

var (
	linux   = Context{GOOS: "linux", GOARCH: "amd64", GoMinor: 23, CgoEnabled: true}
	windows = Context{GOOS: "windows", GOARCH: "arm64", GoMinor: 23}
	macTags = Context{GOOS: "darwin", GOARCH: "arm64", GoMinor: 21, Tags: []string{"integration", "debug"}}
)

const plain = "package p\n"

func TestFileNames(t *testing.T) {
	tests := []struct {
		name string
		ctx  Context
		want bool
	}{
		{"dns.go", linux, true},
		{"dns_linux.go", linux, true},
		{"dns_linux.go", windows, false},
		{"dns_windows.go", windows, true},
		{"dns_amd64.go", linux, true},
		{"dns_amd64.go", windows, false},
		{"dns_linux_amd64.go", linux, true},
		{"dns_linux_arm64.go", linux, false},
		{"dns_windows_arm64.go", windows, true},
		{"dns_linux_test.go", linux, true},
		{"dns_linux_test.go", windows, false},
		{"dns_test.go", windows, true},
		{"linux.go", windows, true},        // до первого '_' имя не анализируется
		{"linux_amd64.go", windows, false}, // ...поэтому здесь работает только _amd64
		{"process_js.go", linux, false},    // js — настоящий GOOS!
		{"parser_arm.go", linux, false},    // arm — настоящий GOARCH
		{"my_helpers.go", linux, true},     // helpers — не GOOS и не GOARCH
		{"config_unix.go", windows, true},  // unix в имени файла НЕ работает
		{"_draft.go", linux, false},        // имена на '_' и '.' игнорируются
		{".hidden.go", linux, false},
		{"README.md", linux, false},
	}
	for _, tt := range tests {
		t.Run(tt.name+"/"+tt.ctx.GOOS, func(t *testing.T) {
			got, err := Included(tt.name, plain, tt.ctx)
			if err != nil || got != tt.want {
				t.Errorf("Included(%q, %s/%s) = %v, %v; ожидалось %v, nil",
					tt.name, tt.ctx.GOOS, tt.ctx.GOARCH, got, err, tt.want)
			}
		})
	}
}

func TestGoBuild(t *testing.T) {
	tests := []struct {
		name string
		src  string
		ctx  Context
		want bool
	}{
		{"linux на linux", "//go:build linux\n\npackage p\n", linux, true},
		{"linux на windows", "//go:build linux\n\npackage p\n", windows, false},
		{"отрицание", "//go:build !windows\n\npackage p\n", windows, false},
		{"И/ИЛИ со скобками", "//go:build (linux || darwin) && arm64\n\npackage p\n", macTags, true},
		{"И/ИЛИ со скобками, не та арх.", "//go:build (linux || darwin) && arm64\n\npackage p\n", linux, false},
		{"unix на linux", "//go:build unix\n\npackage p\n", linux, true},
		{"unix на windows", "//go:build unix\n\npackage p\n", windows, false},
		{"cgo включён", "//go:build cgo\n\npackage p\n", linux, true},
		{"cgo выключен", "//go:build cgo\n\npackage p\n", windows, false},
		{"!cgo", "//go:build !cgo\n\npackage p\n", windows, true},
		{"свой тег есть", "//go:build integration\n\npackage p\n", macTags, true},
		{"свой тег отсутствует", "//go:build integration\n\npackage p\n", linux, false},
		{"ignore", "//go:build ignore\n\npackage main\n", linux, false},
		{"go1.21 при 1.23", "//go:build go1.21\n\npackage p\n", linux, true},
		{"go1.23 при 1.23", "//go:build go1.23\n\npackage p\n", linux, true},
		{"go1.24 при 1.23", "//go:build go1.24\n\npackage p\n", linux, false},
		{"!go1.24 при 1.23", "//go:build !go1.24\n\npackage p\n", linux, true},
		{"gc", "//go:build gc\n\npackage p\n", linux, true},
		{"после комментариев и пустых строк",
			"// Copyright 2026.\n\n// Ещё комментарий.\n//go:build windows\n\n// Package p — пример.\npackage p\n", linux, false},
		{"без пустой строки — это не ограничение",
			"//go:build windows\npackage p\n", linux, true},
		{"после package — не ограничение",
			"package p\n\n//go:build windows\n", linux, true},
		{"в теле файла — не ограничение",
			"package p\n\nfunc f() {}\n\n//go:build windows\n", linux, true},
		{"// go:build с пробелом — просто комментарий",
			"// go:build windows\n\npackage p\n", linux, true},
		{"второй свой тег",
			"//go:build debug\n\npackage p\n", macTags, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Included("file.go", tt.src, tt.ctx)
			if err != nil || got != tt.want {
				t.Errorf("Included(file.go, %q, %s/%s) = %v, %v; ожидалось %v, nil",
					tt.src, tt.ctx.GOOS, tt.ctx.GOARCH, got, err, tt.want)
			}
		})
	}
}

func TestSuffixAndConstraint(t *testing.T) {
	// Оба условия должны выполняться: суффикс И //go:build.
	src := "//go:build cgo\n\npackage p\n"
	if got, _ := Included("net_linux.go", src, linux); !got {
		t.Errorf("net_linux.go с cgo на linux+cgo: false, ожидалось true")
	}
	if got, _ := Included("net_linux.go", src, Context{GOOS: "linux", GOARCH: "amd64", GoMinor: 23}); got {
		t.Errorf("net_linux.go с //go:build cgo при CgoEnabled=false: true, ожидалось false")
	}
	if got, _ := Included("net_windows.go", src, linux); got {
		t.Errorf("net_windows.go на linux: true, ожидалось false")
	}
}

func TestErrors(t *testing.T) {
	two := "//go:build linux\n//go:build amd64\n\npackage p\n"
	if _, err := Included("f.go", two, linux); !errors.Is(err, ErrMultipleGoBuild) {
		t.Errorf("две строки //go:build: ошибка %v, ожидалась ErrMultipleGoBuild", err)
	}
	bad := "//go:build linux &&\n\npackage p\n"
	if _, err := Included("f.go", bad, linux); err == nil {
		t.Errorf("синтаксическая ошибка в //go:build: ошибка nil, ожидалась ошибка разбора")
	}
}
