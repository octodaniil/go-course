// Команда web — интерактивный курс Go в браузере.
//
// Локальный режим (по умолчанию) — для одного человека на своём компьютере:
//
//	go run ./cmd/web
//
// Серверный режим — сайт для группы людей с аккаунтами; код учеников выполняется
// в отдельном изолированном контейнере runner (см. deploy/ и DEPLOY.md):
//
//	go run ./cmd/web -mode=server -addr=:8080 -data=/data -runner=http://runner:8081
package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"gocourse/internal/sandbox"
)

//go:embed static
var staticFS embed.FS

// ---------- исполнитель кода ----------

type Runner interface {
	Test(ctx context.Context, req sandbox.TestRequest) (*sandbox.CheckResult, error)
	Run(ctx context.Context, req sandbox.RunRequest) (*sandbox.RunResult, error)
}

type localRunner struct{ ex *sandbox.Executor }

func (l localRunner) Test(ctx context.Context, req sandbox.TestRequest) (*sandbox.CheckResult, error) {
	return l.ex.Test(ctx, req), nil
}

func (l localRunner) Run(ctx context.Context, req sandbox.RunRequest) (*sandbox.RunResult, error) {
	return l.ex.Run(ctx, req), nil
}

type remoteRunner struct {
	base, token string
	client      *http.Client
}

func (r remoteRunner) call(ctx context.Context, path string, in, out any) error {
	b, _ := json.Marshal(in)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.base+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.token)
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("исполнитель кода недоступен: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("исполнитель кода: %s: %s", resp.Status, msg)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (r remoteRunner) Test(ctx context.Context, req sandbox.TestRequest) (*sandbox.CheckResult, error) {
	var res sandbox.CheckResult
	return &res, r.call(ctx, "/test", req, &res)
}

func (r remoteRunner) Run(ctx context.Context, req sandbox.RunRequest) (*sandbox.RunResult, error) {
	var res sandbox.RunResult
	return &res, r.call(ctx, "/run", req, &res)
}

// ---------- приложение ----------

type App struct {
	server     bool
	goBin      string
	stateDir   string
	store      Store
	auth       *Auth
	runner     Runner
	trustProxy bool
}

var localUser = &User{ID: "local", Name: "local"}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, code int, err error) { http.Error(w, err.Error(), code) }

func decode(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(v)
}

