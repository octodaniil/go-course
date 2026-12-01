// Package sandbox компилирует и запускает код учеников: тесты упражнений и программы
// из песочницы. На Linux в режиме изоляции каждый запуск выполняется под отдельным
// непривилегированным uid в собственном каталоге 0700, с таймаутами и лимитами вывода;
// сеть и доступ к данным сайта отрезаются на уровне контейнера (см. deploy/).
package sandbox

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// TestResult — результат одного теста (или подтеста).
type TestResult struct {
	Name    string  `json:"name"`
	Status  string  `json:"status"` // pass | fail | skip | run
	Output  string  `json:"output"`
	Elapsed float64 `json:"elapsed"`
}

// CheckResult — результат проверки упражнения.
type CheckResult struct {
	Passed   bool         `json:"passed"`
	Tests    []TestResult `json:"tests"`
	Build    string       `json:"build"` // ошибки компиляции и прочий вывод
	Duration float64      `json:"duration"`
}

// RunResult — результат запуска программы.
type RunResult struct {
	Stdout   string  `json:"stdout"`
	Stderr   string  `json:"stderr"`
	Exit     int     `json:"exit"`
	TimedOut bool    `json:"timedOut"`
	Phase    string  `json:"phase"` // build | run
	Duration float64 `json:"duration"`
}

// TestRequest — файлы упражнения (пути относительно корня модуля, через '/') и пакет.
type TestRequest struct {
	Files map[string]string `json:"files"`
	Pkg   string            `json:"pkg"` // например "exercises/ch05/ex03_rotate"
}

// RunRequest — программа для песочницы.
type RunRequest struct {
	Code  string `json:"code"`
	Stdin string `json:"stdin"`
}

// Executor выполняет запросы.
type Executor struct {
	GoBin   string        // путь к go
	WorkDir string        // где создавать временные каталоги ("" — os.TempDir)
	Isolate bool          // запускать под отдельными uid (только Linux, нужен root в контейнере)
	slots   chan int      // ограничение параллельности; номер слота → uid
	Timeout time.Duration // таймаут выполнения тестов (по умолчанию 30с)
}

const (
	maxFiles     = 64
	maxFileBytes = 512 << 10
	maxOutput    = 256 << 10
	uidBase      = 20000
)

// NewExecutor создаёт исполнитель с ограничением в parallel одновременных запусков.
func NewExecutor(goBin, workDir string, isolate bool, parallel int) *Executor {
	if parallel < 1 {
		parallel = 1
	}
	e := &Executor{GoBin: goBin, WorkDir: workDir, Isolate: isolate && runtime.GOOS == "linux", slots: make(chan int, parallel), Timeout: 30 * time.Second}
	for i := 0; i < parallel; i++ {
		e.slots <- i
	}
	return e
}

func (e *Executor) acquire(ctx context.Context) (int, error) {
	select {
	case s := <-e.slots:
		return s, nil
	case <-ctx.Done():
		return 0, errors.New("сервер занят, попробуй ещё раз через минуту")
	}
}

