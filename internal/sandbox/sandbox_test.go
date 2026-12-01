package sandbox

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestExecutor(t *testing.T) *Executor {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go не найден в PATH")
	}
	return NewExecutor(goBin, t.TempDir(), false, 2)
}

// files читает каталог упражнения из курса (../../exercises или ../../solutions).
func files(t *testing.T, base, id string) map[string]string {
	t.Helper()
	root := filepath.Join("..", "..")
	dir := filepath.Join(root, base, filepath.FromSlash(id))
	out := map[string]string{}
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[base+"/"+id+"/"+filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSolutionPassesStubFails(t *testing.T) {
	e := newTestExecutor(t)
	ctx := context.Background()
	for _, id := range []string{"ch05/ex03_rotate", "ch11/ex05_shortener", "ch16/ex05_golden"} {
		t.Run(id, func(t *testing.T) {
			res := e.Test(ctx, TestRequest{Files: files(t, "solutions", id), Pkg: "solutions/" + id})
			if !res.Passed {
				t.Fatalf("решение не прошло: build=%q tests=%+v", res.Build, res.Tests)
			}
			res = e.Test(ctx, TestRequest{Files: files(t, "exercises", id), Pkg: "exercises/" + id})
			if res.Passed {
				t.Fatalf("заготовка неожиданно прошла")
			}
		})
	}
}

func TestBuildError(t *testing.T) {
	e := newTestExecutor(t)
	f := files(t, "exercises", "ch05/ex03_rotate")
	for k := range f {
		if !strings.HasSuffix(k, "_test.go") {
			f[k] += "\nfunc broken( {\n"
		}
	}
	res := e.Test(context.Background(), TestRequest{Files: f, Pkg: "exercises/ch05/ex03_rotate"})
	if res.Passed || !strings.Contains(res.Build, "rotate.go") {
		t.Fatalf("ожидалась ошибка компиляции с именем файла, получено %q", res.Build)
	}
}

func TestRunAndTimeout(t *testing.T) {
	e := newTestExecutor(t)
	ctx := context.Background()
	r := e.Run(ctx, RunRequest{Code: "package main\nimport (\"fmt\";\"bufio\";\"os\")\nfunc main(){s:=bufio.NewScanner(os.Stdin);s.Scan();fmt.Println(\"hi\", s.Text())}\n", Stdin: "gopher\n"})
	if r.Stdout != "hi gopher\n" || r.Exit != 0 {
		t.Fatalf("Run: %+v", r)
	}
	start := time.Now()
	r = e.Run(ctx, RunRequest{Code: "package main\nfunc main(){for{}}\n"})
	if !r.TimedOut || time.Since(start) > 30*time.Second {
		t.Fatalf("ожидался таймаут: %+v", r)
	}
	r = e.Run(ctx, RunRequest{Code: "package main\nfunc main(){ x := }\n"})
	if r.Phase != "build" || r.Exit == 0 {
		t.Fatalf("ожидалась ошибка сборки: %+v", r)
	}
}

func TestRejectsBadPaths(t *testing.T) {
	e := newTestExecutor(t)
	for _, p := range []string{"../evil.go", "/etc/x.go", `a\b.go`, "C:/x.go", "a/../../b.go"} {
		res := e.Test(context.Background(), TestRequest{Files: map[string]string{p: "package x"}, Pkg: "exercises/ch01/ex01_hello"})
		if res.Passed || res.Build == "" {
			t.Errorf("путь %q должен быть отклонён", p)
		}
	}
	if res := e.Test(context.Background(), TestRequest{Files: map[string]string{"a.go": "package a"}, Pkg: "../x"}); res.Build == "" {
		t.Error("пакет ../x должен быть отклонён")
	}
}