// guard: защита от запросов со сторонних сайтов (CSRF) и DNS-rebinding в локальном режиме.
func (a *App) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.server {
			host, _, _ := net.SplitHostPort(r.Host)
			if host != "localhost" && host != "127.0.0.1" {
				http.Error(w, "forbidden host", http.StatusForbidden)
				return
			}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get("X-Course") != "1" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			if o := r.Header.Get("Origin"); o != "" {
				if u, err := url.Parse(o); err != nil || u.Host != r.Host {
					http.Error(w, "forbidden origin", http.StatusForbidden)
					return
				}
			}
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://cdnjs.cloudflare.com; "+
			"style-src 'self' 'unsafe-inline' https://cdnjs.cloudflare.com https://fonts.googleapis.com; "+
			"font-src https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// authed пропускает только вошедших пользователей (в локальном режиме — всегда «local»).
func (a *App) authed(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := localUser
		if a.server {
			if u = a.auth.UserFrom(r); u == nil {
				http.Error(w, "нужно войти", http.StatusUnauthorized)
				return
			}
		}
		h(w, r.WithContext(withUser(r.Context(), u)))
	}
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()

	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, _ := staticFS.ReadFile("static/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	})

	// --- конфигурация и аккаунты ---
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		cfg := map[string]any{"mode": "local", "user": map[string]string{"name": "local"}}
		if a.server {
			cfg["mode"] = "server"
			cfg["invite"] = a.auth.invite != ""
			cfg["user"] = nil
			if u := a.auth.UserFrom(r); u != nil {
				cfg["user"] = map[string]string{"name": u.Name}
			}
		}
		writeJSON(w, cfg)
	})
	if a.server {
		type creds struct{ Name, Password, Invite string }
		mux.HandleFunc("POST /api/register", func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r, a.trustProxy)
			if a.auth.blocked(ip) {
				httpErr(w, http.StatusTooManyRequests, errors.New("слишком много попыток, подожди пару минут"))
				return
			}
			var c creds
			if err := decode(r, &c); err != nil {
				httpErr(w, 400, err)
				return
			}
			u, err := a.auth.Register(c.Name, c.Password, c.Invite)
			if err != nil {
				a.auth.fail(ip)
				httpErr(w, 400, err)
				return
			}
			if err := a.auth.NewSession(w, r, u); err != nil {
				httpErr(w, 500, err)
				return
			}
			writeJSON(w, map[string]string{"name": u.Name})
		})
		mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r, a.trustProxy)
			if a.auth.blocked(ip) {
				httpErr(w, http.StatusTooManyRequests, errors.New("слишком много попыток, подожди пару минут"))
				return
			}
			var c creds
			if err := decode(r, &c); err != nil {
				httpErr(w, 400, err)
				return
			}
			u, err := a.auth.Login(c.Name, c.Password)
			if err != nil {
				a.auth.fail(ip)
				httpErr(w, 401, err)
				return
			}
			a.auth.ok(ip)
			if err := a.auth.NewSession(w, r, u); err != nil {
				httpErr(w, 500, err)
				return
			}
			writeJSON(w, map[string]string{"name": u.Name})
		})
		mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
			a.auth.Logout(w, r)
			writeJSON(w, map[string]bool{"ok": true})
		})
		mux.HandleFunc("GET /api/friends", a.authed(a.handleFriends))
	}

	// --- курс и прогресс ---
	mux.HandleFunc("GET /api/toc", a.authed(func(w http.ResponseWriter, r *http.Request) {
		chs, err := course.get()
		if err != nil {
			httpErr(w, 500, err)
			return
		}
		p, err := a.store.LoadProgress(userOf(r).ID)
		if err != nil {
			httpErr(w, 500, err)
			return
		}
		writeJSON(w, map[string]any{"chapters": chs, "progress": p})
	}))

	mux.HandleFunc("GET /api/chapter/{slug}", a.authed(func(w http.ResponseWriter, r *http.Request) {
		ch, err := chapterBySlug(r.PathValue("slug"))
		if err != nil {
			httpErr(w, 404, err)
			return
		}
		writeJSON(w, map[string]any{"markdown": ch.markdown, "sections": ch.Sections, "questions": ch.Questions})
	}))

	// Реестр подтверждений утверждений главы (sources/chNN.md или sources/appendix.md).
	mux.HandleFunc("GET /api/sources/{slug}", a.authed(func(w http.ResponseWriter, r *http.Request) {
		ch, err := chapterBySlug(r.PathValue("slug"))
		if err != nil {
			httpErr(w, 404, err)
			return
		}
		name := ch.Key
		if name == "" {
			name = "appendix"
		}
		b, err := os.ReadFile(filepath.Join("sources", name+".md"))
		if err != nil {
			httpErr(w, 404, errors.New("для этой главы реестра подтверждений нет"))
			return
		}
		writeJSON(w, map[string]string{"markdown": string(b)})
	}))

	mux.HandleFunc("POST /api/progress/section", a.authed(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Chapter, Section string
			Done             bool
		}
		if err := decode(r, &req); err != nil {
			httpErr(w, 400, err)
			return
		}
		ch, err := chapterBySlug(req.Chapter)
		if err != nil {
			httpErr(w, 404, err)
			return
		}
		ok := false
		for _, s := range ch.Sections {
			ok = ok || s.ID == req.Section
		}
		if !ok {
			httpErr(w, 400, errors.New("нет такого раздела"))
			return
		}
		p, err := a.store.UpdateProgress(userOf(r).ID, func(p *Progress) {
			if p.Sections[req.Chapter] == nil {
				p.Sections[req.Chapter] = map[string]bool{}
			}
			if req.Done {
				p.Sections[req.Chapter][req.Section] = true
			} else {
				delete(p.Sections[req.Chapter], req.Section)
			}
		})
		if err != nil {
			httpErr(w, 500, err)
			return
		}
		writeJSON(w, p)
	}))

	mux.HandleFunc("POST /api/progress/question", a.authed(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Chapter string
			Q       int
			Value   string
		}
		if err := decode(r, &req); err != nil {
			httpErr(w, 400, err)
			return
		}
		ch, err := chapterBySlug(req.Chapter)
		if err != nil {
			httpErr(w, 404, err)
			return
		}
		if req.Q < 1 || req.Q > ch.Questions || (req.Value != "know" && req.Value != "again" && req.Value != "") {
			httpErr(w, 400, errors.New("некорректный вопрос"))
			return
		}
		p, err := a.store.UpdateProgress(userOf(r).ID, func(p *Progress) {
			if p.Questions[req.Chapter] == nil {
				p.Questions[req.Chapter] = map[string]string{}
			}
			key := fmt.Sprint(req.Q)
			if req.Value == "" {
				delete(p.Questions[req.Chapter], key)
			} else {
				p.Questions[req.Chapter][key] = req.Value
			}
		})
		if err != nil {
			httpErr(w, 500, err)
			return
		}
		writeJSON(w, p)
	}))

	mux.HandleFunc("POST /api/progress/visit", a.authed(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Chapter, Href, Title string }
		if err := decode(r, &req); err != nil {
			httpErr(w, 400, err)
			return
		}
		if len(req.Href) > 200 || len(req.Title) > 200 || !strings.HasPrefix(req.Href, "#/") {
			httpErr(w, 400, errors.New("bad visit"))
			return
		}
		_, err := a.store.UpdateProgress(userOf(r).ID, func(p *Progress) {
			p.Last = &Last{Href: req.Href, Title: req.Title}
			if req.Chapter != "" {
				if _, err := chapterBySlug(req.Chapter); err == nil {
					p.Visited[req.Chapter] = now()
				}
			}
		})
		if err != nil {
			httpErr(w, 500, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	}))

	// --- упражнения ---
	mux.HandleFunc("GET /api/exercise/{ch}/{ex}", a.authed(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("ch") + "/" + r.PathValue("ex")
		files, err := a.exerciseFiles(userOf(r).ID, id)
		if err != nil {
			httpErr(w, 404, err)
			return
		}
		p, _ := a.store.LoadProgress(userOf(r).ID)
		st := ""
		if p != nil {
			st = p.Exercises[id]
		}
		writeJSON(w, map[string]any{"id": id, "task": taskText(files), "files": files, "status": st})
	}))

	mux.HandleFunc("PUT /api/exercise/{ch}/{ex}", a.authed(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("ch") + "/" + r.PathValue("ex")
		if _, err := exerciseDir("exercises", id); err != nil {
			httpErr(w, 404, err)
			return
		}
		var req struct{ Files []File }
		if err := decode(r, &req); err != nil {
			httpErr(w, 400, err)
			return
		}
		files := map[string]string{}
		for _, f := range req.Files {
			if !validCodeName(f.Name) || len(f.Content) > 512<<10 {
				httpErr(w, 400, fmt.Errorf("нельзя сохранить %q", f.Name))
				return
			}
			files[f.Name] = f.Content
		}
		if err := a.store.SaveCode(userOf(r).ID, id, files); err != nil {
			httpErr(w, 400, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	}))

	mux.HandleFunc("POST /api/exercise/{ch}/{ex}/check", a.authed(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("ch") + "/" + r.PathValue("ex")
		files, err := a.testFiles(userOf(r).ID, id)
		if err != nil {
			httpErr(w, 404, err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		res, err := a.runner.Test(ctx, sandbox.TestRequest{Files: files, Pkg: "exercises/" + id})
		if err != nil {
			httpErr(w, 502, err)
			return
		}
		st := "fail"
		if res.Passed {
			st = "pass"
		}
		_, _ = a.store.UpdateProgress(userOf(r).ID, func(p *Progress) {
			// Однажды решённое упражнение остаётся решённым, даже если потом код сломали.
			if p.Exercises[id] != "pass" || st == "pass" {
				p.Exercises[id] = st
			}
		})
		writeJSON(w, res)
	}))

	mux.HandleFunc("POST /api/exercise/{ch}/{ex}/reset", a.authed(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("ch") + "/" + r.PathValue("ex")
		if _, err := exerciseDir("exercises", id); err != nil {
			httpErr(w, 404, err)
			return
		}
		if err := a.store.ResetCode(userOf(r).ID, id); err != nil {
			httpErr(w, 500, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	}))

	mux.HandleFunc("GET /api/solution/{ch}/{ex}", a.authed(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("ch") + "/" + r.PathValue("ex")
		dir, err := exerciseDir("solutions", id)
		if err != nil {
			httpErr(w, 404, err)
			return
		}
		files, err := readExerciseDir(dir)
		if err != nil {
			httpErr(w, 500, err)
			return
		}
		var code []File
		for _, f := range files {
			if !f.ReadOnly {
				code = append(code, f)
			}
		}
		writeJSON(w, code)
	}))

	// --- запуск кода ---
	mux.HandleFunc("POST /api/run", a.authed(func(w http.ResponseWriter, r *http.Request) {
		var req sandbox.RunRequest
		if err := decode(r, &req); err != nil {
			httpErr(w, 400, err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		res, err := a.runner.Run(ctx, req)
		if err != nil {
			httpErr(w, 502, err)
			return
		}
		writeJSON(w, res)
	}))

	mux.HandleFunc("POST /api/fmt", a.authed(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Code string }
		if err := decode(r, &req); err != nil {
			httpErr(w, 400, err)
			return
		}
		out, err := format.Source([]byte(req.Code))
		if err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]string{"code": string(out)})
	}))

	if !a.server {
		mux.HandleFunc("POST /api/scan", a.authed(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
			defer cancel()
			pkgs := sandbox.LocalTestAll(ctx, a.goBin, ".", "./exercises/...")
			upd := map[string]string{}
			for pkg, st := range pkgs {
				rest, ok := strings.CutPrefix(pkg, "gocourse/exercises/")
				parts := strings.Split(rest, "/")
				if !ok || len(parts) < 2 || st == "skip" {
					continue
				}
				id := parts[0] + "/" + parts[1]
				if upd[id] != "fail" {
					upd[id] = st
				}
			}
			p, err := a.store.UpdateProgress(userOf(r).ID, func(p *Progress) {
				for k, v := range upd {
					p.Exercises[k] = v
				}
			})
			if err != nil {
				httpErr(w, 500, err)
				return
			}
			writeJSON(w, p)
		}))
	}

	return a.guard(mux)
}

