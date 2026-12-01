// Команда runner — изолированный исполнитель кода для серверного режима курса.
//
// Запускается в отдельном контейнере без доступа к интернету и к данным сайта
// (см. deploy/docker-compose.yml). Принимает запросы только от веб-сервера курса
// с общим секретом RUNNER_TOKEN.
//
//	POST /test  {files, pkg}  → sandbox.CheckResult
//	POST /run   {code, stdin} → sandbox.RunResult
package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	"gocourse/internal/sandbox"
)

func main() {
	addr := flag.String("addr", ":8081", "адрес")
	workDir := flag.String("work", "/tmp/runs", "каталог для временных файлов")
	parallel := flag.Int("parallel", 4, "одновременных запусков")
	isolate := flag.Bool("isolate", true, "запускать код под отдельными uid (Linux, root в контейнере)")
	flag.Parse()

	token := os.Getenv("RUNNER_TOKEN")
	if token == "" {
		log.Fatal("задай RUNNER_TOKEN")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		log.Fatal("go не найден: ", err)
	}
	ex := sandbox.NewExecutor(goBin, *workDir, *isolate, *parallel)

	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	decode := func(r *http.Request, v any) error {
		return json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(v)
	}
	reply := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("POST /test", auth(func(w http.ResponseWriter, r *http.Request) {
		var req sandbox.TestRequest
		if err := decode(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		reply(w, ex.Test(ctx, req))
	}))
	mux.HandleFunc("POST /run", auth(func(w http.ResponseWriter, r *http.Request) {
		var req sandbox.RunRequest
		if err := decode(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		reply(w, ex.Run(ctx, req))
	}))

	log.Printf("runner слушает %s (isolate=%v, parallel=%d)", *addr, ex.Isolate, *parallel)
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
