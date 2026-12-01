// Упражнение 22.3 — Какие файлы войдут в сборку (решение)
package buildtags

import (
	"errors"
	"fmt"
	"go/build/constraint"
	"strconv"
	"strings"
)

// Context — параметры сборки, от которых зависит состав пакета.
type Context struct {
	GOOS       string   // "linux", "windows", ...
	GOARCH     string   // "amd64", "arm64", ...
	GoMinor    int      // версия Go: 23 для Go 1.23 — истинны теги go1.1 ... go1.23
	CgoEnabled bool     // тег "cgo"
	Tags       []string // пользовательские теги (-tags=integration,debug)
}

// ErrMultipleGoBuild — в заголовке файла больше одной строки //go:build.
var ErrMultipleGoBuild = errors.New("несколько строк //go:build")

// Известные значения GOOS и GOARCH (подмножество `go tool dist list`).
var knownOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true,
	"illumos": true, "ios": true, "js": true, "linux": true, "netbsd": true,
	"openbsd": true, "plan9": true, "solaris": true, "wasip1": true, "windows": true,
}

var knownArch = map[string]bool{
	"386": true, "amd64": true, "arm": true, "arm64": true, "loong64": true,
	"mips": true, "mips64": true, "mips64le": true, "mipsle": true, "ppc64": true,
	"ppc64le": true, "riscv64": true, "s390x": true, "wasm": true,
}

// unixOS — системы, для которых истинен тег "unix" (Go 1.19).
var unixOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true,
	"illumos": true, "ios": true, "linux": true, "netbsd": true, "openbsd": true,
	"solaris": true,
}

// Included сообщает, войдёт ли файл name с содержимым src в сборку.
func Included(name, src string, ctx Context) (bool, error) {
	if !strings.HasSuffix(name, ".go") || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
		return false, nil
	}
	if !goodOSArchFile(name, ctx) {
		return false, nil
	}
	expr, err := findGoBuild(src)
	if err != nil {
		return false, err
	}
	if expr == nil {
		return true, nil // ограничения нет — файл входит всегда
	}
	return expr.Eval(func(tag string) bool { return matchTag(tag, ctx) }), nil
}

// goodOSArchFile повторяет логику go/build: смотрим на части имени после
// первого '_', отбросив суффикс _test.
func goodOSArchFile(name string, ctx Context) bool {
	name = strings.TrimSuffix(name, ".go")
	i := strings.Index(name, "_")
	if i < 0 {
		return true // "linux.go" — не ограничение: всё до первого '_' игнорируется
	}
	parts := strings.Split(name[i+1:], "_")
	if n := len(parts); n > 0 && parts[n-1] == "test" {
		parts = parts[:n-1]
	}
	n := len(parts)
	if n >= 2 && knownOS[parts[n-2]] && knownArch[parts[n-1]] {
		return parts[n-2] == ctx.GOOS && parts[n-1] == ctx.GOARCH
	}
	if n >= 1 {
		last := parts[n-1]
		if knownOS[last] {
			return last == ctx.GOOS
		}
		if knownArch[last] {
			return last == ctx.GOARCH
		}
	}
	return true
}

// findGoBuild ищет //go:build в заголовке файла: среди строк до package,
// причём учитываются только комментарии, за которыми ДО package есть пустая
// строка (иначе комментарий — документация пакета, а не ограничение).
func findGoBuild(src string) (constraint.Expr, error) {
	lines := strings.Split(src, "\n")
	end := len(lines) // индекс первой строки, не являющейся комментарием
	lastBlank := -1
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			lastBlank = i
			continue
		}
		if !strings.HasPrefix(line, "//") {
			end = i
			break
		}
	}
	var found constraint.Expr
	for i := 0; i < end && i < lastBlank; i++ {
		line := strings.TrimSpace(lines[i])
		if !constraint.IsGoBuild(line) {
			continue
		}
		if found != nil {
			return nil, ErrMultipleGoBuild
		}
		expr, err := constraint.Parse(line)
		if err != nil {
			return nil, fmt.Errorf("строка %d: %w", i+1, err)
		}
		found = expr
	}
	return found, nil
}

// matchTag решает, истинен ли один тег в данном контексте.
func matchTag(tag string, ctx Context) bool {
	switch {
	case tag == ctx.GOOS || tag == ctx.GOARCH:
		return true
	case tag == "unix":
		return unixOS[ctx.GOOS]
	case tag == "cgo":
		return ctx.CgoEnabled
	case tag == "gc":
		return true // считаем, что собирает стандартный компилятор
	case strings.HasPrefix(tag, "go1."):
		minor, err := strconv.Atoi(tag[len("go1."):])
		return err == nil && minor >= 1 && minor <= ctx.GoMinor
	}
	for _, t := range ctx.Tags {
		if t == tag {
			return true
		}
	}
	return false
}