// exerciseFiles — файлы упражнения для редактора: заготовка + сохранённый код пользователя.
func (a *App) exerciseFiles(user, id string) ([]File, error) {
	dir, err := exerciseDir("exercises", id)
	if err != nil {
		return nil, err
	}
	files, err := readExerciseDir(dir)
	if err != nil {
		return nil, err
	}
	saved, err := a.store.UserCode(user, id)
	if err != nil {
		return nil, err
	}
	for i := range files {
		if c, ok := saved[files[i].Name]; ok && !files[i].ReadOnly {
			files[i].Content = c
		}
	}
	code := files[:0:0]
	var tests []File
	for _, f := range files {
		if f.ReadOnly {
			tests = append(tests, f)
		} else {
			code = append(code, f)
		}
	}
	sortCode(code)
	return append(code, tests...), nil
}

// testFiles — всё, что нужно для проверки: файлы каталога (с testdata) + код пользователя.
func (a *App) testFiles(user, id string) (map[string]string, error) {
	dir, err := exerciseDir("exercises", id)
	if err != nil {
		return nil, err
	}
	files, err := allExerciseFiles(dir)
	if err != nil {
		return nil, err
	}
	saved, err := a.store.UserCode(user, id)
	if err != nil {
		return nil, err
	}
	for name, c := range saved {
		key := "exercises/" + id + "/" + name
		if _, ok := files[key]; ok && validCodeName(name) {
			files[key] = c
		}
	}
	return files, nil
}

