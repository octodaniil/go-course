// Упражнение 22.3 — Какие файлы войдут в сборку
//
// Проверить build-ограничения обычным тестом трудно: тест собирается для
// одной платформы, и файлы под другие платформы просто не видны. Зато можно
// реализовать сами ПРАВИЛА — так, как их применяет команда go (пакет
// go/build), — и протестировать их на любых именах файлов и платформах.
//
// Реализуй Included(name, src, ctx) (bool, error) — войдёт ли файл с именем
// name и содержимым src в сборку при параметрах ctx. Файл входит, если
// выполнены ВСЕ условия:
//
//  1. Имя оканчивается на ".go" и не начинается с "_" или ".".
//  2. Суффиксы имени. Отбрось ".go", затем всё до первого '_' включительно
//     (имя "linux.go" ничего не ограничивает), затем разбей остаток по '_' и
//     отбрось последний элемент, если он "test". Если последние ДВА элемента —
//     известные GOOS и GOARCH (карты knownOS/knownArch), оба должны совпасть с
//     ctx; иначе если последний элемент — известный GOOS или GOARCH, он должен
//     совпасть. Остальные имена не ограничены. Тег unix в имени файла НЕ
//     действует.
//  3. Строка //go:build. Ищется только в заголовке: среди строк до первой
//     строки, которая не пустая и не начинается с "//" (обычно это package).
//     Учитываются лишь строки, после которых в заголовке ещё есть пустая
//     строка (иначе это doc-комментарий пакета, а не ограничение). Больше
//     одной такой строки — ErrMultipleGoBuild; синтаксическая ошибка — вернуть
//     её. Нет строки — ограничения нет. Блочные комментарии /* */ не
//     встречаются.
//  4. Выражение вычисляется так: истинны теги ctx.GOOS и ctx.GOARCH; "unix",
//     если GOOS в unixOS; "cgo", если ctx.CgoEnabled; "gc" — всегда;
//     "go1.N" для 1 <= N <= ctx.GoMinor; любые теги из ctx.Tags. Остальные
//     (например, "ignore") ложны.
//
// Подсказка: пакет go/build/constraint: constraint.IsGoBuild(line),
// constraint.Parse(line) → Expr, expr.Eval(func(tag string) bool).
// Подсказка: "// go:build" (с пробелом) — обычный комментарий, IsGoBuild это
// учитывает.
package buildtags

import "errors"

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
	// TODO: реализуй
	_, _, _ = name, src, ctx
	_, _, _ = knownOS, knownArch, unixOS
	return false, nil
}
