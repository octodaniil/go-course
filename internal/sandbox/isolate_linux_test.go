//go:build linux

package sandbox

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestIsolation проверяет изоляцию по uid. Нужен root (в CI: sudo).
func TestIsolation(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("нужен root: sudo -E go test -run TestIsolation ./internal/sandbox")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go не найден")
	}
	// Каталог запусков должен быть проходим для uid учеников (t.TempDir() создаёт 0700).
	work, err := os.MkdirTemp("/tmp", "sandbox-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	_ = os.Chmod(work, 0o755)
	secret := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secret, []byte("top secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := NewExecutor(goBin, work, true, 2)
	if !e.Isolate {
		t.Fatal("изоляция должна быть включена на Linux")
	}
	ctx := context.Background()

	// Код ученика не может прочитать чужой файл и работает под отдельным uid.
	r := e.Run(ctx, RunRequest{Code: `package main
import ("fmt";"os")
func main(){
	_, err := os.ReadFile("` + secret + `")
	fmt.Println("uid", os.Getuid(), "read-err", err != nil)
}
`})
	if !strings.Contains(r.Stdout, "read-err true") || strings.Contains(r.Stdout, "uid 0 ") {
		t.Fatalf("изоляция не работает: %+v", r)
	}

	// Фоновый процесс, сбежавший через setsid, убивается после запуска.
	r = e.Run(ctx, RunRequest{Code: `package main
import ("os/exec";"syscall";"fmt")
func main(){
	c := exec.Command("/bin/sleep", "300")
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	fmt.Println(c.Start())
}
`})
	out, _ := exec.Command("pgrep", "-u", "20000", "sleep").Output()
	out2, _ := exec.Command("pgrep", "-u", "20001", "sleep").Output()
	if len(out)+len(out2) > 0 {
		t.Fatalf("процесс ученика пережил запуск: %s%s (run: %+v)", out, out2, r)
	}

	// Решение упражнения проходит и под изоляцией.
	res := e.Test(ctx, TestRequest{Files: files(t, "solutions", "ch16/ex05_golden"), Pkg: "solutions/ch16/ex05_golden"})
	if !res.Passed {
		t.Fatalf("решение не прошло под изоляцией: %q %+v", res.Build, res.Tests)
	}
}