// handleFriends — сводка прогресса всех участников.
func (a *App) handleFriends(w http.ResponseWriter, r *http.Request) {
	chs, err := course.get()
	if err != nil {
		httpErr(w, 500, err)
		return
	}
	totalEx, totalSec, totalQ := 0, 0, 0
	valid := map[string]map[string]bool{}
	for _, c := range chs {
		totalEx += len(c.Exercises)
		totalQ += c.Questions
		valid[c.Slug] = map[string]bool{}
		for _, s := range c.Sections {
			if s.Kind == "content" {
				valid[c.Slug][s.ID] = true
				totalSec++
			}
		}
	}
	type row struct {
		Name      string `json:"name"`
		Me        bool   `json:"me"`
		Exercises int    `json:"exercises"`
		Sections  int    `json:"sections"`
		Questions int    `json:"questions"`
		Updated   int64  `json:"updated"`
	}
	me := userOf(r)
	var rows []row
	for _, u := range a.auth.Users() {
		p, err := a.store.LoadProgress(u.ID)
		if err != nil {
			continue
		}
		rw := row{Name: u.Name, Me: u.ID == me.ID, Updated: p.Updated}
		for _, st := range p.Exercises {
			if st == "pass" {
				rw.Exercises++
			}
		}
		for ch, secs := range p.Sections {
			for id, done := range secs {
				if done && valid[ch][id] {
					rw.Sections++
				}
			}
		}
		for _, qs := range p.Questions {
			for _, v := range qs {
				if v == "know" {
					rw.Questions++
				}
			}
		}
		rows = append(rows, rw)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Exercises != rows[j].Exercises {
			return rows[i].Exercises > rows[j].Exercises
		}
		return rows[i].Sections > rows[j].Sections
	})
	writeJSON(w, map[string]any{"rows": rows, "totals": map[string]int{"exercises": totalEx, "sections": totalSec, "questions": totalQ}})
}

