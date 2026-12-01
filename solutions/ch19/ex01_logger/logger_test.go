package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// decodeLines разбирает вывод JSON-хендлера: по одному JSON-объекту на строку.
func decodeLines(t *testing.T, out string) []map[string]any {
	t.Helper()
	var res []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("строка лога не является JSON: %q (%v)", line, err)
		}
		res = append(res, m)
	}
	return res
}

func TestNew(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, slog.LevelInfo, "billing")
	if l == nil {
		t.Fatal("New вернула nil")
	}
	l.Debug("скрытое сообщение")
	l.Info("hello", "user_id", 42)
	l.Warn("careful")

	recs := decodeLines(t, buf.String())
	if len(recs) != 2 {
		t.Fatalf("ожидалось 2 записи (Debug отфильтрован), получено %d: %s", len(recs), buf.String())
	}
	first := recs[0]
	tests := []struct {
		key  string
		want any
	}{
		{"level", "INFO"},
		{"msg", "hello"},
		{"service", "billing"},
		{"user_id", float64(42)},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			if got := first[tt.key]; got != tt.want {
				t.Errorf("поле %q = %v, ожидалось %v", tt.key, got, tt.want)
			}
		})
	}
	if _, ok := first["time"]; !ok {
		t.Errorf("в записи нет поля time: %v", first)
	}
	if recs[1]["level"] != "WARN" || recs[1]["service"] != "billing" {
		t.Errorf("вторая запись = %v, ожидались level=WARN и service=billing", recs[1])
	}
}

func TestNewDebugLevel(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, slog.LevelDebug, "x")
	if l == nil {
		t.Fatal("New вернула nil")
	}
	l.Debug("dbg")
	recs := decodeLines(t, buf.String())
	if len(recs) != 1 || recs[0]["level"] != "DEBUG" {
		t.Errorf("при уровне Debug ожидалась одна запись DEBUG, получено: %s", buf.String())
	}
}

func TestLogRequest(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		wantLevel string
	}{
		{"ok", 200, "INFO"},
		{"redirect", 302, "INFO"},
		{"client error", 404, "WARN"},
		{"server error", 503, "ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			l := New(&buf, slog.LevelDebug, "api")
			if l == nil {
				t.Fatal("New вернула nil")
			}
			LogRequest(l, "GET", "/users/7", tt.status, 1500*time.Millisecond)
			recs := decodeLines(t, buf.String())
			if len(recs) != 1 {
				t.Fatalf("LogRequest должна записать ровно 1 строку, получено %d: %q", len(recs), buf.String())
			}
			r := recs[0]
			want := map[string]any{
				"level":       tt.wantLevel,
				"msg":         "http request",
				"method":      "GET",
				"path":        "/users/7",
				"status":      float64(tt.status),
				"duration_ms": float64(1500),
				"service":     "api",
			}
			for k, v := range want {
				if r[k] != v {
					t.Errorf("поле %q = %v, ожидалось %v", k, r[k], v)
				}
			}
		})
	}
}

func TestContext(t *testing.T) {
	if got := FromContext(context.Background()); got != slog.Default() {
		t.Errorf("FromContext(пустой контекст) = %v, ожидался slog.Default()", got)
	}
	var buf bytes.Buffer
	l := New(&buf, slog.LevelInfo, "svc")
	if l == nil {
		t.Fatal("New вернула nil")
	}
	ctx := WithLogger(context.Background(), l)
	if ctx == nil {
		t.Fatal("WithLogger вернула nil-контекст")
	}
	if got := FromContext(ctx); got != l {
		t.Errorf("FromContext вернул не тот логгер, что положили через WithLogger")
	}
}

func TestWithRequestID(t *testing.T) {
	var buf bytes.Buffer
	base := New(&buf, slog.LevelInfo, "svc")
	if base == nil {
		t.Fatal("New вернула nil")
	}
	l := WithRequestID(base, "req-123")
	if l == nil {
		t.Fatal("WithRequestID вернула nil")
	}
	l.Info("one")
	base.Info("two")
	recs := decodeLines(t, buf.String())
	if len(recs) != 2 {
		t.Fatalf("ожидалось 2 записи, получено %d", len(recs))
	}
	if recs[0]["request_id"] != "req-123" {
		t.Errorf("первая запись: request_id = %v, ожидалось req-123", recs[0]["request_id"])
	}
	if _, ok := recs[1]["request_id"]; ok {
		t.Errorf("WithRequestID не должна менять исходный логгер, а в записи base есть request_id")
	}
}