func (e *Executor) goEnv(dir string) []string {
	env := []string{
		"GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOPROXY=off", "GOFLAGS=-mod=mod", "GOWORK=off",
		"GOTELEMETRY=off", "HOME=" + dir,
	}
	for _, k := range []string{"PATH", "GOCACHE", "GOROOT", "SYSTEMROOT", "TEMP", "TMP", "LOCALAPPDATA", "APPDATA", "USERPROFILE", "GOMODCACHE"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return env
}

// validPath не пускает абсолютные пути и выход за пределы каталога.
func validPath(p string) bool {
	if p == "" || strings.Contains(p, `\`) || strings.HasPrefix(p, "/") || strings.Contains(p, ":") {
		return false
	}
	c := path.Clean(p)
	return c == p && !strings.HasPrefix(c, "../") && c != ".."
}

func (e *Executor) newWorkspace(slot int) (string, error) {
	base := e.WorkDir
	if base == "" {
		base = os.TempDir()
	}
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(base, fmt.Sprintf("run%d-", slot))
}

// Test компилирует тесты пакета и прогоняет их.
func (e *Executor) Test(ctx context.Context, req TestRequest) *CheckResult {
	start := time.Now()
	res := &CheckResult{}
	fail := func(msg string) *CheckResult {
		res.Build, res.Duration = msg, time.Since(start).Seconds()
		return res
	}
	if !validPath(req.Pkg) || len(req.Files) == 0 || len(req.Files) > maxFiles {
		return fail("некорректный запрос")
	}
	slot, err := e.acquire(ctx)
	if err != nil {
		return fail(err.Error())
	}
	defer func() { e.slots <- slot }()

	ws, err := e.newWorkspace(slot)
	if err != nil {
		return fail(err.Error())
	}
	defer e.cleanup(ws, slot)

	src := filepath.Join(ws, "src")
	if err := writeFiles(src, req.Files); err != nil {
		return fail(err.Error())
	}
	if err := os.WriteFile(filepath.Join(src, "go.mod"), []byte("module gocourse\n\ngo 1.23\n"), 0o644); err != nil {
		return fail(err.Error())
	}

	// 1. Компиляция (доверенный тулчейн; пользовательский код при сборке не выполняется).
	bin := filepath.Join(ws, "bin", "test")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	bctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	build := exec.CommandContext(bctx, e.GoBin, "test", "-c", "-o", bin, "./"+req.Pkg)
	build.Dir = src
	build.Env = e.goEnv(ws)
	if out, err := build.CombinedOutput(); err != nil {
		msg := cleanPaths(string(out), src)
		if bctx.Err() != nil {
			msg += "\n⏱ Компиляция заняла слишком много времени."
		}
		return fail(strings.TrimSpace(msg))
	}
	if _, err := os.Stat(bin); err != nil {
		return fail("в пакете нет тестов")
	}

	// 2. Запуск тестового бинарника (недоверенный код).
	pkgDir := filepath.Join(src, filepath.FromSlash(req.Pkg))
	if err := e.prepareIsolation(ws, slot); err != nil {
		return fail(err.Error())
	}
	timeout := e.Timeout
	rctx, rcancel := context.WithTimeout(ctx, timeout+5*time.Second)
	defer rcancel()
	cmd := exec.CommandContext(rctx, bin, "-test.v=test2json", "-test.count=1",
		fmt.Sprintf("-test.timeout=%s", timeout), "-test.paniconexit0")
	cmd.Dir = pkgDir
	cmd.Env = []string{"HOME=" + pkgDir, "TMPDIR=" + filepath.Join(ws, "tmp"), "PATH=/usr/bin:/bin"}
	if runtime.GOOS == "windows" {
		cmd.Env = append(cmd.Env, "SYSTEMROOT="+os.Getenv("SYSTEMROOT"), "TEMP="+filepath.Join(ws, "tmp"), "TMP="+filepath.Join(ws, "tmp"))
	}
	_ = os.MkdirAll(filepath.Join(ws, "tmp"), 0o755)
	e.applyIsolation(cmd, slot)
	stdout := &limitedBuf{max: 4 << 20}
	cmd.Stdout, cmd.Stderr = stdout, stdout
	_ = cmd.Run()
	timedOut := rctx.Err() != nil
	e.killAll(slot)

	// 3. Преобразуем вывод в события test2json (доверенный инструмент) и разбираем.
	conv := exec.CommandContext(ctx, e.GoBin, "tool", "test2json", "-t", "-p", "gocourse/"+req.Pkg)
	conv.Env = e.goEnv(ws)
	conv.Stdin = bytes.NewReader(stdout.Bytes())
	jsonOut, _ := conv.Output()
	parsed, pkgs := ParseEvents(bytes.NewReader(jsonOut))
	res.Tests = parsed.Tests
	res.Build = cleanPaths(parsed.Build, src)
	if timedOut {
		res.Build = strings.TrimSpace(res.Build + "\n⏱ Превышено время выполнения — возможно, бесконечный цикл или дедлок.")
	}
	res.Passed = !timedOut && pkgs["gocourse/"+req.Pkg] == "pass" && len(res.Tests) > 0
	for _, t := range res.Tests {
		if t.Status == "fail" {
			res.Passed = false
		}
	}
	res.Duration = time.Since(start).Seconds()
	return res
}

// Run компилирует и запускает программу из песочницы.
func (e *Executor) Run(ctx context.Context, req RunRequest) *RunResult {
	start := time.Now()
	res := &RunResult{Phase: "build"}
	fail := func(msg string) *RunResult {
		res.Stderr, res.Exit, res.Duration = msg, 1, time.Since(start).Seconds()
		return res
	}
	if len(req.Code) > maxFileBytes || len(req.Stdin) > maxFileBytes {
		return fail("слишком большой код или ввод")
	}
	slot, err := e.acquire(ctx)
	if err != nil {
		return fail(err.Error())
	}
	defer func() { e.slots <- slot }()
	ws, err := e.newWorkspace(slot)
	if err != nil {
		return fail(err.Error())
	}
	defer e.cleanup(ws, slot)

	src := filepath.Join(ws, "src")
	if err := writeFiles(src, map[string]string{"main.go": req.Code, "go.mod": "module sandbox\n\ngo 1.23\n"}); err != nil {
		return fail(err.Error())
	}
	exe := filepath.Join(ws, "bin", "prog")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	bctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	build := exec.CommandContext(bctx, e.GoBin, "build", "-o", exe, ".")
	build.Dir = src
	build.Env = e.goEnv(ws)
	if out, err := build.CombinedOutput(); err != nil {
		return fail(strings.TrimSpace(cleanPaths(string(out), src)))
	}

	res.Phase = "run"
	if err := e.prepareIsolation(ws, slot); err != nil {
		return fail(err.Error())
	}
	_ = os.MkdirAll(filepath.Join(ws, "tmp"), 0o755)
	rctx, rcancel := context.WithTimeout(ctx, 10*time.Second)
	defer rcancel()
	cmd := exec.CommandContext(rctx, exe)
	cmd.Dir = src
	cmd.Env = []string{"HOME=" + src, "TMPDIR=" + filepath.Join(ws, "tmp"), "PATH=/usr/bin:/bin"}
	if runtime.GOOS == "windows" {
		cmd.Env = append(cmd.Env, "SYSTEMROOT="+os.Getenv("SYSTEMROOT"))
	}
	e.applyIsolation(cmd, slot)
	cmd.Stdin = strings.NewReader(req.Stdin)
	stdout, stderr := &limitedBuf{max: maxOutput}, &limitedBuf{max: maxOutput}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err = cmd.Run()
	res.TimedOut = rctx.Err() != nil
	e.killAll(slot)
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		res.Exit = ee.ExitCode()
	} else if err != nil && !res.TimedOut {
		stderr.WriteString(err.Error())
		res.Exit = 1
	}
	res.Stdout, res.Stderr = stdout.String(), stderr.String()
	res.Duration = time.Since(start).Seconds()
	return res
}

func (e *Executor) cleanup(ws string, slot int) {
	e.killAll(slot)
	_ = os.RemoveAll(ws)
}

func writeFiles(root string, files map[string]string) error {
	for name, content := range files {
		if !validPath(name) {
			return fmt.Errorf("недопустимое имя файла %q", name)
		}
		if len(content) > maxFileBytes {
			return fmt.Errorf("файл %q слишком большой", name)
		}
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func cleanPaths(s, src string) string {
	s = strings.ReplaceAll(s, src+string(os.PathSeparator), "")
	s = strings.ReplaceAll(s, filepath.ToSlash(src)+"/", "")
	return strings.ReplaceAll(s, src, ".")
}

// ---------- разбор событий go test -json / test2json ----------

type testEvent struct {
	Action  string
	Package string
	Test    string
	Output  string
	Elapsed float64
}

// ParseEvents разбирает поток JSON-событий. Возвращает результат и статусы пакетов.
func ParseEvents(r io.Reader) (*CheckResult, map[string]string) {
	res := &CheckResult{}
	pkgStatus := map[string]string{}
	idx := map[string]int{}
	var build strings.Builder
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 32<<20)
	for sc.Scan() {
		var e testEvent
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			build.WriteString(sc.Text() + "\n")
			continue
		}
		switch {
		case e.Action == "build-output":
			build.WriteString(e.Output)
		case e.Test == "":
			if e.Action == "output" && !isNoise(e.Output) {
				build.WriteString(e.Output)
			}
			if e.Action == "pass" || e.Action == "fail" || e.Action == "skip" {
				pkgStatus[e.Package] = e.Action
			}
		default:
			i, ok := idx[e.Test]
			if !ok {
				i = len(res.Tests)
				idx[e.Test] = i
				res.Tests = append(res.Tests, TestResult{Name: e.Test, Status: "run"})
			}
			t := &res.Tests[i]
			switch e.Action {
			case "output":
				if !strings.HasPrefix(e.Output, "=== ") && len(t.Output) < 64<<10 {
					t.Output += e.Output
				}
			case "pass", "fail", "skip":
				t.Status, t.Elapsed = e.Action, e.Elapsed
			}
		}
	}
	res.Build = strings.TrimSpace(build.String())
	return res, pkgStatus
}

func isNoise(s string) bool {
	for _, p := range []string{"ok ", "FAIL", "PASS", "?", "=== ", "testing: warning: no tests"} {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// LocalTestAll прогоняет go test -json по шаблонам прямо в каталоге модуля (локальный режим).
func LocalTestAll(ctx context.Context, goBin, dir string, patterns ...string) map[string]string {
	args := append([]string{"test", "-count=1", "-timeout=60s", "-json"}, patterns...)
	cmd := exec.CommandContext(ctx, goBin, args...)
	cmd.Dir = dir
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		return nil
	}
	_, pkgs := ParseEvents(out)
	_ = cmd.Wait()
	return pkgs
}

type limitedBuf struct {
	bytes.Buffer
	max int
}

func (l *limitedBuf) Write(p []byte) (int, error) {
	if room := l.max - l.Len(); room > 0 {
		if len(p) > room {
			l.Buffer.Write(p[:room])
			l.Buffer.WriteString("\n…вывод обрезан…\n")
		} else {
			l.Buffer.Write(p)
		}
	}
	return len(p), nil
}