// ---------- main ----------

func findGo() string {
	if p, err := exec.LookPath("go"); err == nil {
		return p
	}
	for _, p := range []string{
		filepath.Join(os.Getenv("GOROOT"), "bin", "go"),
		filepath.Join(runtime.GOROOT(), "bin", "go"),
		`C:\Program Files\Go\bin\go.exe`,
	} {
		for _, c := range []string{p, p + ".exe"} {
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				return c
			}
		}
	}
	return "go"
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}

func main() {
	mode := flag.String("mode", "local", "local — для себя на своём компьютере; server — сайт с аккаунтами")
	port := flag.Int("port", 8080, "порт (локальный режим)")
	addr := flag.String("addr", ":8080", "адрес (серверный режим)")
	dataDir := flag.String("data", "data", "каталог данных пользователей (серверный режим)")
	runnerURL := flag.String("runner", "", "адрес исполнителя кода (серверный режим), например http://runner:8081")
	trustProxy := flag.Bool("trust-proxy", true, "доверять X-Forwarded-For (за reverse proxy)")
	noOpen := flag.Bool("no-open", false, "не открывать браузер (локальный режим)")
	flag.Parse()

	if _, err := os.Stat("go.mod"); err != nil {
		log.Fatal("запусти из корня курса: cd go-course && go run ./cmd/web")
	}
	app := &App{goBin: findGo(), stateDir: ".course", trustProxy: *trustProxy}

	switch *mode {
	case "local":
		if err := os.MkdirAll(app.stateDir, 0o755); err != nil {
			log.Fatal(err)
		}
		if err := backupOriginals(app.stateDir); err != nil {
			log.Fatal("бэкап заготовок: ", err)
		}
		app.store = &LocalStore{stateDir: app.stateDir}
		app.runner = localRunner{sandbox.NewExecutor(app.goBin, "", false, runtime.NumCPU())}

		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
		if err != nil {
			log.Fatalf("порт %d занят (курс уже запущен?): %v", *port, err)
		}
		u := fmt.Sprintf("http://localhost:%d/", *port)
		fmt.Printf("Курс Go запущен: %s\nОстановить: Ctrl+C\n", u)
		if !*noOpen {
			openBrowser(u)
		}
		srv := &http.Server{Handler: app.routes(), ReadHeaderTimeout: 10 * time.Second}
		log.Fatal(srv.Serve(ln))

	case "server":
		app.server = true
		var err error
		if app.auth, err = NewAuth(*dataDir, os.Getenv("COURSE_INVITE")); err != nil {
			log.Fatal(err)
		}
		app.store = &ServerStore{dataDir: *dataDir}
		if *runnerURL == "" {
			log.Fatal("в серверном режиме нужен -runner: чужой код нельзя выполнять в процессе сайта")
		}
		app.runner = remoteRunner{base: strings.TrimRight(*runnerURL, "/"), token: os.Getenv("RUNNER_TOKEN"), client: &http.Client{Timeout: 4 * time.Minute}}
		if _, err := course.get(); err != nil {
			log.Fatal(err)
		}
		log.Printf("курс (серверный режим) слушает %s, данные в %s, приглашение: %v", *addr, *dataDir, app.auth.invite != "")
		srv := &http.Server{Addr: *addr, Handler: app.routes(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
		log.Fatal(srv.ListenAndServe())

	default:
		log.Fatalf("неизвестный режим %q", *mode)
	}
}
